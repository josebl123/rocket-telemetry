# rocket-telemetry-dashboard

`rocket-telemetry-dashboard` is the Next.js frontend for the Rocket Telemetry stack. It can run against the Go backend in live USB mode, against the backend in CSV replay mode, or generate simulated telemetry locally for UI review without hardware.

## Modes

- Live mode: reads `GET /telemetry/latest` and `ws://.../telemetry` from `communication-module-safe`, whether the backend source is USB serial or CSV replay.
- Simulated mode: generates telemetry in the browser using the same normalized frontend data path.

## Prerequisites

- Node.js 20 or newer.
- npm.
- For backend-backed mode: the Go backend running and reachable from the browser.

## Quick Start

Install dependencies:

```bash
npm install
```

Run with generated telemetry:

```bash
npm run dev:simulated
```

On Windows PowerShell:

```powershell
$env:NEXT_PUBLIC_TELEMETRY_MODE="simulated"; npm run dev
```

Run against the backend:

```bash
npm run dev
```

Open `http://localhost:3000`.

## Backend Setup

Start the backend separately:

```bash
cd ../communication-module-safe
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

For CSV replay instead of USB serial:

```bash
cd ../communication-module-safe
go run ./cmd/communication-module-safe \
  -telemetry-source csv \
  -telemetry-csv-path /path/to/log.csv \
  -telemetry-csv-rate-hz 100 \
  -listen :8080
```

The dashboard defaults to:

- HTTP: `http://localhost:8080/telemetry/latest`
- WebSocket: `ws://localhost:8080/telemetry`

Check backend health before debugging the frontend:

```bash
curl http://localhost:8080/healthz
```

In CSV replay mode, the dashboard remains in frontend live mode. When the backend finishes the file, the UI shows `Replay Complete` and keeps the last sample visible.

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

For repeated local runs, create `.env.local` in this directory:

```dotenv
NEXT_PUBLIC_TELEMETRY_API_URL=http://localhost:8080
NEXT_PUBLIC_TELEMETRY_MODE=live
NEXT_PUBLIC_COMMANDS_ENABLED=false
```

Switch `.env.local` to simulated mode when no hardware/backend is available:

```dotenv
NEXT_PUBLIC_TELEMETRY_MODE=simulated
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
- battery voltage
- IMU gyro X/Y/Z
- ground speed
- Baro Altitude
- GNSS latitude/longitude
- GNSS fix type
- GNSS horizontal/vertical accuracy
- satellites
- pressure
- barometric temperature

The compact `Telemetry Data` panel intentionally shows only Baro Altitude, vertical velocity, ground speed, and GNSS horizontal/vertical accuracy. Battery, temperature, pressure, ADXL magnitude, GNSS state, and gyro values live in the status bar, gauges, map, chart, and vehicle-attitude areas instead of that panel.

Frontend-derived fields:

- ADXL magnitude: computed from ADXL X/Y/Z and smoothed for display
- vertical velocity: computed from barometric altitude over a 0.5 s mission-time window
- Mach: computed as `gnss_ground_speed_m_s / 343`
- flight path: accumulated GNSS positions
- 3D attitude: estimated with a frontend-only gyro + accelerometer filter
- link state: based on backend/WebSocket connection and backend `connection_status`

Known telemetry gaps:

- The attitude filter calibrates gyro bias from the first second when the board appears still; otherwise it skips calibration.
- The accelerometer initializes and slowly corrects pitch/roll only when `|accel|` is between `0.85g` and `1.15g`.
- The payload does not include absolute yaw, so yaw remains relative and can drift.
- The 3D attitude is visual only; it is not flight-critical attitude.
- Battery is shown as voltage because pack chemistry/cell count thresholds are not configured yet.
- IMU temp fields are received but not emphasized; barometric temperature is the primary displayed temperature.

## Simulated Telemetry

Simulated mode generates realistic-enough packet-shaped data for layout and interaction work. It exercises the same normalization and dashboard components as live mode, but it does not validate backend serial parsing.

Generated fields include barometric altitude, ground speed, IMU acceleration, IMU gyro X/Y/Z, ADXL acceleration, pressure, barometric temperature, battery voltage, GNSS position, GNSS fix/accuracy, satellites, freshness, and a placeholder `crc16`.

Simulated telemetry never contacts the backend. Commands in simulated mode are local UI simulations when `NEXT_PUBLIC_COMMANDS_ENABLED=true`.

## Command Console

The command console is hidden by default.

In live mode, the dashboard polls `${NEXT_PUBLIC_TELEMETRY_API_URL}/healthz` and only shows the `Commands` button when the backend reports `commands_enabled: true`. Enable it in the backend with:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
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

## Troubleshooting

- No data in live mode: confirm the backend is running and `curl http://localhost:8080/healthz` works.
- CSV replay ended: `Replay Complete` is expected; restart the backend to replay the file again.
- Browser console shows WebSocket/CORS errors: set `NEXT_PUBLIC_TELEMETRY_API_URL` to the backend address and start the backend with `-allowed-origins http://<dashboard-ip>:3000` for remote dashboards.
- Commands button is hidden: live mode requires backend `commands_enabled: true`; simulated mode requires `NEXT_PUBLIC_COMMANDS_ENABLED=true`.
- No USB hardware available: run `npm run dev:simulated` on macOS/Linux or set `NEXT_PUBLIC_TELEMETRY_MODE=simulated` before `npm run dev`.

## v0 Note

This dashboard originated from a v0-generated project. The v0 project link is kept here for continuity:

[Continue working on v0](https://v0.app/chat/projects/prj_rtleI6akjjGGjYznON5Obx7XeArC)
