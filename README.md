# Rocket Telemetry

Rocket Telemetry is a two-part project for monitoring and operating a rocket telemetry stack:

- `communication-module-safe`: a Go service that reads telemetry from a USB serial link, parses it into structured flight telemetry, streams updates to clients, and sends commands back over serial.
- `rocket-telemetry-dashboard`: a Next.js dashboard for visualizing mission status, vehicle attitude, map position, and flight metrics.

## Current Status

The repository already contains both the backend and the dashboard, but they are not fully wired together yet.

- The Go backend exposes real telemetry and command endpoints over HTTP, WebSocket, and SSE.
- The Next.js dashboard consumes the backend telemetry stream from `rocket-telemetry-dashboard/hooks/use-telemetry.ts`.
- The backend expects the current 16-field fixed-width ASCII telemetry payload over USB serial.

## Repository Layout

```text
.
├── communication-module-safe/   Go telemetry and command service
└── rocket-telemetry-dashboard/  Next.js operations dashboard
```

## Architecture

```text
USB serial device
        |
        v
communication-module-safe
  - reads frames
  - parses 16-field fixed-width telemetry packets
  - stores latest valid status
  - broadcasts updates
  - accepts typed/raw commands
        |
        +--> GET /telemetry/latest
        +--> GET /telemetry              (WebSocket)
        +--> GET /events/telemetry       (SSE)
        +--> POST /command
        |
        v
rocket-telemetry-dashboard
  - consumes backend WebSocket telemetry
  - renders GNSS, barometric altitude, velocity, attitude, battery, and packet data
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

For UI visualization without backend hardware, run the simulated frontend mode:

```bash
npm run dev:simulated
```

By default, the dashboard reads `http://localhost:8080/telemetry/latest` and `ws://localhost:8080/telemetry`. Override those with `NEXT_PUBLIC_TELEMETRY_API_URL` and `NEXT_PUBLIC_TELEMETRY_WS_URL` when needed.

## Backend API

The communication module exposes these endpoints:

- `GET /healthz`: service health and telemetry freshness
- `GET /telemetry/latest`: latest valid parsed telemetry snapshot
- `GET /telemetry`: live WebSocket telemetry stream
- `GET /events/telemetry`: live SSE telemetry stream
- `GET /status/latest`, `GET /system_status`, and `GET /events/system_status`: compatibility aliases
- `POST /command`: send a typed or raw command to the serial link

Telemetry packets are newline-terminated fixed-width ASCII frames: 16 integer fields, 6 characters each, plus `\n` for 97 bytes on the wire. Field order is mission time `HMMSS`, packet number, FSM state, battery percent, ADXL Y, IIM Y, roll x10, pitch x10, velocity cm/s, barometric altitude cm, GNSS latitude `DDMMSS`, GNSS longitude `DDMMSS`, GNSS altitude m, satellites, pressure hPa, and temperature. Latitude is assumed north; longitude is assumed west.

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
- The backend's default allowed browser origins include local Next.js (`3000`) and Vite (`5173`) development ports.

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
