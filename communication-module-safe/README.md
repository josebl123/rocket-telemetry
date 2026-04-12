# communication-module-safe

A safer replacement for the original communication backend.

What it does:
- reads raw telemetry from a serial/XBee link
- parses launch-control telemetry into structured JSON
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
- `GET /system_status` WebSocket stream
- `GET /events/system_status` SSE stream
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
- The parser keeps compatibility with the existing fixed-width protocol and also tolerates 2- or 3-digit wind-speed fields before the trailing `|`.
