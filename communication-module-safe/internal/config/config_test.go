package config

import (
	"strings"
	"testing"
)

func TestParseArgsSerialRequiresSerialPort(t *testing.T) {
	_, err := ParseArgs([]string{"-telemetry-source", "serial"}, emptyEnv)
	if err == nil || !strings.Contains(err.Error(), "-serial-port is required") {
		t.Fatalf("ParseArgs() error = %v, want serial port required", err)
	}
}

func TestParseArgsCSVRequiresPath(t *testing.T) {
	_, err := ParseArgs([]string{"-telemetry-source", "csv"}, emptyEnv)
	if err == nil || !strings.Contains(err.Error(), "-telemetry-csv-path is required") {
		t.Fatalf("ParseArgs() error = %v, want CSV path required", err)
	}
}

func TestParseArgsCSVDefaultsRateHz(t *testing.T) {
	cfg, err := ParseArgs([]string{"-telemetry-source", "csv", "-telemetry-csv-path", "log.csv"}, emptyEnv)
	if err != nil {
		t.Fatalf("ParseArgs() returned error: %v", err)
	}
	if cfg.TelemetrySource != TelemetrySourceCSV {
		t.Fatalf("TelemetrySource = %q, want %q", cfg.TelemetrySource, TelemetrySourceCSV)
	}
	if cfg.TelemetryCSVRateHz != 100 {
		t.Fatalf("TelemetryCSVRateHz = %v, want 100", cfg.TelemetryCSVRateHz)
	}
}

func TestParseArgsCSVRejectsInvalidRateHz(t *testing.T) {
	_, err := ParseArgs([]string{"-telemetry-source", "csv", "-telemetry-csv-path", "log.csv", "-telemetry-csv-rate-hz", "0"}, emptyEnv)
	if err == nil || !strings.Contains(err.Error(), "-telemetry-csv-rate-hz must be positive") {
		t.Fatalf("ParseArgs() error = %v, want CSV rate error", err)
	}
}

func TestParseArgsCSVRejectsCommandsEnabled(t *testing.T) {
	_, err := ParseArgs([]string{"-telemetry-source", "csv", "-telemetry-csv-path", "log.csv", "-commands-enabled"}, emptyEnv)
	if err == nil || !strings.Contains(err.Error(), "-commands-enabled cannot be used") {
		t.Fatalf("ParseArgs() error = %v, want commands disabled for CSV", err)
	}
}

func emptyEnv(string) string {
	return ""
}
