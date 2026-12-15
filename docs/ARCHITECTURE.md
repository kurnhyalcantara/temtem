# Architecture

This service follows a **layered Clean Architecture** with DDD-inspired domain
modeling. The codebase is organized **by responsibility, not by feature**: each
layer is a single top-level package under `internal/`. It is **contract-first**
with two independent transports (ADR-0001 in the docs repo):

- **REST** (chi + OpenAPI) is the public API, for edge consumers (BFF, API
  Gateway, internal API Gateway). Its contract is an `openapi.yaml` in the
  centralized [`probopass`](https://github.com/kurnhyalcantara/probopass)
  contract repo, which also publishes the oapi-codegen strict-server interface
  this service implements.
- **gRPC** is only for service-to-service RPCs and streaming. Its contract is a
  `.proto` in probopass. The gRPC server is optional and runs only when
  `server.grpc_port` is set.

Both are thin inbound adapters over the same usecases; neither goes through the
other, and service-to-service REST is not allowed. This document is the blueprint for every
service built from this template. The `example` CRUD slice is the reference
implementation every new capability should mirror.

## Layers

```
            ┌────────────────────────────────────────────┐
 inbound →  │ delivery (http / grpc) ← transport types   │
            ├────────────────────────────────────────────┤
            │ usecase  ← application logic, ports        │
            ├────────────────────────────────────────────┤
            │ domain   ← entities, invariants (pure)     │
            ├────────────────────────────────────────────┤
 outbound → │ repository ← adapters: pg, redis, APIs ... │
            └────────────────────────────────────────────┘
              platform = infra init   container = wiring
```

| Layer | Location | Responsibility |
|---|---|---|
| Domain | `internal/domain` | Entities, value objects, invariants, domain errors |
| Usecase | `internal/usecase` | Application logic; depends only on domain + repository ports |
| Repository | `internal/repository` | Outbound port (interface) + adapters (`postgres.go`, `redis_cache.go`, …) |
| Delivery | `internal/delivery` (`http`, `grpc`, `dto`, `mapper`) | Inbound adapters: REST strict-server impl and gRPC server impl, sharing dtos and mappers |
| Validator | `internal/validator` | Converts validation failures into `apperror.CodeInvalidArgument` |
| Platform | `pkg/platform/*` (in `kingler`) | Infrastructure **initialization only** (clients, servers) |
| Container | `container/` | Composition root: `Build` wires the whole graph, `Close` tears it down |
| Shared | `kingler/pkg/*` | Cross-cutting concerns (`apperror`, `ctxutil`, `middleware`, `pagination`, …) |

## Dependency rules

Enforced by `depguard` in `.golangci.yml` — violations fail `make lint` and CI.

1. **Domain is pure.** `internal/domain/**` imports stdlib and other domain
   packages only. Never transport (the probopass generated code, grpc, chi),
   infrastructure (`platform/`, drivers), or the delivery layer.
2. **Usecases see ports, not adapters.** A usecase imports its domain, the
   `repository` *interface*, and shared `kingler/pkg/*` helpers. It must not
   import the probopass generated code, grpc, chi, `platform/`, drivers, or
   `internal/delivery` (including `delivery/dto` and `delivery/mapper`). When a usecase needs a
   platform capability, it defines a small interface where it is consumed and the
   container injects the platform implementation.
3. **Transport types stop at the mapper.** Only `internal/delivery` may import
   the probopass generated code (`gen/go` for gRPC, `gen/rest` for REST). Proto
   messages and OpenAPI models never reach usecases or the domain.
4. **Platform contains no business logic.** `platform/**` may import third-party
   libraries, never `internal/` or `container/`.
5. **The container imports everything; nothing imports the container** (except `cmd/`).

## Repository definition

A repository is an **outbound adapter abstraction** — the port through which a
usecase reaches anything outside the process:

- PostgreSQL, Redis
- other gRPC/HTTP services
- third-party APIs
- message brokers

It is *not* limited to database access. The interface lives in
`internal/repository`, named for the capability it provides, and is consumed by
the usecase. Implementations live next to it (`postgres.go`, `redis_cache.go`,
…) and can be composed — see `NewRedisCache`, a read-through cache decorator that
wraps the Postgres repository while the usecase still sees a single
`Repository`.

## Package structure

```
internal/
├── domain/            # entities, invariants, domain errors (pure)
├── usecase/           # interface + implementation; application logic (+ tests against a fake repo)
├── repository/        # outbound port (interface) + adapters (postgres.go, redis_cache.go)
├── validator/         # converts validation failures into apperror.CodeInvalidArgument
└── delivery/
    ├── http/          # REST: implements the generated StrictServerInterface; Renderer + Register mount it on the chi router
    ├── grpc/          # gRPC: implements the generated *ServiceServer (service-to-service / streaming only)
    ├── dto/           # input structs (with `validate` tags), shared by both transports
    └── mapper/        # pure functions: proto.go (proto ⇄ dto ⇄ domain), rest.go (OpenAPI ⇄ dto ⇄ domain)
```

Both adapters are thin: validate → map → usecase → map. Usecase methods take
primitive/domain inputs and return domain or usecase-owned types (e.g.
`usecase.ExampleList`); the `dto` package is a delivery concern, so the usecase
never depends on it.

## Dependency injection strategy

Manual constructor wiring — no DI framework, no codegen, no reflection.

- `container`: `Build(ctx, cfg)` is the single composition root. It calls the
  platform and usecase/handler constructors directly — config → platform →
  repositories → usecases → handlers → middleware → servers, in that order —
  making composition decisions inline (e.g. wrapping the Postgres repository in
  the Redis cache) with a comment, mounts the REST handler on the
  `httpapi.NewRouter` chi router, and, when `server.grpc_port` is set,
  registers the gRPC handler on the gRPC server. `Close(ctx)` releases
  resources in reverse. There is no
  separate provider or registry layer. `cmd/server` is a cobra CLI; its `serve`
  command loads config, calls `container.Build`, and runs the servers.
- Platform constructors take a single `Config` struct (the source of truth), not
  functional options — e.g. `postgres.New(ctx, postgres.Config{DSN: …})`.

## Error handling

- Usecases and repositories return `*apperror.Error`
  (`pkg/apperror`) with a transport-agnostic code; wrapped causes
  are logged but never sent to clients.
- REST: the strict server returns errors as-is and the kingler
  `httpapi.Renderer` renders them (`ResponseErrorHandlerFunc: rend.Error`);
  a body or parameter the server cannot decode goes through
  `rend.RequestError` and becomes `ERR-REQUEST-001`. gRPC: the
  `middleware.AppError` interceptor maps codes to gRPC statuses.
- Business errors additionally carry a business code and a client code:
  `apperror.NotFound(...).WithBiz(domain.ErrCodeExampleNotFound, domain.ClientBack)`.
  The code constants live in `internal/domain/errcode.go` (plain strings, so the
  domain stays pure); usecases and the validator attach them. REST renders an
  RFC 7807 problem document (`type`, `title`, `detail`, `instance`, `code`,
  `code_client`, `trace_id`, and `WithData` fields under `data`) with HTTP 200;
  gRPC sends the gRPC status plus an `ErrorInfo` detail. Errors without a
  business code are system errors: `ERR-SYSTEM-001` with the real HTTP status.
- `title`/`detail` come from the database: `repository.NewErrorCatalog` wraps
  `errcatalog.NewSQL` over the service's own pool (`stdlib.OpenDBFromPool`),
  resolving `rc_feature` by (`rc`, `type`) — for REST, `type` is
  `"METHOD /chi/route/pattern"`, e.g. `GET /api/v1/examples/{id}` — and falling
  back to `rc_general` by `rc` (migrations `000003_create_error_catalog` and
  `000004_rename_rc_catalog`). The success code `00` lives in `rc_general`.
  `httpdelivery.Renderer` holds the REST rules (codes that keep a real HTTP
  status, masked codes, the code for a malformed request).
- Successful REST responses: handlers set only `Data` on the generated
  response type; the `httpapi.Envelope` middleware fills `code` and
  `code_client` (`00`) and `title`/`detail` from the catalog (`data` `{}` when
  there is no payload). Proto response messages hold only the payload; gRPC
  callers receive them unwrapped.
- The REST port accepts only the SPIFFE IDs in `server.rest_callers` (read
  from `X-Forwarded-Client-Cert`, set by the Istio sidecar); any other caller,
  including another backend service, gets HTTP 403 `ERR-ACCESS-001`. This is
  the in-app check behind the per-port Istio `AuthorizationPolicy`.
- Outbound adapters that call another service over gRPC dial it with
  `middleware.ClientAppError()` in `ClientConfig.DialOptions`. Upstream business errors arrive as `*apperror.Error`
  with the upstream code; adapters either map them to this service's own codes
  or return them as is, which forwards the upstream code to clients on
  purpose. Transport failures and upstream system errors arrive as
  `apperror.Internal`.
- Repositories translate driver errors to domain errors (`pgx.ErrNoRows` →
  `domain.ErrNotFound`); usecases translate domain errors to apperrors.

## Observability

- **Tracing**: OTel via otelhttp on the REST router and the otelgrpc stats
  handler on the gRPC server; OTLP export is config-gated (`telemetry.enabled`).
- **Metrics**: OTel Prometheus exporter + Go runtime collectors, scraped from
  `/metrics` on the ops port.
- **Logs**: `slog`, JSON in production; every record is enriched with
  `trace_id`/`span_id` from the context, and every request or RPC gets one log
  line with method/route, status, duration, and request id.
- **Health**: gRPC health service (when gRPC runs); `/healthz` (liveness) and `/readyz`
  (pings Postgres/Redis) on the ops port.

## Naming conventions

- Packages: short, lowercase, singular (`example`, not `examples`).
- Layer files: `handler.go`, `usecase.go`, `repository.go` (interface),
  `postgres.go`, `redis_cache.go`, `dto.go`, `mapper.go`, `validator.go`.
- Interfaces are named for the role (`Repository`, `Usecase`); implementations
  are unexported (`postgresRepository`) and returned from constructors
  (`NewPostgres`).
- OpenAPI (in the probopass repo): `openapi/{service}/v1/openapi.yaml`, paths
  under `/api/v1/`, verb-first `operationId`s (`CreateExample`), every scalar a
  string; Go package `{service}restv1`.
- Protos (in the probopass repo): `proto/probopass/{service}/v1/{service}.proto`,
  package `probopass.{service}.v1`, verb-first RPCs, one dedicated response
  message per RPC. Only for service-to-service RPCs and streaming.
- Migrations: `NNNNNN_description.{up,down}.sql`.
- Config: yaml only (`config.yaml`, see `config.yaml.example`); the app does not read env vars. Mount the file at runtime in containers; never bake it into the image.

## Adding or changing a capability (recipe)

1. **Contract**: in the [`probopass`](https://github.com/kurnhyalcantara/probopass)
   repo, add/extend `openapi/{service}/v1/openapi.yaml` (public operations)
   and run `scripts/generate-rest.sh`; only for a service-to-service RPC or a
   stream, add/extend `proto/probopass/{service}/v1/{service}.proto` and run
   `buf generate`. Release it, then `make proto-update` here to pull the
   generated code.
2. **Domain**: add the entity, invariants, and errors in `internal/domain`.
3. **Migration**: `make migrate-create NAME=create_{name}s`.
4. **Layers**: extend each layer following the `example` slice — `repository`
   (interface + adapters) → `usecase` (+ tests against a fake repository) →
   `delivery/dto` → `delivery/mapper` (+ tests) → `validator` →
   `delivery/http` (strict-server methods + `Register`) and, if the contract
   has an RPC, `delivery/grpc`.
5. **Wire it**: in `container.Build`, construct the repository → usecase →
   handlers, mount the REST handler on the router, and register the gRPC
   handler inside the `GRPCPort > 0` block.
6. **Catalog**: add the success and error rows to `rc_general`/`rc_feature`
   (feature `type` = `"METHOD /route/pattern"` for REST).
7. **Verify**: `make lint test build` — depguard will flag any layering
   mistake.
