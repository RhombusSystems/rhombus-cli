# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
make generate    # Parse openapi.json → cmd/generated/ (required before build)
make build       # Run generate + compile to ./rhombus binary
make install     # Copy binary to /usr/local/bin
make clean       # Remove binary AND wipe cmd/generated/*.go — re-run `make generate` before next build
```

Requires Go 1.26.1+ (see `go.mod`). Version is injected via ldflags (`-X main.version={{.Version}}`); defaults to "dev" in main.go.

Tests: `go test ./...`. CGO is disabled (`CGO_ENABLED=0`).

`openapi.json` (~8 MB) is checked in at the repo root and is the source of truth for generated commands. Edits to it require `make generate` to propagate into `cmd/generated/`.

### Runtime external dependencies

Some manual commands shell out to native binaries — they must be on `PATH` to test those flows:

- `stitch` — requires `ffmpeg`
- `voice` — requires `sox` and `whisper-cpp`

## Architecture

This is a CLI for the Rhombus physical security platform API, built with Cobra. Entry point is `main.go` → `cmd.Execute()`.

### Two kinds of commands

1. **Auto-generated API commands** (`cmd/generated/`): 69 service files generated from `openapi.json` by the codegen tool (`go run ./codegen/ <spec> <outdir>`). Every operation follows the same pattern: load config → collect flags → merge `--cli-input-json` → POST to `/api/<resource>/<operation>` → format output. Two spec-driven variants: an operation whose `x-auth-scheme` example is a partner scheme, or that declares no `x-auth-org` header, is partner-only and clears `cfg.PartnerOrg` before the call; a `multipart/form-data` operation takes `--field name=value` / `--file [part=]path` and goes through `client.MultipartCall`. Do not hand-edit these files.

2. **Manual commands** (`cmd/`): Complex features that need custom UX — alert management, live footage, WebSocket monitoring, video stitching (ffmpeg), frame analysis, deployment context, AI chat/voice. File map: `alert.go`, `footage.go`, `monitor.go` + `monitor_actions.go`, `stitch.go`, `analyze.go`, `context.go`, `chat.go`, `voice.go`, `configure.go`, `login.go`, plus `root.go` (persistent flags + command registration).

### Internal packages

- **`internal/auth`** — Credential headers for every request (REST, media, WebSocket): API key, mTLS, OAuth (`auth_type=oauth`), partner schemes, `x-auth-org`. Refreshes OAuth access tokens under a lock on `~/.rhombus/credentials.lock`.
- **`internal/client`** — HTTP client with auth handling (API key, mTLS, partner tokens). All API calls go through `APICall(cfg, path, body)` (JSON) or `MultipartCall(cfg, path, fields, files)`; both share auth headers, mTLS and the OAuth 401 refresh-and-retry. Paths served by a service with its own host (`config.Services`: `/api/component*` → component, `/api/search*` and `/api/eventSearchV2*` → search, `/api/robot*` → robot, `/api/guestmanagement*`, `/api/guestExternal*` and `/api/kiosk*` → guest, `/api/integrations*` and `/api/boulevard*` → integrations except `/api/integrations/accessControl*` (`Service.Excludes`; stays on the main endpoint), `/api/billing/subscription*`, `/api/customer*`, `/api/invoice*`, `/api/license*` and `/api/export/deviceLicenses*` → billing, `/api/ble*`, `/api/button*`, `/api/climate*`, `/api/device/health*`, `/api/device/label*`, `/api/deviceconfig*`, `/api/ethernettester*`, `/api/network*`, `/api/occupancy*`, `/api/proximity*`, `/api/relay*`, `/api/sensors*`, `/api/tvos*`, `/api/export/climateEvents*`, `/api/export/environmentalGatewayEvents*`, `/api/export/doorEvents*`, `/api/export/motionEvents*`, `/api/export/proximityEvents*`, `/api/export/proximityLocomotionEvents*`, `/api/export/uptime*`, `/api/export/diagnostic*` and `/api/export/inventory*` → devices (the rest of `/api/export*` and `/api/device*` stays on the main endpoint), matched on whole path segments; no path is served by two services, see `TestServicePrefixesDisjoint`) go to `cfg.ServiceEndpoints[name]` unless it is empty or the request uses a client certificate; everything else goes to `cfg.EndpointURL`. Verbose logging via `--verbose` flag.
- **`internal/config`** — Config loading with precedence: CLI flags > env vars (`RHOMBUS_API_KEY`, `RHOMBUS_PROFILE`, `RHOMBUS_OUTPUT`, `RHOMBUS_ENDPOINT_URL`, `RHOMBUS_COMPONENT_ENDPOINT_URL`, `RHOMBUS_SEARCH_ENDPOINT_URL`, `RHOMBUS_ROBOT_ENDPOINT_URL`, `RHOMBUS_GUEST_ENDPOINT_URL`, `RHOMBUS_INTEGRATIONS_ENDPOINT_URL`, `RHOMBUS_BILLING_ENDPOINT_URL`, `RHOMBUS_DEVICES_ENDPOINT_URL`) > profile INI files (`~/.rhombus/config`, `~/.rhombus/credentials`) > defaults. `config.Services` (`internal/config/services.go`) is the one table of services with their own hosts: path prefixes (and excluded sub-prefixes), US/EU hosts, and override flag/env var/profile key. With no explicit endpoint for a service, `ServiceEndpoints` holds its regional host (`api-component`, `api-search`, `api-robot`, `api-guest`, `api-integrations`, `api-billing`, `api-devices`) when `EndpointURL` is the US or EU default, and no entry for a custom endpoint.
- **`internal/output`** — Output formatting. JSON is implemented; table/text are Phase 2 stubs.
- **`internal/params`** — Flag collection, JSON body building, `--cli-input-json` / `--generate-cli-skeleton` support. Converts kebab-case flags to camelCase for the API.

### Code generation pipeline

`codegen/` has four files: `main.go` (entry), `parser.go` (OpenAPI → service structs), `naming.go` (naming conventions), `writer.go` (Go template rendering + gofmt). Output goes to `cmd/generated/` including `register.go` which wires all services into the root command.

### Key patterns

- Global persistent flags on root: `--profile`, `--output`, `--api-key`, `--endpoint-url`, `--component-endpoint-url`, `--search-endpoint-url`, `--robot-endpoint-url`, `--guest-endpoint-url`, `--integrations-endpoint-url`, `--billing-endpoint-url`, `--devices-endpoint-url` (registered from `config.Services`), `--partner-org`, `--verbose`. These are excluded from API request bodies via `CollectFlags`.
- Partner/multi-tenant: `--partner-org` accepts name or UUID; PersistentPreRunE resolves names to UUIDs via the partner API.
- Auth modes: token (`x-auth-apikey` header), mTLS (client cert/key with custom PEM parsing for negative serial numbers), OAuth2 browser login (stores access + refresh tokens; public PKCE client, no secret).
- WebSocket monitoring uses STOMP 1.2 protocol with heartbeats and reconnection.

### Release

Goreleaser v2 builds for linux/darwin/windows × amd64/arm64. Tags (`v*`) trigger `.github/workflows/release.yml` which publishes to GitHub releases + Homebrew tap.
