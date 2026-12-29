# Rhombus CLI

Command-line interface for the [Rhombus](https://www.rhombus.com) physical security platform API. Provides direct terminal access to cameras, access control, alerts, sensors, and 60+ API resource categories — plus higher-level commands for video stitching, frame analysis, real-time monitoring, and AI-powered chat.

## Installation

### Homebrew (macOS/Linux)

```sh
brew install RhombusSystems/tap/rhombus
```

### Shell script (macOS/Linux)

```sh
curl -fsSL https://raw.githubusercontent.com/RhombusSystems/rhombus-cli/main/install.sh | sh
```

On Linux, this automatically uses `.deb` or `.rpm` packages when a compatible package manager is detected.

### PowerShell (Windows)

```powershell
irm https://raw.githubusercontent.com/RhombusSystems/rhombus-cli/main/install.ps1 | iex
```

### From source

Requires Go 1.26+.

```sh
git clone https://github.com/RhombusSystems/rhombus-cli.git
cd rhombus-cli
make install
```

## Authentication

### Browser login (recommended)

```sh
rhombus login
```

Opens your browser for OAuth2 authentication and stores an OAuth access token and refresh token for the profile. No API key is created; the CLI refreshes the access token automatically. If the login expires or is revoked, commands ask you to run `rhombus login` again.

EU accounts add `--region eu` (stored on the profile, so API, auth and WebSocket calls use the EU hosts):

```sh
rhombus login --region eu
```

For partner accounts, add `--partner`:

```sh
rhombus login --partner
```

If you omit the flag, the CLI checks org-level access first and automatically switches to partner mode when it is denied — so `--partner` is only needed to skip that check.

Profiles set up with an API key or certificate (by `rhombus configure` or an older `rhombus login`) keep working unchanged. `rhombus login --force` switches such a profile to OAuth; the old API key is removed from the profile but not revoked, so delete it in the console if nothing else uses it.

### Manual configuration

```sh
rhombus configure
```

Prompts for an API key, output format, and endpoint URL. Useful when you already have an API key.

### Environment variables

| Variable | Description |
|---|---|
| `RHOMBUS_API_KEY` | API key (overrides credentials file) |
| `RHOMBUS_PROFILE` | Profile name (default: `default`) |
| `RHOMBUS_OUTPUT` | Output format: `json` (`table`/`text` currently fall back to JSON) |
| `RHOMBUS_ENDPOINT_URL` | API endpoint override |
| `RHOMBUS_COMPONENT_ENDPOINT_URL` | Endpoint override for `/api/component*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_SEARCH_ENDPOINT_URL` | Endpoint override for `/api/search*` and `/api/eventSearchV2*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_ROBOT_ENDPOINT_URL` | Endpoint override for `/api/robot*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_GUEST_ENDPOINT_URL` | Endpoint override for `/api/guestmanagement*`, `/api/guestExternal*` and `/api/kiosk*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_INTEGRATIONS_ENDPOINT_URL` | Endpoint override for `/api/integrations*` (except `/api/integrations/accessControl*`) and `/api/boulevard*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_BILLING_ENDPOINT_URL` | Endpoint override for `/api/billing/subscription*`, `/api/customer*`, `/api/invoice*`, `/api/license*` and `/api/export/deviceLicenses*` calls (see [Service endpoints](#service-endpoints)) |
| `RHOMBUS_DEVICES_ENDPOINT_URL` | Endpoint override for `/api/ble*`, `/api/button*`, `/api/climate*`, `/api/device/health*`, `/api/device/label*`, `/api/deviceconfig*`, `/api/ethernettester*`, `/api/network*`, `/api/occupancy*`, `/api/proximity*`, `/api/relay*`, `/api/sensors*`, `/api/tvos*`, `/api/export/climateEvents*`, `/api/export/environmentalGatewayEvents*`, `/api/export/doorEvents*`, `/api/export/motionEvents*`, `/api/export/proximityEvents*`, `/api/export/proximityLocomotionEvents*`, `/api/export/uptime*`, `/api/export/diagnostic*` and `/api/export/inventory*` calls (see [Service endpoints](#service-endpoints)) |

### Service endpoints

Some API services run apart from the main API, and the CLI calls their own hosts directly:

| Service | Calls | Commands | Host | EU host |
|---|---|---|---|---|
| component | `/api/component*` | `rhombus component`, `rhombus elevator` | `https://api-component.rhombussystems.com` | `https://api-component.eu.rhombussystems.com` |
| search | `/api/search*`, `/api/eventSearchV2*` | `rhombus search`, `rhombus elements events`, `rhombus netbox events`, `rhombus onguard events` | `https://api-search.rhombussystems.com` | `https://api-search.eu.rhombussystems.com` |
| robot | `/api/robot*` | `rhombus robot` | `https://api-robot.rhombussystems.com` | `https://api-robot.eu.rhombussystems.com` |
| guest | `/api/guestmanagement*`, `/api/guestExternal*`, `/api/kiosk*` | `rhombus guest-management-kiosk` | `https://api-guest.rhombussystems.com` | `https://api-guest.eu.rhombussystems.com` |
| integrations | `/api/integrations*` except `/api/integrations/accessControl*`, `/api/boulevard*` | `rhombus integrations`, `rhombus org-integrations`, `rhombus webhook-integrations`, `rhombus storage-integrations`, `rhombus iot-integrations`, `rhombus service-management-integrations`, `rhombus incident-management-integrations` | `https://api-integrations.rhombussystems.com` | `https://api-integrations.eu.rhombussystems.com` |
| billing | `/api/billing/subscription*`, `/api/customer*`, `/api/invoice*`, `/api/license*`, `/api/export/deviceLicenses*` | `rhombus license`, `rhombus claimkey`, `rhombus customer`, `rhombus user update-current-user-notification-settings`, `rhombus export export-device-licenses` | `https://api-billing.rhombussystems.com` | `https://api-billing.eu.rhombussystems.com` |
| devices | `/api/ble*`, `/api/button*`, `/api/climate*`, `/api/device/health*`, `/api/device/label*`, `/api/deviceconfig*`, `/api/ethernettester*`, `/api/network*`, `/api/occupancy*`, `/api/proximity*`, `/api/relay*`, `/api/sensors*`, `/api/tvos*`, `/api/export/climateEvents*`, `/api/export/environmentalGatewayEvents*`, `/api/export/doorEvents*`, `/api/export/motionEvents*`, `/api/export/proximityEvents*`, `/api/export/proximityLocomotionEvents*`, `/api/export/uptime*`, `/api/export/diagnostic*`, `/api/export/inventory*` | `rhombus ble`, `rhombus button`, `rhombus climate`, `rhombus device-config`, `rhombus device-health`, `rhombus device-label`, `rhombus occupancy`, `rhombus proximity`, `rhombus relay`, `rhombus sensor`, `rhombus tvos-config`, `rhombus export` (`export-climate-events`, `export-environmental-gateway-events`, `export-door-events`, `export-motion-events`, `export-proximity-events`, `export-proximity-locomotion-events`, `export-uptime`, `export-diagnostic`, `export-inventory`) | `https://api-devices.rhombussystems.com` | `https://api-devices.eu.rhombussystems.com` |

Paths match on whole segments: `/api/search/...` goes to the search host, `/api/searchFoo/...` does not. The access control integrations (`/api/integrations/accessControl/...`: `rhombus access-control-integrations`, `rhombus access-control`) are not the integrations service's and stay on the main endpoint, of `/api/export/...` only the device licenses export (`rhombus export export-device-licenses`) is billing's and only the nine exports listed above are devices': the other exports (`export-users`, `export-audit`, `export-people-count-events`, ...) stay on the main endpoint, and of `/api/device/...` only `/api/device/health/...` and `/api/device/label/...` are devices'. Override a service's host with its flag, environment variable, or key in the profile's section of `~/.rhombus/config` (in that order of precedence):

| Service | Flag | Environment variable | Profile key |
|---|---|---|---|
| component | `--component-endpoint-url` | `RHOMBUS_COMPONENT_ENDPOINT_URL` | `component_endpoint_url` |
| search | `--search-endpoint-url` | `RHOMBUS_SEARCH_ENDPOINT_URL` | `search_endpoint_url` |
| robot | `--robot-endpoint-url` | `RHOMBUS_ROBOT_ENDPOINT_URL` | `robot_endpoint_url` |
| guest | `--guest-endpoint-url` | `RHOMBUS_GUEST_ENDPOINT_URL` | `guest_endpoint_url` |
| integrations | `--integrations-endpoint-url` | `RHOMBUS_INTEGRATIONS_ENDPOINT_URL` | `integrations_endpoint_url` |
| billing | `--billing-endpoint-url` | `RHOMBUS_BILLING_ENDPOINT_URL` | `billing_endpoint_url` |
| devices | `--devices-endpoint-url` | `RHOMBUS_DEVICES_ENDPOINT_URL` | `devices_endpoint_url` |

A service's calls use the main endpoint instead when:

- the main endpoint is custom (`--endpoint-url`, `RHOMBUS_ENDPOINT_URL` or `endpoint_url` set to anything other than the US or EU default) and no endpoint is set for that service, or
- the profile authenticates with a client certificate.

### Profiles

Manage multiple accounts or environments with named profiles:

```sh
rhombus login --profile staging
rhombus camera get-minimal-camera-state-list --profile staging
```

Credentials are stored in `~/.rhombus/credentials` (file permissions 600) and config in `~/.rhombus/config`.

## Usage

```
rhombus <command> [subcommand] [flags]
```

### Global flags

```
--profile string                 Configuration profile (default: "default")
--output string                  Output format: json (default; table/text fall back to JSON)
--api-key string                 Override API key
--endpoint-url string            Override API endpoint
--component-endpoint-url string  Override the endpoint for /api/component* calls
--search-endpoint-url string     Override the endpoint for /api/search* and /api/eventSearchV2* calls
--robot-endpoint-url string      Override the endpoint for /api/robot* calls
--guest-endpoint-url string      Override the endpoint for /api/guestmanagement*, /api/guestExternal* and /api/kiosk* calls
--integrations-endpoint-url string  Override the endpoint for /api/integrations* and /api/boulevard* calls except /api/integrations/accessControl*
--billing-endpoint-url string    Override the endpoint for /api/billing/subscription*, /api/customer*, /api/invoice*, /api/license* and /api/export/deviceLicenses* calls
--devices-endpoint-url string    Override the endpoint for /api/ble*, /api/button*, /api/climate*, /api/device/health*, /api/device/label*, /api/deviceconfig*, /api/ethernettester*, /api/network*, /api/occupancy*, /api/proximity*, /api/relay*, /api/sensors*, /api/tvos*, /api/export/climateEvents*, /api/export/environmentalGatewayEvents*, /api/export/doorEvents*, /api/export/motionEvents*, /api/export/proximityEvents*, /api/export/proximityLocomotionEvents*, /api/export/uptime*, /api/export/diagnostic* and /api/export/inventory* calls
--partner-org string             Client org name or UUID (partner accounts)
--verbose                        Print full HTTP request and response details
```

## Commands

### Generated API commands

69 resource commands are auto-generated from the Rhombus OpenAPI spec, covering the full API surface. Examples:

```sh
# List all cameras
rhombus camera get-minimal-camera-state-list

# Get camera details
rhombus camera get-full-camera-state --camera-uuid <uuid>

# List recent alerts
rhombus event get-policy-alerts-v2

# Get alert details with bounding boxes
rhombus event get-policy-alert-details --alert-uuid <uuid>

# Manage locations
rhombus location get-locations

# Door access control
rhombus door-controller grant-access --door-uuid <uuid>
```

Every generated command supports:

- `--generate-cli-skeleton` — prints a JSON template of all accepted parameters
- `--cli-input-json '<json>'` or `--cli-input-json file://params.json` — pass complex request bodies as JSON

**Resource categories:** access-control, alert-monitoring, audio-gateway, badge-reader, camera, climate, door, door-controller, doorbell-camera, elevator, event, event-search, export, face-recognition-event, face-recognition-person, feature, integrations, location, lockdown-plan, logistics, oauth, occupancy, org, partner, permission, policy, report, rules, scene-query, schedule, search, sensor, user, vehicle, video, webhook-integrations, and more.

### Alert management

```sh
# Recent alerts (optionally filtered by camera)
rhombus alert recent --camera "Front Lobby" --max 10

# Download alert thumbnail
rhombus alert thumb <alert-uuid> --output thumb.jpg

# Download alert video clip
rhombus alert download <alert-uuid> --output clip.mp4

# Open alert clip in browser
rhombus alert play <alert-uuid>
```

### Live footage

```sh
# Open live view for a camera
rhombus footage "Front Lobby"

# Jump to a specific time
rhombus footage "Front Lobby" --start "5m ago"
rhombus footage "Front Lobby" --start 1711900800000
```

Starts a local HTTP server with an authenticated player and opens your browser.

### Real-time alert monitoring

```sh
# Stream policy alerts as they fire
rhombus monitor

# Include all event types
rhombus monitor --all-events

# JSON output for piping
rhombus monitor --json
```

Connects via WebSocket (STOMP protocol) with automatic reconnection.

### Video stitching

Requires `ffmpeg`.

```sh
# Stitch events across cameras at a location
rhombus stitch --location "HQ" --start "2h ago" --end "1h ago"

# Specific cameras with buffer
rhombus stitch --camera "Entrance" --camera "Lobby" --start "30m ago" --buffer 5
```

Creates a grid-layout MP4 with timestamp overlays from events across multiple cameras.

### Frame analysis

```sh
# Analyze alert frames
rhombus analyze alert <alert-uuid>

# Analyze footage across cameras at a location
rhombus analyze footage --location "HQ" --start "1h ago" --end "30m ago"

# Include motion metadata, output raw frames
rhombus analyze footage "Lobby Cam" --start "2h ago" --include-motion --raw
```

Extracts intelligently-sampled frames with activity detection metadata. Outputs a manifest suitable for external ML pipelines.

### Deployment context

```sh
# Generate full snapshot of all locations and cameras with stills
rhombus context generate

# Details for a specific location or camera
rhombus context location "HQ"
rhombus context camera "Front Lobby"
```

Produces a structured manifest of your deployment — locations, cameras, hardware info, coordinates, and current stills.

### AI chat (Rhombus MIND)

```sh
# Interactive chat
rhombus chat

# Voice-powered chat (requires sox and whisper-cpp)
rhombus voice --model base
```

Natural language interface to your Rhombus deployment. The chat agent can execute CLI commands on your behalf.

### Claude Code plugins

Rhombus publishes a [Claude Code](https://claude.com/claude-code) plugin marketplace at [RhombusSystems/claude-code-plugins](https://github.com/RhombusSystems/claude-code-plugins) with three plugins — `rhombus-developer`, `rhombus-user`, and `rhombus-partner` — that add Rhombus-aware commands, agents, and skills to Claude Code.

When the CLI runs inside Claude Code, it emits a one-line install hint so Claude Code can offer to set up the matching plugin (the partner plugin when you're in a `--partner-org`/partner context, otherwise the user plugin). The hint is written only when the `CLAUDECODE` environment variable is set, goes to stderr on its own line, and is stripped by Claude Code before it reaches the model — so it never appears for users running the CLI directly and never affects command output or pipelines.

To add the marketplace and enable a plugin yourself:

```sh
# In Claude Code:
/plugin marketplace add RhombusSystems/claude-code-plugins
/plugin enable rhombus-user      # or rhombus-developer / rhombus-partner
```

### Partner accounts

For partner/multi-tenant organizations, pass `--partner-org` to operate on a client org:

```sh
rhombus camera get-minimal-camera-state-list --partner-org "Acme Corp"
rhombus camera get-minimal-camera-state-list --partner-org <org-uuid>
```

Name matching is case-insensitive and substring-based. If multiple orgs match, you'll be prompted to select one.

Note: `--partner-org` selects which client org a command *operates on*; to *authenticate* the CLI as a partner account in the first place, log in with `rhombus login --partner`.

Partner-only commands (`partner`, `partner-portal`, and the partner `...-for-client-org` / partner-user / partner-permission operations) always run as your partner organization: they never send `--partner-org` or a profile's client org, because those endpoints refuse it. Their `--help` says so.

### Partner quoting and ordering

```sh
# Price book and quotes on your deal-registered opportunities
rhombus partner-portal get-quote-products
rhombus partner-portal get-opportunity-quotes --cli-input-json '{"opportunityId":"006..."}'
rhombus partner-portal create-quote --cli-input-json file://quote.json
rhombus partner-portal get-quote --cli-input-json '{"quoteId":"a2q..."}'   # poll until priced

# Place the order: attach the PO (PDF, 24 MB max). Keep the same portalFileId when retrying.
rhombus partner-portal upload-p-o-to-opp \
  --field opportunityId=006... --field poNumber=PO-1234 --field portalFileId=$(uuidgen) \
  --file ./PO-1234.pdf

# Approved MSPs: self-provision licenses into the pool (quote, then accept)
rhombus partner get-license-catalog
rhombus partner quote-pool-order --request-id order-1 --product-code <sku> --quantity 10 --auto-renew false
rhombus partner accept-pool-order --cli-input-json '{"orderId":"006...","acknowledgement":{"agreed":true,"typedName":"Jane Doe"}}'
```

Multipart uploads (`partner-portal upload-p-o-to-opp`, `upload-mdf-claim-file`, and the `upload` group) take each form field as `--field name=value` and the file as `--file path`.

## Configuration files

| Path | Purpose |
|---|---|
| `~/.rhombus/config` | Default output format, endpoint URL (INI) |
| `~/.rhombus/credentials` | OAuth tokens, API keys and cert paths per profile (INI, 600 perms) |
| `~/.rhombus/certs/<profile>/` | Client certificates and private keys (certificate profiles from older logins) |

## Configuration precedence

1. CLI flags
2. Environment variables
3. Profile config files
4. Defaults

## Platforms

| OS | Architectures |
|---|---|
| macOS | amd64, arm64 |
| Linux | amd64, arm64 |
| Windows | amd64, arm64 |

## License

MIT
