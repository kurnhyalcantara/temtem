# temtem

Production-grade Go microservice template — the standard blueprint for new
services. Layered Clean Architecture (organized by responsibility, not by
feature), a public REST API on chi + OpenAPI (oapi-codegen strict server) with
optional internal gRPC, PostgreSQL, Redis,
OpenTelemetry + Prometheus, Docker, and GitHub Actions CI.

The repository ships with one complete reference slice — `example`
(a CRUD resource: create/get/list/update/delete with token-based list
pagination) — exercising every layer of the architecture. Read
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the rules; mirror the
`example` slice's shape for new capabilities.

## Requirements

- Go 1.25+
- Postgres + Redis reachable for local dev — either the shared `koer-network`
  Postgres/Redis from the infernape platform (what `deployments/docker-compose.yml`
  joins), or your own local instances; `deployments/docker-compose.yml` itself
  only adds temtem as an upstream, it doesn't start Postgres/Redis
- Contracts (OpenAPI for REST, protobuf for gRPC) live in
  [`github.com/kurnhyalcantara/probopass`](https://github.com/kurnhyalcantara/probopass);
  this service imports the generated Go code as a module dependency. `make
  proto-update` pulls the latest.


## Quickstart

```sh
cp config.yaml.example config.yaml   # fill in real values; see Configuration below
make migrate-up                      # embedded migrations, same config.yaml
make run
```

Smoke test over REST (:8080). `server.rest_callers` is empty in the example
config, so the caller check is off locally:

```sh
# create → {"code":"00",…,"data":{"example":{…}}}
curl -s -X POST localhost:8080/api/v1/examples -d '{"name":"foo","description":"bar"}'

# read one
curl -s localhost:8080/api/v1/examples/<id>

# list (paginated)
curl -s 'localhost:8080/api/v1/examples?page_size=20'

# update
curl -s -X PATCH localhost:8080/api/v1/examples/<id> -d '{"name":"foo2","description":"baz"}'

# delete → "data": {}
curl -s -X DELETE localhost:8080/api/v1/examples/<id>
```

gRPC (service-to-service and streaming only) is on :9090 when
`server.grpc_port` is set (reflection enabled — `grpcurl -plaintext
localhost:9090 list`); `grpc_port: 0` disables it.
Ops endpoints on :9100: `/metrics`, `/healthz`, `/readyz`.

## Commands

| Command | Purpose |
|---|---|
| `make run` / `make build` | run / build `cmd/server` |
| `make test` | unit tests (race + coverage) |
| `make test-integration` | integration tests (needs compose services + migrations) |
| `make lint` | golangci-lint, including depguard architecture rules |
| `make proto-update` | pull the latest generated code from the probopass contract repo |
| `make migrate-up` / `make migrate-down` | apply all / roll back one migration (`temtem migrate down N` for more) |
| `make migrate-create NAME=...` | create the next empty up/down migration pair |
| `make docker-build` | build the production image |
| `make compose-up` / `make compose-down` | start / stop temtem against the shared `koer-network` |
| `make compose-migrate` | run `migrate up` inside the app image on the compose network |

## Project structure

```
cmd/server/       cobra CLI: serve (config → container → run) + version
config/           config loader (config.yaml only)
internal/
  domain/         pure domain models and invariants
  usecase/        application logic (interface + impl; tests against a fake repo)
  repository/     outbound port (interface) + adapters (postgres.go, redis_cache.go)
  validator/      input validation → apperror.CodeInvalidArgument
  delivery/       inbound adapters: http (REST strict server), grpc, dto, mapper
container/        composition root (Build wires everything; Close tears it down)
migrations/       SQL files, embedded into the binary (`embed.go`)
deployments/      Dockerfile + docker-compose
test/integration/ integration tests (`-tags=integration`)
docs/             architecture guidelines
```

OpenAPI and proto contracts and their generated Go code live in the centralized
[`probopass`](https://github.com/kurnhyalcantara/probopass) repository and are
consumed as a module dependency.

## Configuration

The app reads a single yaml file, `config.yaml`, and nothing else: there are no
built-in defaults and environment variables are **not** read. Every key in
`config.yaml.example` is required (`app.version` and `telemetry.*` aside);
startup fails listing any that are missing.

- **Local:** `cp config.yaml.example config.yaml` (gitignored and
  dockerignored — it holds secrets). `temtem serve` reads `./config.yaml`; use
  The path is fixed (relative to the working directory); a missing file is
  always an error.
- **Docker / Compose:** never `COPY` the file into the image. Bind-mount it at
  runtime — the image's working directory is `/etc/temtem`, so `serve` reads `/etc/temtem/config.yaml`:
  `-v ./config.yaml:/etc/temtem/config.yaml:ro`. The container runs as a
  nonroot user (uid 65532), so the file must be readable by it
  (`chmod 644 config.yaml`).
- **Kubernetes:** keep the file in a `Secret` (or a `ConfigMap` for
  non-secrets), mount it as a volume at `/etc/temtem`, and
  `kubectl rollout restart` after changing it (config is read once at start).
  Mount the directory rather than using `subPath`, which doesn't pick up
  Secret updates.
- **Migrations** are embedded in the binary and use the same file:
  `temtem migrate <up|down N|goto V|force V|version|create NAME>` (the `make
  migrate-*` targets wrap it). There is no separate `.env` or migrate CLI.
  `postgres.host` must resolve from wherever it runs — `localhost` on your
  machine, `koer-postgres` inside the compose network (`make compose-migrate`
  mounts `./config.yaml`). The path is fixed, so if the two differ, change the
  host in the file or point the compose volume at a second file (e.g.
  `./config.compose.yaml:/etc/temtem/config.yaml:ro`). In Kubernetes, run it
  as an init container with the same mounted config:

  ```yaml
  initContainers:
    - name: migrate
      image: temtem:latest
      args: ["migrate", "up"]
      volumeMounts: [{name: config, mountPath: /etc/temtem, readOnly: true}]
  ```

  Concurrent runs are safe (Postgres advisory lock). Use `force V` only to
  recover from a failed (dirty) migration, and always pass an explicit `N` to
  `down`.

## Using this template for a new service

1. Copy the repo; replace module path `github.com/kurnhyalcantara/temtem`.
2. Replace the `example` slice with your first real capability following
   [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#adding-or-changing-a-capability-recipe).
3. Update `app.name` in config and the compose/CI image names.
