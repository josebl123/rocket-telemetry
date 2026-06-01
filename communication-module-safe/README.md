# communication-module-safe

`communication-module-safe` is the Go backend for the Rocket Telemetry stack. It reads telemetry from a USB serial device or a decoded CSV replay file, stores the latest valid telemetry frame, streams updates to clients, and can write commands back to the serial link when explicitly enabled.

## Responsibilities

- Open and read a configured serial device.
- Replay decoded CSV telemetry at a configured frequency.
- Synchronize on the binary telemetry header `5A A5`.
- Parse 136-byte little-endian telemetry payloads.
- Reject malformed packets without overwriting the last good telemetry.
- Optionally forward rocket GPS position to another USB serial tracker port.
- Broadcast live telemetry over WebSocket and SSE.
- Expose health/latest endpoints for dashboards and operations tools.
- Accept typed or raw command requests and write them to serial only when command TX is enabled.
- Track telemetry freshness and transport/parser errors.
- Optionally log raw RX/TX serial traffic.

## Prerequisites

- Go 1.21.1 or newer.
- A USB serial telemetry source connected to the computer for live USB mode, or a decoded CSV file for replay mode.
- Optional: a second USB serial device if tracker forwarding is enabled.

## Run

From this directory, live USB mode:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Then check health from another terminal:

```bash
curl http://localhost:8080/healthz
```

Run with command TX enabled:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
  -commands-enabled \
  -listen :8080
```

Run CSV replay mode:

```bash
go run ./cmd/communication-module-safe \
  -telemetry-source csv \
  -telemetry-csv-path /path/to/log.csv \
  -telemetry-csv-rate-hz 100 \
  -listen :8080
```

CSV replay uses the same `/telemetry/latest`, `/telemetry`, and SSE endpoints as live USB mode. When the file ends, the latest sample remains available with `connection_status` set to `CSV_REPLAY_COMPLETE`; restart the backend to replay from the beginning.

Run with tracker forwarding enabled:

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

Command TX is disabled by default and cannot be enabled in CSV replay mode. Tracker forwarding is disabled unless `-tracker-serial-port` is set.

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
  -telemetry-source serial \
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
  -telemetry-source serial \
  -serial-port /dev/ttyUSB0 \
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
go run ./cmd/communication-module-safe -telemetry-source serial -serial-port COM3 -listen :8080
```

For ports above `COM9`, use the extended device path:

```powershell
go run ./cmd/communication-module-safe -telemetry-source serial -serial-port "\\.\COM10" -listen :8080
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
| `-telemetry-source` | `KMC_TELEMETRY_SOURCE` | `serial` | telemetry source: `serial` or `csv` |
| `-telemetry-csv-path` | `KMC_TELEMETRY_CSV_PATH` | required when source is `csv` | decoded CSV replay file path |
| `-telemetry-csv-rate-hz` | `KMC_TELEMETRY_CSV_RATE_HZ` | `100` | CSV replay frequency in Hz |
| `-serial-port` | `KMC_SERIAL_PORT` | required when source is `serial` | USB serial device path |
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
| `-raw-log-dir` | `KMC_RAW_LOG_DIR` | empty | optional raw RX/TX log directory |
| `-write-timeout` | `KMC_WRITE_TIMEOUT` | `5s` | HTTP/WebSocket write timeout |

## Telemetry Protocol

In serial mode, the RX packet is a binary frame:

- Header on the wire: `5A A5`.
- Payload after the header: `136` bytes.
- Total wire frame: `138` bytes.
- Multi-byte values are little-endian.
- Float values are IEEE-754 `float32`.
- Structs are packed, no padding.
- CRC16 is validated as CRC-16/CCITT-FALSE over the payload bytes before `crc16`, then exposed.

Payload layout and parsed JSON:

| Offset | Size | Type | JSON output | Conversion |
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

Example parsed response shape:

```json
{
  "received_at": "2026-05-06T12:00:00Z",
  "connection_status": "OK",
  "timestamp_us": 12345678,
  "mission_time_seconds": 12.345678,
  "frame_number": 42,
  "packet_number": 42,
  "imu_accel_x_g": 0.1,
  "imu_gyro_x_dps": 1.5,
  "adxl_magnitude_g": 12.27,
  "baro_pressure_mbar": 1001.5,
  "baro_temperature_c": 23.75,
  "baro_altitude_m": 148.5,
  "battery_mv": 7420,
  "battery_v": 7.42,
  "gnss_latitude": -34.603722,
  "gnss_longitude": -58.381592,
  "gnss_hmsl_m": 98.75,
  "gnss_ground_speed_m_s": 2.459,
  "gnss_fix_type": 3,
  "satellites": 12,
  "crc16": 48879
}
```

## CSV Replay

CSV replay expects a decoded CSV with the same column names as the provided `log.csv`. Required columns are:

```text
frame_number,timestamp_us,imu_ax_g,imu_ay_g,imu_az_g,imu_gx_dps,imu_gy_dps,imu_gz_dps,imu_temp1_c,imu_temp2_c,imu_error_count,adxl_ax_g,adxl_ay_g,adxl_az_g,pressure_mbar,temperature_c,altitude_m,battery_mv,gnss_itow_ms,gnss_lon_deg_e7,gnss_lat_deg_e7,gnss_height_mm,gnss_hmsl_mm,gnss_veln_mm_s,gnss_vele_mm_s,gnss_veld_mm_s,gnss_gspeed_mm_s,gnss_hacc_mm,gnss_vacc_mm,gnss_sacc_mm_s,gnss_fixtype,gnss_numsv,gnss_flags,freshness
```

Extra columns such as `sync_word`, `gnss_reserved`, and `crc16` are accepted and ignored. If `imu_timestamp_us` is present it is used; otherwise the backend uses `timestamp_us` as the IMU timestamp.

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
- `xr,yr,zr`: rocket GNSS position from telemetry: `gnss_latitude`, `gnss_longitude`, `gnss_hmsl_m`.
- `;`: explicit end-of-payload marker before the newline.

This means `x=latitude`, `y=longitude`, and `z=gnss_hmsl_m` for now. If the tracker later expects local Cartesian meters or ECEF coordinates, add that conversion before formatting the tracker packet.

## HTTP API

| Method | Path | Description |
|---|---|---|
| `GET` | `/healthz` | health, telemetry source, CSV replay status, command capability, freshness, last frame/error, subscriber count |
| `GET` | `/telemetry/latest` | latest valid telemetry snapshot |
| `GET` | `/status/latest` | compatibility alias for latest telemetry |
| `GET` | `/telemetry` | WebSocket telemetry stream |
| `GET` | `/system_status` | compatibility WebSocket alias |
| `GET` | `/events/telemetry` | SSE telemetry stream |
| `GET` | `/events/system_status` | compatibility SSE alias |
| `POST` | `/command` | write a command payload to serial when `-commands-enabled` is set |

## Commands

Command TX is disabled by default. Start the backend with `-commands-enabled` or set `KMC_COMMANDS_ENABLED=true` before using `POST /command`; otherwise the endpoint returns `403` and does not write to serial. Command TX is only available in `-telemetry-source serial` mode.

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

- Health output includes `telemetry_source`, `csv_replay_status`, `csv_replay_rate_hz`, and `commands_enabled`, which the dashboard uses to decide whether to show the command console.
- Parser errors are recorded in health output and do not replace the latest good telemetry.
- If no valid telemetry arrives within `-telemetry-stale-after`, the latest published telemetry is marked with a `connection_status` like `STALE: last telemetry 4.0s ago`.
- CSV replay does not use stale marking after completion; the final sample stays visible as `CSV_REPLAY_COMPLETE`.
- Transport errors are also recorded in health output.

Useful checks:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/telemetry/latest
```

## Raw Logs

Pass `-raw-log-dir ./serial-logs` to write raw RX/TX lines to timestamped log files. Binary frames are written as uppercase hex bytes. Logging failures do not prevent startup.

## Troubleshooting

- `-serial-port is required`: pass a live USB serial device path or set `KMC_SERIAL_PORT`.
- `-telemetry-csv-path is required`: CSV replay mode needs a decoded CSV file.
- `-commands-enabled cannot be used when -telemetry-source=csv`: replay mode has no flight serial TX path.
- `unexpected telemetry payload length`: the firmware and backend disagree on frame size. The backend currently expects `136` payload bytes after `5A A5`.
- `crc16 mismatch`: bytes arrived, but the CRC-16/CCITT-FALSE check failed. Check framing, baud rate, and firmware CRC settings.
- Permission denied on Linux: add your user to the serial group, commonly `dialout`, then log out/in.
- macOS `no matches found`: no matching USB serial device is connected, or it is exposed as a `/dev/cu.*` path.
- Commands return `403`: restart the backend with `-commands-enabled` only when serial TX is intentionally allowed.
- Tracker port fails to open: make sure `-tracker-serial-port` is different from `-serial-port` and no other app has it open.

## Verification

```bash
go test ./...
```

To replay a decoded CSV fixture through the binary parser, set `TELEMETRY_LOG_CSV`:

```bash
TELEMETRY_LOG_CSV=/path/to/log.csv go test ./internal/protocol -run TestParseTelemetryFrameWithCSVFixture -count=1
```

If your Go cache is outside the writable workspace in a sandboxed environment, use:

```bash
GOCACHE=/private/tmp/go-build-cache go test ./...
```
