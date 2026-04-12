package protocol

import (
	"testing"

	"kranz/communication-module-safe/internal/model"
)

func TestParseSystemStatusFrame(t *testing.T) {
	frame := "STBY038.200500038019.412.341101002|"

	got, err := ParseSystemStatusFrame(frame)
	if err != nil {
		t.Fatalf("ParseSystemStatusFrame() returned error: %v", err)
	}

	if got.Launchpad.CurrentState != model.STANDBY {
		t.Fatalf("CurrentState = %q, want %q", got.Launchpad.CurrentState, model.STANDBY)
	}
	if got.OnBoard.TankDepressVentTempCelsius != 38.2 {
		t.Fatalf("TankDepressVentTempCelsius = %v, want 38.2", got.OnBoard.TankDepressVentTempCelsius)
	}
	if got.Launchpad.LoadingLinePressureBar != 50 {
		t.Fatalf("LoadingLinePressureBar = %v, want 50", got.Launchpad.LoadingLinePressureBar)
	}
	if got.Launchpad.GroundPressureBar != 38 {
		t.Fatalf("GroundPressureBar = %v, want 38", got.Launchpad.GroundPressureBar)
	}
	if got.Launchpad.GroundTempCelsius != 19.4 {
		t.Fatalf("GroundTempCelsius = %v, want 19.4", got.Launchpad.GroundTempCelsius)
	}
	if got.OnBoard.OBECBatteryVoltageVolt != 12.34 {
		t.Fatalf("OBECBatteryVoltageVolt = %v, want 12.34", got.OnBoard.OBECBatteryVoltageVolt)
	}
	if !got.OnBoard.EngineValveOpen {
		t.Fatalf("EngineValveOpen = false, want true")
	}
	if !got.Launchpad.UmbrilicalConnected {
		t.Fatalf("UmbrilicalConnected = false, want true")
	}
	if got.Launchpad.UmbrilicalFinishedDisconnect {
		t.Fatalf("UmbrilicalFinishedDisconnect = true, want false")
	}
	if got.WeatherData.WindSpeedKnt != 2 {
		t.Fatalf("WindSpeedKnt = %d, want 2", got.WeatherData.WindSpeedKnt)
	}
}

func TestParseSystemStatusFrameRejectsMissingDelimiter(t *testing.T) {
	frame := "STBY038.200500038019.412.341101002"

	if _, err := ParseSystemStatusFrame(frame); err == nil {
		t.Fatalf("ParseSystemStatusFrame() expected error for missing delimiter")
	}
}
