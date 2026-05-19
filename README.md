# Rocket Telemetry

Rocket Telemetry is a two-part stack for receiving rocket telemetry over USB serial and visualizing it in a live operations dashboard.

- `communication-module-safe`: Go backend that reads the USB serial stream, parses fixed-width telemetry packets, stores the latest valid frame, exposes health/API endpoints, and broadcasts live updates.
- `rocket-telemetry-dashboard`: Next.js frontend that consumes the backend stream or generates simulated telemetry for UI visualization without hardware.

## Repository Layout

```text
.
├── communication-module-safe/   Go telemetry and command service
└── rocket-telemetry-dashboard/  Next.js operations dashboard
```

## Data Flow

```text
USB serial telemetry source
        |
        v
communication-module-safe
  - reads newline-terminated serial frames
  - parses 16 fixed-width ASCII integer fields
  - stores latest valid telemetry
  - optionally forwards GPS position to a tracker serial port
  - broadcasts WebSocket/SSE updates
  - exposes health/latest endpoints
        |
        +--> GET /telemetry/latest
        +--> GET /telemetry              WebSocket
        +--> GET /events/telemetry       SSE
        +--> POST /command               optional serial TX, disabled by default
        +--> tracker serial TX           optional P,xa,ya,za,xr,yr,zr,;
        |
        v
rocket-telemetry-dashboard
  - live mode: consumes backend telemetry
  - simulated mode: generates frontend-only telemetry
  - command console: shown only when command TX is enabled
```

## Quick Start

### Simulated Dashboard

Use this when you want to inspect the UI without USB hardware or the backend.

```bash
cd rocket-telemetry-dashboard
npm install
npm run dev:simulated
```

Open `http://localhost:3000`.

### Live Stack

Terminal 1:

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Enable command TX only when you intentionally want the dashboard/backend to write commands back to the flight serial device:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -commands-enabled \
  -listen :8080
```

With optional tracker forwarding:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -tracker-serial-port /dev/ttyUSB1 \
  -tracker-antenna-x -34.603722 \
  -tracker-antenna-y -58.381592 \
  -tracker-antenna-z 25 \
  -listen :8080
```

Terminal 2:

```bash
cd rocket-telemetry-dashboard
npm install
npm run dev
```

Open `http://localhost:3000`.

## Ports By Operating System

The backend needs two kinds of ports:

- USB serial device: passed with `-serial-port`.
- HTTP server port: defaults to `:8080`, used by the dashboard.

The frontend uses HTTP port `3000` by default.

### macOS

Find the USB serial device:

```bash
ls /dev/cu.usb*
ls /dev/cu.usbmodem*
ls /dev/tty.usb*
ls /dev/tty.usbmodem*
```

For apps that initiate a serial connection, macOS commonly works best with `/dev/cu.*`. The matching `/dev/tty.*` device may also exist, but `/dev/cu.*` is usually the first one to try.

Run the backend with the matching device:

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -serial-port /dev/cu.usbserial-0001 \
  -listen :8080
```

If no USB serial device is connected, `zsh` may print `no matches found` for those patterns. That is expected.

If another app has the device open, close serial monitors, Arduino IDE, VS Code serial tools, or terminal sessions using that device.

### Linux

Find the USB serial device:

```bash
ls /dev/ttyUSB*
ls /dev/ttyACM*
```

Run the backend:

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

If you get a permission error, add your user to the serial group and log out/in:

```bash
sudo usermod -aG dialout "$USER"
```

Some distros use `uucp` or `lock` instead of `dialout`.

### Windows

Find the COM port in Device Manager under **Ports (COM & LPT)**. It usually appears as `COM3`, `COM4`, etc.

PowerShell example:

```powershell
cd communication-module-safe
go run ./cmd/communication-module-safe -serial-port COM3 -listen :8080
```

For ports above `COM9`, use the extended Windows device path:

```powershell
go run ./cmd/communication-module-safe -serial-port "\\.\COM10" -listen :8080
```

Close any other serial monitor before starting the backend.

### HTTP/Firewall Notes

- If the dashboard runs on the same machine as the backend, `localhost:8080` and `localhost:3000` are enough.
- If another computer needs to open the dashboard, allow inbound TCP traffic to port `3000`.
- If the dashboard runs on another computer and must reach the backend, allow inbound TCP traffic to port `8080` on the backend machine and set `NEXT_PUBLIC_TELEMETRY_API_URL` accordingly.
- The backend default CORS/WebSocket origins allow local Next.js and Vite dev URLs. For remote dashboards, pass `-allowed-origins http://<dashboard-ip>:3000`.

## Telemetry Packet

The backend expects one newline-terminated fixed-width ASCII packet:

- 16 integer fields
- 6 ASCII characters per field
- `96` bytes after trimming `\n`
- `97` bytes on the wire including `\n`
- fields are space-padded, right-justified integers

Field order:

| # | Raw field | Backend JSON | Conversion |
|---|---|---|---|
| 1 | mission time `HMMSS` | `mission_time_hmmss`, `mission_time_seconds` | parsed to seconds |
| 2 | packet number | `packet_number` | raw integer |
| 3 | FSM state | `fsm_state` | raw integer |
| 4 | battery percent | `battery_percent` | raw integer |
| 5 | ADXL Y | `adxl_y` | raw integer, unit not confirmed |
| 6 | IIM Y | `iim_y` | raw integer, unit not confirmed |
| 7 | roll x10 | `roll_degrees`, `raw_roll_tenths` | divided by 10 |
| 8 | pitch x10 | `pitch_degrees`, `raw_pitch_tenths` | divided by 10 |
| 9 | velocity cm/s | `velocity_cm_s`, `velocity_m_s` | divided by 100 |
| 10 | barometric altitude cm | `baro_altitude_cm`, `baro_altitude_m` | divided by 100 |
| 11 | GNSS latitude `DDMMSS` | `gnss_latitude` | north, converted to decimal degrees |
| 12 | GNSS longitude `DDMMSS` | `gnss_longitude` | west, converted to negative decimal degrees |
| 13 | GNSS altitude m | `gnss_altitude_m` | raw integer |
| 14 | satellites | `satellites` | raw integer |
| 15 | pressure hPa | `pressure_hpa`, `pressure_kpa` | divided by 10 for kPa |
| 16 | temperature | `temperature_celsius` | interpreted as Celsius |

The payload does not currently include yaw. The dashboard keeps yaw at `0` until firmware exposes an explicit yaw/heading field or confirms that another field represents it.

## Tracker Forwarding

If `-tracker-serial-port` is configured, the backend writes one tracker packet for every valid telemetry frame:

```text
P,xa,ya,za,xr,yr,zr,;\n
```

Current mapping:

- `xa,ya,za`: configured antenna/computer position from `-tracker-antenna-x`, `-tracker-antenna-y`, `-tracker-antenna-z`.
- `xr,yr,zr`: rocket GNSS position from telemetry: latitude, longitude, altitude meters.
- `;`: explicit end-of-payload marker before the newline.

That means `x=latitude`, `y=longitude`, and `z=altitude_m` until a different tracker coordinate convention is defined.

## Backend API

- `GET /healthz`: health, command capability, telemetry freshness, last raw frame, last parser/transport errors, subscriber count.
- `GET /telemetry/latest`: latest valid parsed telemetry snapshot.
- `GET /telemetry`: WebSocket stream of telemetry snapshots.
- `GET /events/telemetry`: SSE stream of telemetry snapshots.
- `POST /command`: send a typed or raw command back to the serial device when `-commands-enabled` is set; otherwise returns `403`.

Compatibility aliases:

- `GET /status/latest`
- `GET /system_status`
- `GET /events/system_status`

## Configuration

Backend configuration is available as flags or `KMC_*` environment variables:

| Flag | Env var | Default |
|---|---|---|
| `-listen` | `KMC_LISTEN_ADDR` | `:8080` |
| `-serial-port` | `KMC_SERIAL_PORT` | required |
| `-serial-baud` | `KMC_SERIAL_BAUD` | `115200` |
| `-commands-enabled` | `KMC_COMMANDS_ENABLED` | `false` |
| `-tracker-serial-port` | `KMC_TRACKER_SERIAL_PORT` | empty |
| `-tracker-serial-baud` | `KMC_TRACKER_SERIAL_BAUD` | `115200` |
| `-tracker-antenna-x` | `KMC_TRACKER_ANTENNA_X` | `0` |
| `-tracker-antenna-y` | `KMC_TRACKER_ANTENNA_Y` | `0` |
| `-tracker-antenna-z` | `KMC_TRACKER_ANTENNA_Z` | `0` |
| `-allowed-origins` | `KMC_ALLOWED_ORIGINS` | local Next.js and Vite origins |
| `-telemetry-stale-after` | `KMC_TELEMETRY_STALE_AFTER` | `4s` |
| `-serial-read-timeout` | `KMC_SERIAL_READ_TIMEOUT` | `1s` |
| `-max-frame-bytes` | `KMC_MAX_FRAME_BYTES` | `256` |
| `-raw-log-dir` | `KMC_RAW_LOG_DIR` | empty |
| `-write-timeout` | `KMC_WRITE_TIMEOUT` | `5s` |

Frontend configuration:

| Env var | Default | Purpose |
|---|---|---|
| `NEXT_PUBLIC_TELEMETRY_API_URL` | `http://localhost:8080` | HTTP backend base URL |
| `NEXT_PUBLIC_TELEMETRY_WS_URL` | derived from API URL | WebSocket telemetry URL |
| `NEXT_PUBLIC_TELEMETRY_MODE` | `live` | set to `simulated` for generated telemetry |
| `NEXT_PUBLIC_COMMANDS_ENABLED` | `false` | show simulated command console when `NEXT_PUBLIC_TELEMETRY_MODE=simulated` |

## Frontend Command Console

The command console is disabled by default. In live mode the dashboard reads `GET /healthz` and only shows the `Commands` button when the backend reports `commands_enabled: true`.

When enabled, it sends `POST /command` requests to `NEXT_PUBLIC_TELEMETRY_API_URL` and supports:

- valve open/close commands
- launch-control state switch commands
- external-vent default enable/disable commands
- empty commands
- raw command strings

In simulated telemetry mode, command TX stays hidden unless `NEXT_PUBLIC_COMMANDS_ENABLED=true` is set. Simulated sends are handled locally and do not contact the backend.

## Verification

Backend:

```bash
cd communication-module-safe
go test ./...
```

Frontend:

```bash
cd rocket-telemetry-dashboard
npm run build
```

For type-only frontend validation:

```bash
cd rocket-telemetry-dashboard
./node_modules/.bin/tsc --noEmit --incremental false
```

## Module Docs

- [communication-module-safe/README.md](communication-module-safe/README.md)
- [rocket-telemetry-dashboard/README.md](rocket-telemetry-dashboard/README.md)
