# Rocket Telemetry

Rocket Telemetry is a two-part stack for receiving rocket telemetry over USB serial, replaying decoded CSV telemetry, and visualizing both in a live operations dashboard.

- `communication-module-safe`: Go backend that reads the USB serial stream or a decoded CSV replay file, stores the latest valid frame, exposes health/API endpoints, and broadcasts live updates.
- `rocket-telemetry-dashboard`: Next.js frontend that consumes the backend stream or generates simulated telemetry for UI visualization without hardware.

## Repository Layout

```text
.
├── communication-module-safe/   Go telemetry and command service
└── rocket-telemetry-dashboard/  Next.js operations dashboard
```

## Prerequisites

- Go 1.21.1 or newer for the backend.
- Node.js 20 or newer and npm for the frontend.
- A USB serial telemetry source for live USB mode. No hardware is needed for CSV replay or simulated dashboard mode.
- Optional: a second USB serial device for tracker forwarding.

## Data Flow

```text
USB serial telemetry source or decoded CSV replay file
        |
        v
communication-module-safe
  - reads binary frames with `5A A5` header
  - or replays decoded CSV rows at a configured rate
  - parses 136-byte little-endian telemetry payloads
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

Use this when you want to inspect the UI without USB hardware or the backend. This is the fastest way to check layout, charts, map, 3D model, pause/reset controls, and command UI behavior in simulated mode.

```bash
cd rocket-telemetry-dashboard
npm install
npm run dev:simulated
```

Open `http://localhost:3000`.

On Windows PowerShell, use the explicit environment-variable form instead of `npm run dev:simulated`:

```powershell
cd rocket-telemetry-dashboard
npm install
$env:NEXT_PUBLIC_TELEMETRY_MODE="simulated"; npm run dev
```

### Live Stack

Run this when telemetry bytes are arriving from the flight hardware over USB.

1. Find the telemetry serial port for your OS in [Ports By Operating System](#ports-by-operating-system).
2. Start the backend in one terminal.
3. Start the frontend in another terminal.
4. Open the dashboard in the browser.

Terminal 1, backend:

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Check that the backend is alive:

```bash
curl http://localhost:8080/healthz
```

Enable command TX only when you intentionally want the dashboard/backend to write commands back to the flight serial device:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -commands-enabled \
  -listen :8080
```

With optional tracker forwarding:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -tracker-serial-port /dev/ttyUSB1 \
  -tracker-antenna-x -34.603722 \
  -tracker-antenna-y -58.381592 \
  -tracker-antenna-z 25 \
  -listen :8080
```

Terminal 2, frontend:

```bash
cd rocket-telemetry-dashboard
npm install
npm run dev
```

Open `http://localhost:3000`.

If the frontend and backend are on different machines, start the frontend with:

```bash
NEXT_PUBLIC_TELEMETRY_API_URL=http://<backend-ip>:8080 npm run dev
```

### CSV Replay Stack

Use this when telemetry was already captured in a decoded CSV file like `log.csv`. The backend publishes replayed rows through the same API/WebSocket endpoints as live USB telemetry, so the frontend still runs in live mode.

Terminal 1, backend:

```bash
cd communication-module-safe
go run ./cmd/communication-module-safe \
  -telemetry-source csv \
  -telemetry-csv-path /path/to/log.csv \
  -telemetry-csv-rate-hz 100 \
  -listen :8080
```

Terminal 2, frontend:

```bash
cd rocket-telemetry-dashboard
npm run dev
```

Open `http://localhost:3000`. When the file ends, the dashboard keeps the last sample visible and shows replay completion. Restart the backend to replay the file from the beginning.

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
  -telemetry-source serial \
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
  -telemetry-source serial \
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
go run ./cmd/communication-module-safe -telemetry-source serial -serial-port COM3 -listen :8080
```

For ports above `COM9`, use the extended Windows device path:

```powershell
go run ./cmd/communication-module-safe -telemetry-source serial -serial-port "\\.\COM10" -listen :8080
```

Close any other serial monitor before starting the backend.

### HTTP/Firewall Notes

- If the dashboard runs on the same machine as the backend, `localhost:8080` and `localhost:3000` are enough.
- If another computer needs to open the dashboard, allow inbound TCP traffic to port `3000`.
- If the dashboard runs on another computer and must reach the backend, allow inbound TCP traffic to port `8080` on the backend machine and set `NEXT_PUBLIC_TELEMETRY_API_URL` accordingly.
- The backend default CORS/WebSocket origins allow local Next.js and Vite dev URLs. For remote dashboards, pass `-allowed-origins http://<dashboard-ip>:3000`.

## Telemetry Packet

In serial mode, the backend expects a binary packet:

- `2` byte header on the wire: `5A A5`.
- `136` byte payload after the header.
- `138` total bytes per frame on the wire.
- Payload fields are little-endian.
- `float32` values are IEEE-754.
- CRC16 is validated as CRC-16/CCITT-FALSE over the payload bytes before `crc16`, then exposed as `crc16`.

Payload layout:

| Offset | Size | Type | Backend JSON | Conversion |
|---|---:|---|---|---|
| 0 | 8 | `uint64` | `timestamp_us`, `mission_time_seconds` | seconds = `/ 1e6` |
| 8 | 4 | `uint32` | `frame_number`, `packet_number` | raw |
| 12 | 8 | `uint64` | `imu_timestamp_us` | raw |
| 20 | 4 | `float32` | `imu_accel_x_g` | raw g |
| 24 | 4 | `float32` | `imu_accel_y_g` | raw g |
| 28 | 4 | `float32` | `imu_accel_z_g` | raw g |
| 32 | 4 | `float32` | `imu_gyro_x_dps` | deg/s |
| 36 | 4 | `float32` | `imu_gyro_y_dps` | deg/s |
| 40 | 4 | `float32` | `imu_gyro_z_dps` | deg/s |
| 44 | 4 | `float32` | `imu_temp1_c` | diagnostic |
| 48 | 4 | `float32` | `imu_temp2_c` | diagnostic |
| 52 | 4 | `uint32` | `imu_error_count` | raw |
| 56 | 4 | `float32` | `adxl_x_g` | raw g |
| 60 | 4 | `float32` | `adxl_y_g` | raw g |
| 64 | 4 | `float32` | `adxl_z_g` | raw g |
| 68 | 4 | `float32` | `baro_pressure_mbar`, `pressure_hpa`, `pressure_kpa` | kPa = `/ 10` |
| 72 | 4 | `float32` | `baro_temperature_c`, `temperature_celsius` | primary temperature |
| 76 | 4 | `float32` | `baro_altitude_m` | shown as Baro Altitude |
| 80 | 2 | `uint16` | `battery_mv`, `battery_v` | volts = `/ 1000` |
| 82 | 4 | `uint32` | `gnss_itow_ms` | raw |
| 86 | 4 | `int32` | `gnss_longitude` | deg = `/ 1e7` |
| 90 | 4 | `int32` | `gnss_latitude` | deg = `/ 1e7` |
| 94 | 4 | `int32` | `gnss_height_m` | meters = `/ 1000` |
| 98 | 4 | `int32` | `gnss_hmsl_m`, `gnss_altitude_m` | meters = `/ 1000` |
| 102 | 4 | `int32` | `gnss_vel_n_m_s` | m/s = `/ 1000` |
| 106 | 4 | `int32` | `gnss_vel_e_m_s` | m/s = `/ 1000` |
| 110 | 4 | `int32` | `gnss_vel_d_m_s` | m/s = `/ 1000` |
| 114 | 4 | `int32` | `gnss_ground_speed_m_s`, `velocity_m_s` | m/s = `/ 1000` |
| 118 | 4 | `uint32` | `gnss_h_acc_m` | meters = `/ 1000` |
| 122 | 4 | `uint32` | `gnss_v_acc_m` | meters = `/ 1000` |
| 126 | 4 | `uint32` | `gnss_s_acc_m_s` | m/s = `/ 1000` |
| 130 | 1 | `uint8` | `gnss_fix_type` | raw |
| 131 | 1 | `uint8` | `satellites` | raw |
| 132 | 1 | `uint8` | `gnss_flags` | exposed, ignored by UI |
| 133 | 1 | `uint8` | `freshness` | exposed, ignored by UI |
| 134 | 2 | `uint16` | `crc16` | CRC-16/CCITT-FALSE |

The dashboard estimates full-range visual attitude for the 3D model with a frontend-only gyro + accelerometer filter. Gyro X/Y/Z drive short-term motion, the accelerometer initializes/corrects pitch and roll when its magnitude is close to 1g, and yaw remains relative because the payload has no absolute yaw reference. The model animation is smoothed in the frontend, but the attitude is not clamped near vertical. This estimate is visual only and is not flight-critical attitude.

## Tracker Forwarding

If `-tracker-serial-port` is configured, the backend writes one tracker packet for every valid telemetry frame:

```text
P,xa,ya,za,xr,yr,zr,;\n
```

Current mapping:

- `xa,ya,za`: configured antenna/computer position from `-tracker-antenna-x`, `-tracker-antenna-y`, `-tracker-antenna-z`.
- `xr,yr,zr`: rocket GNSS position from telemetry: latitude, longitude, GNSS height over mean sea level meters.
- `;`: explicit end-of-payload marker before the newline.

That means `x=latitude`, `y=longitude`, and `z=gnss_hmsl_m` until a different tracker coordinate convention is defined.

## CSV Replay Format

CSV replay expects a decoded CSV like `log.csv`, not raw bytes. Required columns use the readable names from that file, such as `timestamp_us`, `frame_number`, `imu_ax_g`, `imu_gx_dps`, `pressure_mbar`, `battery_mv`, `gnss_lat_deg_e7`, `gnss_lon_deg_e7`, `gnss_fixtype`, and `freshness`. Extra columns like `sync_word`, `gnss_reserved`, and `crc16` are accepted and ignored. If `imu_timestamp_us` is missing, the backend uses `timestamp_us`.

## Backend API

- `GET /healthz`: health, telemetry source, CSV replay status, command capability, telemetry freshness, last raw frame, last parser/transport errors, subscriber count.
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
| `-telemetry-source` | `KMC_TELEMETRY_SOURCE` | `serial` |
| `-telemetry-csv-path` | `KMC_TELEMETRY_CSV_PATH` | required when source is `csv` |
| `-telemetry-csv-rate-hz` | `KMC_TELEMETRY_CSV_RATE_HZ` | `100` |
| `-serial-port` | `KMC_SERIAL_PORT` | required when source is `serial` |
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

The command console is disabled by default. In live USB mode the dashboard reads `GET /healthz` and only shows the `Commands` button when the backend reports `commands_enabled: true`. CSV replay mode rejects command TX because no flight serial port is open.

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

If your Go cache is outside the writable workspace in a sandboxed environment, use:

```bash
cd communication-module-safe
GOCACHE=/private/tmp/go-build-cache go test ./...
```

Decoded CSV fixtures can be replayed through the backend parser with:

```bash
cd communication-module-safe
TELEMETRY_LOG_CSV=/path/to/log.csv go test ./internal/protocol -run TestParseTelemetryFrameWithCSVFixture -count=1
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

## Troubleshooting

- `-serial-port is required`: live backend mode always needs a USB serial device. Use the simulated dashboard when no hardware is connected.
- `-telemetry-csv-path is required`: CSV replay mode needs the decoded CSV file path.
- `-commands-enabled cannot be used when -telemetry-source=csv`: CSV replay has no flight serial TX path.
- `no matches found: /dev/tty.usb*` on macOS: no matching device is connected, or the device uses a `/dev/cu.*` name instead.
- Permission denied on Linux serial ports: add your user to `dialout`, `uucp`, or the distro-specific serial group, then log out/in.
- Dashboard shows no live data: confirm `curl http://localhost:8080/healthz`, check that the backend serial port is correct, and make sure `NEXT_PUBLIC_TELEMETRY_API_URL` points to the backend.
- Commands button is hidden: this is expected unless the backend is started with `-commands-enabled`, or simulated mode is started with `NEXT_PUBLIC_COMMANDS_ENABLED=true`.

## Module Docs

- [communication-module-safe/README.md](communication-module-safe/README.md)
- [rocket-telemetry-dashboard/README.md](rocket-telemetry-dashboard/README.md)
