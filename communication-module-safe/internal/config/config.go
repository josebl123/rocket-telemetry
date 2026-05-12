package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr          string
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
	MaxFrameBytes       int
	RawLogDir           string
	WriteTimeout        time.Duration
}

func Parse() (Config, error) {
	cfg := Config{}

	flag.StringVar(&cfg.ListenAddr, "listen", envString("KMC_LISTEN_ADDR", ":8080"), "HTTP listen address")
	flag.StringVar(&cfg.SerialPort, "serial-port", envString("KMC_SERIAL_PORT", ""), "Serial device path")
	flag.IntVar(&cfg.SerialBaud, "serial-baud", envInt("KMC_SERIAL_BAUD", 115200), "Serial baud rate")
	flag.BoolVar(&cfg.CommandsEnabled, "commands-enabled", envBool("KMC_COMMANDS_ENABLED", false), "Enable command writes to the serial device")
	flag.StringVar(&cfg.TrackerSerialPort, "tracker-serial-port", envString("KMC_TRACKER_SERIAL_PORT", ""), "Optional tracker serial device path for forwarded GPS packets")
	flag.IntVar(&cfg.TrackerSerialBaud, "tracker-serial-baud", envInt("KMC_TRACKER_SERIAL_BAUD", 115200), "Tracker serial baud rate")
	flag.Float64Var(&cfg.TrackerAntennaX, "tracker-antenna-x", envFloat("KMC_TRACKER_ANTENNA_X", 0), "Tracker antenna/computer X position")
	flag.Float64Var(&cfg.TrackerAntennaY, "tracker-antenna-y", envFloat("KMC_TRACKER_ANTENNA_Y", 0), "Tracker antenna/computer Y position")
	flag.Float64Var(&cfg.TrackerAntennaZ, "tracker-antenna-z", envFloat("KMC_TRACKER_ANTENNA_Z", 0), "Tracker antenna/computer Z position")

	allowedOrigins := flag.String(
		"allowed-origins",
		envString("KMC_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173,http://127.0.0.1:5173"),
		"Comma-separated list of allowed CORS/WebSocket origins",
	)
	flag.DurationVar(
		&cfg.TelemetryStaleAfter,
		"telemetry-stale-after",
		envDuration("KMC_TELEMETRY_STALE_AFTER", 4*time.Second),
		"Duration after which telemetry is considered stale",
	)
	flag.DurationVar(
		&cfg.SerialReadTimeout,
		"serial-read-timeout",
		envDuration("KMC_SERIAL_READ_TIMEOUT", 1*time.Second),
		"Serial read timeout",
	)
	flag.IntVar(&cfg.MaxFrameBytes, "max-frame-bytes", envInt("KMC_MAX_FRAME_BYTES", 256), "Maximum telemetry frame size before dropping it")
	flag.StringVar(&cfg.RawLogDir, "raw-log-dir", envString("KMC_RAW_LOG_DIR", ""), "Optional directory for raw serial logs")
	flag.DurationVar(&cfg.WriteTimeout, "write-timeout", envDuration("KMC_WRITE_TIMEOUT", 5*time.Second), "HTTP/WebSocket write timeout")

	flag.Parse()

	cfg.SerialPort = strings.TrimSpace(cfg.SerialPort)
	cfg.TrackerSerialPort = strings.TrimSpace(cfg.TrackerSerialPort)
	if cfg.SerialPort == "" {
		return Config{}, fmt.Errorf("-serial-port is required")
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
	if cfg.MaxFrameBytes < 64 {
		return Config{}, fmt.Errorf("-max-frame-bytes must be at least 64")
	}

	cfg.AllowedOrigins = splitCommaSeparated(*allowedOrigins)
	return cfg, nil
}

func envString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envFloat(key string, fallback float64) float64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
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
