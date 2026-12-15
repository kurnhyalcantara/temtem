# Changelog

All notable changes to this project are documented in this file.

There is no v1 release yet: every release so far is a beta (`v0.x`), and the
API may still change between them.

## [Unreleased]

### Changed

- **Breaking:** REST is served by a chi router (kingler `httpapi`) and the
  oapi-codegen strict server generated from probopass
  `openapi/example/v1/openapi.yaml`, replacing grpc-gateway and the loopback
  gRPC client. Paths move from `/v1/...` to `/api/v1/...`; list pagination
  takes `page_size`/`page_token` (was `page.page_size`/`page.page_token`); all
  scalar fields are strings (`total_size`, timestamps as RFC 3339).
- **Breaking:** `internal/handler` is now `internal/delivery` with `http`
  (REST), `grpc`, `dto`, and `mapper` (`proto.go`, `rest.go`).
- **Breaking:** the gRPC server is optional and only for service-to-service
  RPCs and streaming: `server.grpc_port: 0` disables it.

- **Breaking:** REST success bodies are wrapped in an envelope: `code` and
  `code_client` (`"00"`), `title` and `detail` from the catalog, and the
  response message under `data`. Clients read the payload from `data`.
- **Breaking:** extra error fields are rendered under `data` in the problem
  document instead of at the top level.
- **Breaking:** migration 000004 renames the catalog tables to `rc_general`
  and `rc_feature` and adds the success code `00`. Apply it with
  `make migrate-up`.

### Added

- `server.rest_callers`: SPIFFE IDs allowed on the REST port, read from
  `X-Forwarded-Client-Cert`. Other callers get HTTP 403 `ERR-ACCESS-001`
  (add the row to `rc_general`). Empty disables the check (local only).

- docs: outbound gRPC adapters to other services use kingler's
  `middleware.ClientAppError()`, so upstream errors arrive as
  `*apperror.Error` with the upstream business code.
