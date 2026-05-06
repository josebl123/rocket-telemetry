package protocol

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"kranz/communication-module-safe/internal/model"
)

const (
	telemetryFieldCount = 16
	telemetryFieldWidth = 6
	telemetryFrameBytes = telemetryFieldCount * telemetryFieldWidth
)

func ParseTelemetryFrame(frame string, receivedAt time.Time) (model.Telemetry, error) {
	frame = strings.TrimRight(frame, "\r\n")

	if len(frame) != telemetryFrameBytes {
		return model.Telemetry{}, fmt.Errorf("unexpected telemetry frame length %d, want %d", len(frame), telemetryFrameBytes)
	}

	fields := make([]int, telemetryFieldCount)
	for i := 0; i < telemetryFieldCount; i++ {
		raw := frame[i*telemetryFieldWidth : (i+1)*telemetryFieldWidth]
		value, err := parseFixedWidthInt(raw, telemetryFieldNames[i])
		if err != nil {
			return model.Telemetry{}, err
		}
		fields[i] = value
	}

	missionTimeSeconds, err := parseMissionTimeHMMSS(fields[0])
	if err != nil {
		return model.Telemetry{}, err
	}
	latitude, err := parseDDMMSS(fields[10], "GNSS latitude", 90, 1)
	if err != nil {
		return model.Telemetry{}, err
	}
	longitude, err := parseDDMMSS(fields[11], "GNSS longitude", 180, -1)
	if err != nil {
		return model.Telemetry{}, err
	}

	return model.Telemetry{
		ReceivedAt:         receivedAt,
		ConnectionStatus:   "OK",
		MissionTimeHMMSS:   fields[0],
		MissionTimeSeconds: missionTimeSeconds,
		PacketNumber:       fields[1],
		FSMState:           fields[2],
		BatteryPercent:     fields[3],
		ADXLY:              fields[4],
		IIMY:               fields[5],
		RollDegrees:        float64(fields[6]) / 10,
		PitchDegrees:       float64(fields[7]) / 10,
		VelocityCMS:        fields[8],
		VelocityMS:         float64(fields[8]) / 100,
		BaroAltitudeCM:     fields[9],
		BaroAltitudeM:      float64(fields[9]) / 100,
		GNSSLatitude:       latitude,
		GNSSLongitude:      longitude,
		GNSSAltitudeM:      fields[12],
		Satellites:         fields[13],
		PressureHPA:        fields[14],
		PressureKPA:        float64(fields[14]) / 10,
		TemperatureCelsius: fields[15],
		RawRollTenths:      fields[6],
		RawPitchTenths:     fields[7],
	}, nil
}

var telemetryFieldNames = [...]string{
	"mission time HMMSS",
	"packet number",
	"FSM state",
	"battery percent",
	"ADXL Y",
	"IIM Y",
	"roll tenths",
	"pitch tenths",
	"velocity cm/s",
	"barometric altitude cm",
	"GNSS latitude DDMMSS",
	"GNSS longitude DDMMSS",
	"GNSS altitude m",
	"satellites",
	"pressure hPa",
	"temperature",
}

func parseFixedWidthInt(raw string, fieldName string) (int, error) {
	if len(raw) != telemetryFieldWidth {
		return 0, fmt.Errorf("%s field has width %d, want %d", fieldName, len(raw), telemetryFieldWidth)
	}

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, fmt.Errorf("%s field is empty", fieldName)
	}

	value, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s from %q: %w", fieldName, raw, err)
	}
	return value, nil
}

func parseMissionTimeHMMSS(value int) (int, error) {
	if value < 0 {
		return 0, fmt.Errorf("mission time HMMSS must be non-negative, got %d", value)
	}

	seconds := value % 100
	minutes := (value / 100) % 100
	hours := value / 10000

	if seconds >= 60 || minutes >= 60 {
		return 0, fmt.Errorf("invalid mission time HMMSS %d: minutes and seconds must be below 60", value)
	}

	return hours*3600 + minutes*60 + seconds, nil
}

func parseDDMMSS(value int, fieldName string, maxDegrees int, sign float64) (float64, error) {
	if value < 0 {
		return 0, fmt.Errorf("%s must be non-negative because hemisphere is configured separately", fieldName)
	}

	seconds := value % 100
	minutes := (value / 100) % 100
	degrees := value / 10000

	if degrees > maxDegrees || minutes >= 60 || seconds >= 60 {
		return 0, fmt.Errorf("invalid %s DDMMSS value %d", fieldName, value)
	}

	decimalDegrees := float64(degrees) + float64(minutes)/60 + float64(seconds)/3600
	return decimalDegrees * sign, nil
}
