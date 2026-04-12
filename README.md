# Rocket Telemetry

Rocket Telemetry is a two-part project for monitoring and operating a rocket telemetry stack:

- `communication-module-safe`: a Go service that reads telemetry from a serial/XBee link, parses it into structured state, streams updates to clients, and sends commands back to launch control.
- `rocket-telemetry-dashboard`: a Next.js dashboard for visualizing mission status, vehicle attitude, map position, and flight metrics.

## Current Status

The repository already contains both the backend and the dashboard, but they are not fully wired together yet.

- The Go backend exposes real telemetry and command endpoints over HTTP, WebSocket, and SSE.
- The Next.js dashboard currently uses simulated telemetry from `rocket-telemetry-dashboard/hooks/use-telemetry.ts`.
- That means you can work on the UI without hardware, while the communication module is ready to run against a serial device.

## Repository Layout

```text
.
├── communication-module-safe/   Go telemetry and command service
└── rocket-telemetry-dashboard/  Next.js operations dashboard
```

## Architecture

```text
Serial/XBee device
        |
        v
communication-module-safe
  - reads frames
  - parses launch-control protocol
  - stores latest valid status
  - broadcasts updates
  - accepts typed/raw commands
        |
        +--> GET /status/latest
        +--> GET /system_status          (WebSocket)
        +--> GET /events/system_status   (SSE)
        +--> POST /command
        |
        v
rocket-telemetry-dashboard
  - current state: local simulated telemetry
  - future state: consume backend streams/endpoints
```

## Prerequisites

- Go `1.21+`
- Node.js `20+` recommended
- `npm`
- A serial device path if you want to run the communication module against real hardware

## Quick Start

### 1. Run the communication module

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Useful flags:

- `-serial-port`: required serial device path
- `-serial-baud`: defaults to `115200`
- `-listen`: HTTP listen address, defaults to `:8080`
- `-allowed-origins`: allowed browser origins for CORS/WebSocket access
- `-telemetry-stale-after`: how long telemetry can go quiet before being marked stale
- `-raw-log-dir`: optional directory for raw RX/TX serial logs

Environment variables are also supported through the `KMC_*` prefix, including:

- `KMC_LISTEN_ADDR`
- `KMC_SERIAL_PORT`
- `KMC_SERIAL_BAUD`
- `KMC_ALLOWED_ORIGINS`
- `KMC_TELEMETRY_STALE_AFTER`
- `KMC_SERIAL_READ_TIMEOUT`
- `KMC_MAX_FRAME_BYTES`
- `KMC_RAW_LOG_DIR`
- `KMC_WRITE_TIMEOUT`

### 2. Run the dashboard

```bash
cd rocket-telemetry-dashboard
npm install
npm run dev
```

Then open `http://localhost:3000`.

At the moment, the dashboard does not need the backend to render because it uses an in-app telemetry simulation. That makes it useful for UI development, demos, and layout work even when the serial hardware is unavailable.

## Backend API

The communication module exposes these endpoints:

- `GET /healthz`: service health and telemetry freshness
- `GET /status/latest`: latest valid parsed telemetry snapshot
- `GET /system_status`: live WebSocket telemetry stream
- `GET /events/system_status`: live SSE telemetry stream
- `POST /command`: send a typed or raw command to the serial link

Example raw command payload:

```json
{
  "command_type": "RAW_COMMAND",
  "string_value": "SSSTBY|"
}
```

Example valve command payload:

```json
{
  "command_type": "VALVE_COMMAND",
  "valve": "ENGINE_VALVE",
  "uint_value": 1
}
```

## Development Notes

- The repository is organized as two independent projects rather than a single monorepo with shared scripts.
- Frontend dependencies live under `rocket-telemetry-dashboard/package.json`.
- Backend dependencies live under `communication-module-safe/go.mod`.
- If you connect the dashboard to the backend later, remember that the backend's default allowed browser origins are currently set to Vite-style ports (`5173`), so you will likely want to pass `-allowed-origins http://localhost:3000,http://127.0.0.1:3000` for local Next.js development.

## Verification

Useful local checks:

```bash
cd communication-module-safe
go test ./...
```

```bash
cd rocket-telemetry-dashboard
npm run lint
```

## Module Docs

- [communication-module-safe/README.md](communication-module-safe/README.md)
- [rocket-telemetry-dashboard/README.md](rocket-telemetry-dashboard/README.md)
