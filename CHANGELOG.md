# Changelog

All notable changes to this project are documented in this file.

There is no v1 release yet: every release so far is a beta (`v0.x`), and the
API may still change between them.

## [Unreleased]

### Changed

- **Breaking:** REST success bodies are wrapped in an envelope: `code` and
  `code_client` (`"00"`), `title` and `detail` from the catalog, and the
  response message under `data`. Clients read the payload from `data`.
- **Breaking:** extra error fields are rendered under `data` in the problem
  document instead of at the top level.
- **Breaking:** migration 000004 renames the catalog tables to `rc_general`
  and `rc_feature` and adds the success code `00`. Apply it with
  `make migrate-up`.

### Added

- docs: outbound gRPC adapters to other services use kingler's
  `middleware.ClientAppError()`, so upstream errors arrive as
  `*apperror.Error` with the upstream business code.
