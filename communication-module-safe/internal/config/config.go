package config

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type TelemetrySource string

const (
	TelemetrySourceSerial TelemetrySource = "serial"
	TelemetrySourceCSV    TelemetrySource = "csv"
)

type Config struct {
	ListenAddr          string
	TelemetrySource     TelemetrySource
	TelemetryCSVPath    string
	TelemetryCSVRateHz  float64
	SerialPort          string
	SerialBaud          int
	CommandsEnabled     bool
	TrackerSerialPort   string
	TrackerSerialBaud   int
	TrackerAntennaX     float64
	TrackerAntennaY     float64
	TrackerAntennaZ     float64
	AllowedOrigins      []string
	TelemetryStaleAfter time.Duration
	SerialReadTimeout   time.Duration
	RawLogDir           string
	WriteTimeout        time.Duration
}

func Parse() (Config, error) {
	return ParseArgs(os.Args[1:], os.Getenv)
}

func ParseArgs(args []string, getenv func(string) string) (Config, error) {
	cfg := Config{}

	flags := flag.NewFlagSet("communication-module-safe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	source := flags.String("telemetry-source", envString(getenv, "KMC_TELEMETRY_SOURCE", string(TelemetrySourceSerial)), "Telemetry source: serial or csv")
	flags.StringVar(&cfg.TelemetryCSVPath, "telemetry-csv-path", envString(getenv, "KMC_TELEMETRY_CSV_PATH", ""), "Decoded CSV telemetry replay file path")
	flags.Float64Var(&cfg.TelemetryCSVRateHz, "telemetry-csv-rate-hz", envFloat(getenv, "KMC_TELEMETRY_CSV_RATE_HZ", 100), "Decoded CSV replay frequency in Hz")
	flags.StringVar(&cfg.ListenAddr, "listen", envString(getenv, "KMC_LISTEN_ADDR", ":8080"), "HTTP listen address")
	flags.StringVar(&cfg.SerialPort, "serial-port", envString(getenv, "KMC_SERIAL_PORT", ""), "Serial device path")
	flags.IntVar(&cfg.SerialBaud, "serial-baud", envInt(getenv, "KMC_SERIAL_BAUD", 115200), "Serial baud rate")
	flags.BoolVar(&cfg.CommandsEnabled, "commands-enabled", envBool(getenv, "KMC_COMMANDS_ENABLED", false), "Enable command writes to the serial device")
	flags.StringVar(&cfg.TrackerSerialPort, "tracker-serial-port", envString(getenv, "KMC_TRACKER_SERIAL_PORT", ""), "Optional tracker serial device path for forwarded GPS packets")
	flags.IntVar(&cfg.TrackerSerialBaud, "tracker-serial-baud", envInt(getenv, "KMC_TRACKER_SERIAL_BAUD", 115200), "Tracker serial baud rate")
	flags.Float64Var(&cfg.TrackerAntennaX, "tracker-antenna-x", envFloat(getenv, "KMC_TRACKER_ANTENNA_X", 0), "Tracker antenna/computer X position")
	flags.Float64Var(&cfg.TrackerAntennaY, "tracker-antenna-y", envFloat(getenv, "KMC_TRACKER_ANTENNA_Y", 0), "Tracker antenna/computer Y position")
	flags.Float64Var(&cfg.TrackerAntennaZ, "tracker-antenna-z", envFloat(getenv, "KMC_TRACKER_ANTENNA_Z", 0), "Tracker antenna/computer Z position")

	allowedOrigins := flags.String(
		"allowed-origins",
		envString(getenv, "KMC_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173,http://127.0.0.1:5173"),
		"Comma-separated list of allowed CORS/WebSocket origins",
	)
	flags.DurationVar(
		&cfg.TelemetryStaleAfter,
		"telemetry-stale-after",
		envDuration(getenv, "KMC_TELEMETRY_STALE_AFTER", 4*time.Second),
		"Duration after which telemetry is considered stale",
	)
	flags.DurationVar(
		&cfg.SerialReadTimeout,
		"serial-read-timeout",
		envDuration(getenv, "KMC_SERIAL_READ_TIMEOUT", 1*time.Second),
		"Serial read timeout",
	)
	flags.StringVar(&cfg.RawLogDir, "raw-log-dir", envString(getenv, "KMC_RAW_LOG_DIR", ""), "Optional directory for raw serial logs")
	flags.DurationVar(&cfg.WriteTimeout, "write-timeout", envDuration(getenv, "KMC_WRITE_TIMEOUT", 5*time.Second), "HTTP/WebSocket write timeout")

	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}

	cfg.TelemetrySource = TelemetrySource(strings.ToLower(strings.TrimSpace(*source)))
	cfg.TelemetryCSVPath = strings.TrimSpace(cfg.TelemetryCSVPath)
	cfg.SerialPort = strings.TrimSpace(cfg.SerialPort)
	cfg.TrackerSerialPort = strings.TrimSpace(cfg.TrackerSerialPort)

	switch cfg.TelemetrySource {
	case TelemetrySourceSerial:
		if cfg.SerialPort == "" {
			return Config{}, fmt.Errorf("-serial-port is required when -telemetry-source=serial")
		}
	case TelemetrySourceCSV:
		if cfg.TelemetryCSVPath == "" {
			return Config{}, fmt.Errorf("-telemetry-csv-path is required when -telemetry-source=csv")
		}
		if cfg.TelemetryCSVRateHz <= 0 {
			return Config{}, fmt.Errorf("-telemetry-csv-rate-hz must be positive")
		}
		if cfg.CommandsEnabled {
			return Config{}, fmt.Errorf("-commands-enabled cannot be used when -telemetry-source=csv")
		}
	default:
		return Config{}, fmt.Errorf("-telemetry-source must be %q or %q", TelemetrySourceSerial, TelemetrySourceCSV)
	}

	if cfg.SerialBaud <= 0 {
		return Config{}, fmt.Errorf("-serial-baud must be positive")
	}
	if cfg.TrackerSerialPort != "" && cfg.TrackerSerialBaud <= 0 {
		return Config{}, fmt.Errorf("-tracker-serial-baud must be positive")
	}
	if cfg.TrackerSerialPort != "" && cfg.TrackerSerialPort == cfg.SerialPort {
		return Config{}, fmt.Errorf("-tracker-serial-port must be different from -serial-port")
	}
	cfg.AllowedOrigins = splitCommaSeparated(*allowedOrigins)
	return cfg, nil
}

func envString(getenv func(string) string, key, fallback string) string {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(getenv func(string) string, key string, fallback int) int {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envFloat(getenv func(string) string, key string, fallback float64) float64 {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(getenv func(string) string, key string, fallback bool) bool {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(getenv func(string) string, key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCommaSeparated(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
