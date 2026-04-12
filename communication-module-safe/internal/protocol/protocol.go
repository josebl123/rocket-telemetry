package protocol

import (
	"fmt"
	"strconv"
	"strings"

	"kranz/communication-module-safe/internal/model"
)

const (
	minFrameLength = 35
	maxFrameLength = 36
)

func ParseSystemStatusFrame(frame string) (model.SystemStatus, error) {
	frame = strings.TrimRight(frame, "\r\n")

	if len(frame) < minFrameLength || len(frame) > maxFrameLength {
		return model.SystemStatus{}, fmt.Errorf("unexpected frame length %d", len(frame))
	}
	if !strings.HasSuffix(frame, "|") {
		return model.SystemStatus{}, fmt.Errorf("frame must end with '|'")
	}
	if len(frame) < 33 {
		return model.SystemStatus{}, fmt.Errorf("frame too short to contain required fields")
	}

	state, err := parseLCState(frame[0:4])
	if err != nil {
		return model.SystemStatus{}, err
	}

	tankDepressVentTempCelsius, err := parseFloat32(frame[4:9], "tank depress vent temperature")
	if err != nil {
		return model.SystemStatus{}, err
	}
	loadingLinePressureBar, err := parseFloat32(frame[9:13], "loading line pressure")
	if err != nil {
		return model.SystemStatus{}, err
	}
	groundPressureBar, err := parseFloat32(frame[13:17], "ground pressure")
	if err != nil {
		return model.SystemStatus{}, err
	}
	groundTempCelsius, err := parseFloat32(frame[17:22], "ground temperature")
	if err != nil {
		return model.SystemStatus{}, err
	}
	obecBatteryVoltageVolt, err := parseFloat32(frame[22:27], "OBEC battery voltage")
	if err != nil {
		return model.SystemStatus{}, err
	}
	obecConnectionOK, err := parseBit(frame[27:28], "OBEC connection")
	if err != nil {
		return model.SystemStatus{}, err
	}
	engineValveOpen, err := parseBit(frame[28:29], "engine valve")
	if err != nil {
		return model.SystemStatus{}, err
	}
	loadingValveOpen, err := parseBit(frame[29:30], "loading valve")
	if err != nil {
		return model.SystemStatus{}, err
	}
	umbrilicalConnected, err := parseBit(frame[30:31], "umbrilical connected")
	if err != nil {
		return model.SystemStatus{}, err
	}
	umbrilicalFinishedDisconnect, err := parseBit(frame[31:32], "umbrilical disconnect")
	if err != nil {
		return model.SystemStatus{}, err
	}

	windField := strings.TrimSuffix(frame[32:], "|")
	if len(windField) < 2 || len(windField) > 3 {
		return model.SystemStatus{}, fmt.Errorf("wind speed field must be 2 or 3 digits, got %q", windField)
	}
	windSpeedKnt, err := strconv.ParseUint(windField, 10, 8)
	if err != nil {
		return model.SystemStatus{}, fmt.Errorf("failed to parse wind speed: %w", err)
	}

	obecConnectionStatus := "ERROR"
	if obecConnectionOK {
		obecConnectionStatus = "OK"
	}

	return model.SystemStatus{
		OnBoard: model.OnBoardSystemStatus{
			ConnectionStatus:           obecConnectionStatus,
			TankDepressVentTempCelsius: tankDepressVentTempCelsius,
			EngineValveOpen:            engineValveOpen,
			OBECBatteryVoltageVolt:     obecBatteryVoltageVolt,
			FlightComputersStatus: model.FlightComputersStatus{
				AdaOK:    true,
				AltiumOK: true,
			},
		},
		Launchpad: model.LaunchpadSystemStatus{
			ConnectionStatus:             "OK",
			CurrentState:                 state,
			LoadingLinePressureBar:       loadingLinePressureBar,
			GroundPressureBar:            groundPressureBar,
			GroundTempCelsius:            groundTempCelsius,
			LoadingValveOpen:             loadingValveOpen,
			UmbrilicalConnected:          umbrilicalConnected,
			UmbrilicalFinishedDisconnect: umbrilicalFinishedDisconnect,
		},
		WeatherData: model.WeatherData{
			WindSpeedKnt: uint8(windSpeedKnt),
		},
	}, nil
}

func parseFloat32(raw string, fieldName string) (float32, error) {
	value, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s from %q: %w", fieldName, raw, err)
	}
	return float32(value), nil
}

func parseBit(raw string, fieldName string) (bool, error) {
	switch raw {
	case "0":
		return false, nil
	case "1":
		return true, nil
	default:
		return false, fmt.Errorf("failed to parse %s from %q: expected 0 or 1", fieldName, raw)
	}
}

func parseLCState(raw string) (model.LCState, error) {
	switch raw {
	case "STBY":
		return model.STANDBY, nil
	case "STPW":
		return model.STANDBY_PRESSURE_WARNING, nil
	case "STPE":
		return model.STANDBY_PRESSURE_WARNING_EXT_VENT, nil
	case "LDNG":
		return model.LOADING, nil
	case "PRFC":
		return model.PRE_FLIGHT_CHECK, nil
	case "PRLW":
		return model.PRE_LAUNCH_WIND_CHECK, nil
	case "PRLU":
		return model.PRE_LAUNCH_UMBRILICAL_DISCONNECT, nil
	case "IGVO":
		return model.IGNITION_OPEN_VALVE, nil
	case "IGON":
		return model.IGNITION_IGNITERS_ON, nil
	case "IGOF":
		return model.IGNITION_IGNITERS_OFF, nil
	case "ABRT":
		return model.ABORT, nil
	default:
		return "", fmt.Errorf("unknown LC state %q", raw)
	}
}
