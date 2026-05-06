package protocol

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestParseTelemetryFrame(t *testing.T) {
	receivedAt := time.Date(2026, 5, 5, 12, 0, 0, 0, time.UTC)
	frame := fixedFrame(
		12345,  // mission time HMMSS
		7,      // packet number
		3,      // FSM state
		88,     // battery percent
		-12,    // ADXL Y
		34,     // IIM Y
		-123,   // roll x10
		456,    // pitch x10
		1234,   // velocity cm/s
		98765,  // baro cm
		284522, // GNSS lat DDMMSS
		802345, // GNSS lon DDMMSS
		123,    // GNSS altitude m
		9,      // satellites
		1013,   // pressure hPa
		24,     // temperature
	)

	got, err := ParseTelemetryFrame(frame+"\n", receivedAt)
	if err != nil {
		t.Fatalf("ParseTelemetryFrame() returned error: %v", err)
	}

	if got.ReceivedAt != receivedAt {
		t.Fatalf("ReceivedAt = %v, want %v", got.ReceivedAt, receivedAt)
	}
	if got.MissionTimeSeconds != 5025 {
		t.Fatalf("MissionTimeSeconds = %d, want 5025", got.MissionTimeSeconds)
	}
	if got.PacketNumber != 7 {
		t.Fatalf("PacketNumber = %d, want 7", got.PacketNumber)
	}
	if got.FSMState != 3 {
		t.Fatalf("FSMState = %d, want 3", got.FSMState)
	}
	if got.BatteryPercent != 88 {
		t.Fatalf("BatteryPercent = %d, want 88", got.BatteryPercent)
	}
	if got.ADXLY != -12 {
		t.Fatalf("ADXLY = %d, want -12", got.ADXLY)
	}
	if got.IIMY != 34 {
		t.Fatalf("IIMY = %d, want 34", got.IIMY)
	}
	if !almostEqual(got.RollDegrees, -12.3) {
		t.Fatalf("RollDegrees = %v, want -12.3", got.RollDegrees)
	}
	if !almostEqual(got.PitchDegrees, 45.6) {
		t.Fatalf("PitchDegrees = %v, want 45.6", got.PitchDegrees)
	}
	if !almostEqual(got.VelocityMS, 12.34) {
		t.Fatalf("VelocityMS = %v, want 12.34", got.VelocityMS)
	}
	if !almostEqual(got.BaroAltitudeM, 987.65) {
		t.Fatalf("BaroAltitudeM = %v, want 987.65", got.BaroAltitudeM)
	}
	if !almostEqual(got.GNSSLatitude, 28.7561111111) {
		t.Fatalf("GNSSLatitude = %v, want 28.7561111111", got.GNSSLatitude)
	}
	if !almostEqual(got.GNSSLongitude, -80.3958333333) {
		t.Fatalf("GNSSLongitude = %v, want -80.3958333333", got.GNSSLongitude)
	}
	if !almostEqual(got.PressureKPA, 101.3) {
		t.Fatalf("PressureKPA = %v, want 101.3", got.PressureKPA)
	}
	if got.TemperatureCelsius != 24 {
		t.Fatalf("TemperatureCelsius = %d, want 24", got.TemperatureCelsius)
	}
}

func TestParseTelemetryFrameRejectsWrongLength(t *testing.T) {
	frame := fixedFrame(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10000, 10000, 10, 11, 12, 13)

	if _, err := ParseTelemetryFrame(frame[:len(frame)-1], time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for short frame")
	}
}

func TestParseTelemetryFrameRejectsInvalidGNSS(t *testing.T) {
	frame := fixedFrame(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 286099, 10000, 10, 11, 12, 13)

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid GNSS seconds")
	}
}

func fixedFrame(values ...int) string {
	var builder strings.Builder
	for _, value := range values {
		builder.WriteString(fmt.Sprintf("%6d", value))
	}
	return builder.String()
}

func almostEqual(a, b float64) bool {
	const tolerance = 0.000001
	return a > b-tolerance && a < b+tolerance
}
