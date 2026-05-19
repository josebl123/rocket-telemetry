# communication-module-safe

`communication-module-safe` is the Go backend for the Rocket Telemetry stack. It reads telemetry from a USB serial device, parses the current fixed-width flight packet, stores the latest valid telemetry frame, streams updates to clients, and can write commands back to the serial link when explicitly enabled.

## Responsibilities

- Open and read a configured serial device.
- Split telemetry by newline.
- Parse 16 fixed-width ASCII integer fields.
- Reject malformed packets without overwriting the last good telemetry.
- Optionally forward rocket GPS position to another USB serial tracker port.
- Broadcast live telemetry over WebSocket and SSE.
- Expose health/latest endpoints for dashboards and operations tools.
- Accept typed or raw command requests and write them to serial only when command TX is enabled.
- Track telemetry freshness and transport/parser errors.
- Optionally log raw RX/TX serial traffic.

## Run

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Run with command TX enabled:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -commands-enabled \
  -listen :8080
```

## Ports By Operating System

The `-serial-port` flag is the USB serial device path. The `-listen` flag is the backend HTTP port, which defaults to `:8080`.

### macOS

Find the serial device:

```bash
ls /dev/cu.usb*
ls /dev/cu.usbmodem*
ls /dev/tty.usb*
ls /dev/tty.usbmodem*
```

For apps that initiate a serial connection, macOS commonly works best with `/dev/cu.*`. The matching `/dev/tty.*` device may also exist, but `/dev/cu.*` is usually the first one to try.

Run:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/cu.usbserial-0001 \
  -listen :8080
```

If no USB serial device is connected, `zsh` may print `no matches found` for those patterns. That is expected.

If opening the port fails, make sure no serial monitor, Arduino IDE, VS Code serial extension, or previous backend process has the device open.

### Linux

Find the serial device:

```bash
ls /dev/ttyUSB*
ls /dev/ttyACM*
```

Run:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Run with tracker forwarding:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -tracker-serial-port /dev/ttyUSB1 \
  -tracker-antenna-x -34.603722 \
  -tracker-antenna-y -58.381592 \
  -tracker-antenna-z 25 \
  -listen :8080
```

If opening the port fails with permission denied, add your user to the serial group and log out/in:

```bash
sudo usermod -aG dialout "$USER"
```

Some distributions use `uucp` or `lock` instead of `dialout`.

### Windows

Find the COM port in Device Manager under **Ports (COM & LPT)**. Common values are `COM3`, `COM4`, etc.

PowerShell:

```powershell
go run ./cmd/communication-module-safe -serial-port COM3 -listen :8080
```

For ports above `COM9`, use the extended device path:

```powershell
go run ./cmd/communication-module-safe -serial-port "\\.\COM10" -listen :8080
```

Close any other serial monitor before starting the backend.

### HTTP/Firewall

- Local dashboard and backend: no firewall changes are normally needed for `localhost:8080`.
- Remote dashboard: allow inbound TCP `8080` on the backend machine.
- Remote browser opening the frontend dev server: allow inbound TCP `3000` on the frontend machine.
- For remote dashboard origins, pass `-allowed-origins http://<dashboard-ip>:3000`.

## Configuration

Flags and environment variables are equivalent.

| Flag | Env var | Default | Description |
|---|---|---|---|
| `-listen` | `KMC_LISTEN_ADDR` | `:8080` | HTTP listen address |
| `-serial-port` | `KMC_SERIAL_PORT` | required | USB serial device path |
| `-serial-baud` | `KMC_SERIAL_BAUD` | `115200` | serial baud rate |
| `-commands-enabled` | `KMC_COMMANDS_ENABLED` | `false` | enable `POST /command` writes to the serial device |
| `-tracker-serial-port` | `KMC_TRACKER_SERIAL_PORT` | empty | optional tracker USB serial device path |
| `-tracker-serial-baud` | `KMC_TRACKER_SERIAL_BAUD` | `115200` | tracker serial baud rate |
| `-tracker-antenna-x` | `KMC_TRACKER_ANTENNA_X` | `0` | antenna/computer X value sent as `xa` |
| `-tracker-antenna-y` | `KMC_TRACKER_ANTENNA_Y` | `0` | antenna/computer Y value sent as `ya` |
| `-tracker-antenna-z` | `KMC_TRACKER_ANTENNA_Z` | `0` | antenna/computer Z value sent as `za` |
| `-allowed-origins` | `KMC_ALLOWED_ORIGINS` | `http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173,http://127.0.0.1:5173` | allowed CORS/WebSocket origins |
| `-telemetry-stale-after` | `KMC_TELEMETRY_STALE_AFTER` | `4s` | age after which telemetry is marked stale |
| `-serial-read-timeout` | `KMC_SERIAL_READ_TIMEOUT` | `1s` | serial read timeout |
| `-max-frame-bytes` | `KMC_MAX_FRAME_BYTES` | `256` | oversized-frame drop threshold |
| `-raw-log-dir` | `KMC_RAW_LOG_DIR` | empty | optional raw RX/TX log directory |
| `-write-timeout` | `KMC_WRITE_TIMEOUT` | `5s` | HTTP/WebSocket write timeout |

## Telemetry Protocol

The RX packet is a newline-terminated fixed-width ASCII frame:

- 16 integer fields
- 6 characters per field
- 96 bytes after trimming `\r\n`
- 97 bytes on the wire when terminated with `\n`
- fields are space-padded, right-justified integers, matching `snprintf("%6d", value)`

Field order and parsed JSON:

| # | Raw field | JSON output | Conversion |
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
| 11 | GNSS latitude `DDMMSS` | `gnss_latitude` | north, decimal degrees |
| 12 | GNSS longitude `DDMMSS` | `gnss_longitude` | west, negative decimal degrees |
| 13 | GNSS altitude m | `gnss_altitude_m` | raw integer |
| 14 | satellites | `satellites` | raw integer |
| 15 | pressure hPa | `pressure_hpa`, `pressure_kpa` | divided by 10 for kPa |
| 16 | temperature | `temperature_celsius` | interpreted as Celsius |

Example parsed response shape:

```json
{
  "received_at": "2026-05-06T12:00:00Z",
  "connection_status": "OK",
  "mission_time_hmmss": 12345,
  "mission_time_seconds": 5025,
  "packet_number": 7,
  "fsm_state": 3,
  "battery_percent": 88,
  "adxl_y": -12,
  "iim_y": 34,
  "roll_degrees": -12.3,
  "pitch_degrees": 45.6,
  "velocity_cm_s": 1234,
  "velocity_m_s": 12.34,
  "baro_altitude_cm": 98765,
  "baro_altitude_m": 987.65,
  "gnss_latitude": 28.7561111111,
  "gnss_longitude": -80.3958333333,
  "gnss_altitude_m": 123,
  "satellites": 9,
  "pressure_hpa": 1013,
  "pressure_kpa": 101.3,
  "temperature_celsius": 24,
  "raw_roll_tenths": -123,
  "raw_pitch_tenths": 456
}
```

## Tracker Forwarding

When `-tracker-serial-port` is set, every valid telemetry frame is forwarded to the tracker serial port as:

```text
P,xa,ya,za,xr,yr,zr,;\n
```

The backend currently sends the packet without spaces:

```text
P,-34.6037220,-58.3815920,25.00,28.7561111,-80.3958333,123.00,;
```

Current mapping:

- `xa,ya,za`: configured antenna/computer position from `-tracker-antenna-x`, `-tracker-antenna-y`, `-tracker-antenna-z`.
- `xr,yr,zr`: rocket GNSS position from telemetry: `gnss_latitude`, `gnss_longitude`, `gnss_altitude_m`.
- `;`: explicit end-of-payload marker before the newline.

This means `x=latitude`, `y=longitude`, and `z=altitude_m` for now. If the tracker later expects local Cartesian meters or ECEF coordinates, add that conversion before formatting the tracker packet.

## HTTP API

| Method | Path | Description |
|---|---|---|
| `GET` | `/healthz` | health, command capability, freshness, last frame/error, subscriber count |
| `GET` | `/telemetry/latest` | latest valid telemetry snapshot |
| `GET` | `/status/latest` | compatibility alias for latest telemetry |
| `GET` | `/telemetry` | WebSocket telemetry stream |
| `GET` | `/system_status` | compatibility WebSocket alias |
| `GET` | `/events/telemetry` | SSE telemetry stream |
| `GET` | `/events/system_status` | compatibility SSE alias |
| `POST` | `/command` | write a command payload to serial when `-commands-enabled` is set |

## Commands

Command TX is disabled by default. Start the backend with `-commands-enabled` or set `KMC_COMMANDS_ENABLED=true` before using `POST /command`; otherwise the endpoint returns `403` and does not write to serial.

Raw command:

```json
{
  "command_type": "RAW_COMMAND",
  "string_value": "SSSTBY|"
}
```

Valve command:

```json
{
  "command_type": "VALVE_COMMAND",
  "valve": "ENGINE_VALVE",
  "uint_value": 1
}
```

Supported command types are defined in `internal/model/model.go`.

## Health And Staleness

- Health output includes `commands_enabled`, which the dashboard uses to decide whether to show the command console.
- Parser errors are recorded in health output and do not replace the latest good telemetry.
- If no valid telemetry arrives within `-telemetry-stale-after`, the latest published telemetry is marked with a `connection_status` like `STALE: last telemetry 4.0s ago`.
- Transport errors are also recorded in health output.

## Raw Logs

Pass `-raw-log-dir ./serial-logs` to write raw RX/TX lines to timestamped log files. Logging failures do not prevent startup.

## Verification

```bash
go test ./...
```

If your Go cache is outside the writable workspace in a sandboxed environment, use:

```bash
GOCACHE=/private/tmp/go-build-cache go test ./...
```
