# communication-module-safe

A safer replacement for the original communication backend.

What it does:
- reads raw telemetry from a USB serial link
- parses the fixed-width flight telemetry packet into structured JSON
- broadcasts live status updates over WebSocket and SSE
- accepts typed or raw commands over HTTP and writes them to the serial link
- exposes health and latest-status endpoints for dashboards and ops tooling

Why this version is safer:
- thread-safe subscriber hub
- strict JSON decoding with validation
- parse failures do not overwrite the last good status
- serial write failures are returned to the caller
- telemetry staleness is tracked explicitly
- raw logging is optional and never prevents startup
- graceful shutdown and clearer health reporting

Endpoints:
- `GET /healthz`
- `GET /status/latest`
- `GET /telemetry/latest`
- `GET /telemetry` WebSocket stream
- `GET /events/telemetry` SSE stream
- `GET /system_status` WebSocket stream alias
- `GET /events/system_status` SSE stream alias
- `POST /command`

Run:

```bash
go run ./cmd/communication-module-safe \
  -serial-port /dev/ttyUSB0 \
  -listen :8080
```

Useful flags:
- `-serial-port`: required serial device path
- `-serial-baud`: defaults to `115200`
- `-allowed-origins`: comma-separated CORS/WebSocket origins
- `-telemetry-stale-after`: defaults to `4s`
- `-serial-read-timeout`: defaults to `1s`
- `-raw-log-dir`: optional directory for raw RX/TX logs

Command payload examples:

```json
{
  "command_type": "RAW_COMMAND",
  "string_value": "SSSTBY|"
}
```

```json
{
  "command_type": "VALVE_COMMAND",
  "valve": "ENGINE_VALVE",
  "uint_value": 1
}
```

Notes:
- This module keeps the same core responsibilities as the old backend, but its implementation is intentionally stricter and more fault-tolerant.
- Telemetry RX expects one newline-terminated packet with 16 fixed-width integer fields, each 6 ASCII characters wide.
- The parsed packet length is 96 bytes after removing `\n`; on the wire it is 97 bytes including the newline.
- Field order is `mission_time_hmmss`, `packet_number`, `fsm_state`, `battery_percent`, `adxl_y`, `iim_y`, `roll_x10`, `pitch_x10`, `velocity_cm_s`, `baro_altitude_cm`, `gnss_lat_ddmmss`, `gnss_lon_ddmmss`, `gnss_altitude_m`, `satellites`, `pressure_hpa`, `temperature_celsius`.
- GNSS latitude is interpreted as north and longitude as west.
