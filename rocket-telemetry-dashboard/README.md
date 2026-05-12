# rocket-telemetry-dashboard

`rocket-telemetry-dashboard` is the Next.js frontend for the Rocket Telemetry stack. It can run against the live Go backend or generate simulated telemetry locally for UI review without USB hardware.

## Modes

- Live mode: reads `GET /telemetry/latest` and `ws://.../telemetry` from `communication-module-safe`.
- Simulated mode: generates telemetry in the browser using the same normalized frontend data path.

## Quick Start

Install dependencies:

```bash
npm install
```

Run with generated telemetry:

```bash
npm run dev:simulated
```

Run against the live backend:

```bash
npm run dev
```

Open `http://localhost:3000`.

## Live Backend Setup

Start the backend separately:

```bash
cd ../communication-module-safe
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

The dashboard defaults to:

- HTTP: `http://localhost:8080/telemetry/latest`
- WebSocket: `ws://localhost:8080/telemetry`

Serial device examples for the backend:

- macOS: prefer `/dev/cu.usbserial-*` or `/dev/cu.usbmodem*`; `/dev/tty.usbserial-*` or `/dev/tty.usbmodem*` may also exist
- Linux: `/dev/ttyUSB0` or `/dev/ttyACM0`
- Windows: `COM3`, `COM4`, or `"\\.\COM10"` for ports above `COM9`

If the dashboard is not running on the same machine as the backend, allow inbound TCP `8080` on the backend machine and set `NEXT_PUBLIC_TELEMETRY_API_URL` to that machine's address. If another computer needs to open the dashboard dev server, allow inbound TCP `3000` on the frontend machine.

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `NEXT_PUBLIC_TELEMETRY_MODE` | `live` | set to `simulated`, `simulation`, or `mock` for generated telemetry |
| `NEXT_PUBLIC_TELEMETRY_API_URL` | `http://localhost:8080` | backend HTTP base URL |
| `NEXT_PUBLIC_TELEMETRY_WS_URL` | derived from API URL | explicit WebSocket telemetry URL |
| `NEXT_PUBLIC_COMMANDS_ENABLED` | `false` | show the command console in simulated mode only |

Examples:

```bash
NEXT_PUBLIC_TELEMETRY_MODE=simulated npm run dev
```

Windows PowerShell:

```powershell
$env:NEXT_PUBLIC_TELEMETRY_MODE="simulated"; npm run dev
```

```bash
NEXT_PUBLIC_TELEMETRY_API_URL=http://192.168.1.50:8080 npm run dev
```

Windows PowerShell:

```powershell
$env:NEXT_PUBLIC_TELEMETRY_API_URL="http://192.168.1.50:8080"; npm run dev
```

## Scripts

| Script | Description |
|---|---|
| `npm run dev` | start Next.js in live mode |
| `npm run dev:simulated` | start Next.js with generated telemetry |
| `npm run build` | production build |
| `npm run start` | start a production build |
| `npm run lint` | run ESLint |

## Telemetry Mapping

The hook in `hooks/use-telemetry.ts` normalizes backend JSON into the UI model.

Direct backend fields displayed:

- mission time
- packet number
- FSM state
- battery percent
- ADXL Y
- IIM Y
- roll
- pitch
- velocity
- barometric altitude
- GNSS latitude/longitude
- GNSS altitude
- satellites
- pressure
- temperature

Frontend-derived fields:

- vertical velocity: computed from barometric altitude over mission time
- Mach: computed as `velocity_m_s / 343`
- flight path: accumulated GNSS positions
- link state: based on backend/WebSocket connection and backend `connection_status`

Known telemetry gaps:

- The payload does not include explicit yaw, so the 3D model receives `yaw = 0`.
- `ADXL Y` and `IIM Y` are displayed as raw values until firmware confirms units/scaling.
- Temperature is interpreted as Celsius.

## Simulated Telemetry

Simulated mode generates realistic-enough packet-shaped data for layout and interaction work. It exercises the same normalization and dashboard components as live mode, but it does not validate backend serial parsing.

## Command Console

The command console is hidden by default.

In live mode, the dashboard polls `${NEXT_PUBLIC_TELEMETRY_API_URL}/healthz` and only shows the `Commands` button when the backend reports `commands_enabled: true`. Enable it in the backend with:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -commands-enabled \
  -listen :8080
```

When enabled, the console posts to `${NEXT_PUBLIC_TELEMETRY_API_URL}/command` and supports:

- valve open/close commands
- launch-control state switch commands
- external-vent default enable/disable commands
- empty commands
- raw command strings

In simulated telemetry mode, command TX is hidden unless `NEXT_PUBLIC_COMMANDS_ENABLED=true` is set. Simulated sends are handled locally and do not contact the backend.

## Development Notes

- The app uses Next.js, React, Tailwind CSS, Leaflet, Recharts, and React Three Fiber.
- Map rendering and the 3D rocket model are loaded dynamically because they depend on browser APIs.
- The primary dashboard page lives in `app/page.tsx`.
- Telemetry wiring lives in `hooks/use-telemetry.ts`.

## Verification

```bash
npm run build
```

Type-only check:

```bash
./node_modules/.bin/tsc --noEmit --incremental false
```

## v0 Note

This dashboard originated from a v0-generated project. The v0 project link is kept here for continuity:

[Continue working on v0](https://v0.app/chat/projects/prj_rtleI6akjjGGjYznON5Obx7XeArC)
