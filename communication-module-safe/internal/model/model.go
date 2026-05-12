package model

import (
	"fmt"
	"strings"
	"time"
)

type FlightComputersStatus struct {
	AltiumOK bool `json:"altium_ok"`
	AdaOK    bool `json:"ada_ok"`
}

type LCState string

const (
	STANDBY                           LCState = "STANDBY"
	STANDBY_PRESSURE_WARNING          LCState = "STANDBY_PRESSURE_WARNING"
	STANDBY_PRESSURE_WARNING_EXT_VENT LCState = "STANDBY_PRESSURE_WARNING_EXTERNAL_VENT"
	LOADING                           LCState = "LOADING"
	PRE_FLIGHT_CHECK                  LCState = "PRE_FLIGHT_CHECK"
	PRE_LAUNCH_WIND_CHECK             LCState = "PRE_LAUNCH_WIND_CHECK"
	PRE_LAUNCH_UMBRILICAL_DISCONNECT  LCState = "PRE_LAUNCH_UMBRILICAL_DISCONNECT"
	IGNITION_OPEN_VALVE               LCState = "IGNITION_OPEN_VALVE"
	IGNITION_IGNITERS_ON              LCState = "IGNITION_IGNITERS_ON"
	IGNITION_IGNITERS_OFF             LCState = "IGNITION_IGNITERS_OFF"
	ABORT                             LCState = "ABORT"
)

type Telemetry struct {
	ReceivedAt         time.Time `json:"received_at"`
	ConnectionStatus   string    `json:"connection_status"`
	MissionTimeHMMSS   int       `json:"mission_time_hmmss"`
	MissionTimeSeconds int       `json:"mission_time_seconds"`
	PacketNumber       int       `json:"packet_number"`
	FSMState           int       `json:"fsm_state"`
	BatteryPercent     int       `json:"battery_percent"`
	ADXLY              int       `json:"adxl_y"`
	IIMY               int       `json:"iim_y"`
	RollDegrees        float64   `json:"roll_degrees"`
	PitchDegrees       float64   `json:"pitch_degrees"`
	VelocityCMS        int       `json:"velocity_cm_s"`
	VelocityMS         float64   `json:"velocity_m_s"`
	BaroAltitudeCM     int       `json:"baro_altitude_cm"`
	BaroAltitudeM      float64   `json:"baro_altitude_m"`
	GNSSLatitude       float64   `json:"gnss_latitude"`
	GNSSLongitude      float64   `json:"gnss_longitude"`
	GNSSAltitudeM      int       `json:"gnss_altitude_m"`
	Satellites         int       `json:"satellites"`
	PressureHPA        int       `json:"pressure_hpa"`
	PressureKPA        float64   `json:"pressure_kpa"`
	TemperatureCelsius int       `json:"temperature_celsius"`
	RawRollTenths      int       `json:"raw_roll_tenths"`
	RawPitchTenths     int       `json:"raw_pitch_tenths"`
}

type CommandType string

const (
	VALVE_COMMAND                        CommandType = "VALVE_COMMAND"
	SWITCH_STATE_COMMAND                 CommandType = "SWITCH_STATE_COMMAND"
	SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND CommandType = "SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND"
	EMPTY_COMMAND                        CommandType = "EMPTY_COMMAND"
	RAW_COMMAND                          CommandType = "RAW_COMMAND"
)

type Valve string

const (
	TANK_DEPRESS_VENT_VALVE         Valve = "TANK_DEPRESS_VENT_VALVE"
	ENGINE_VALVE                    Valve = "ENGINE_VALVE"
	LOADING_VALVE                   Valve = "LOADING_VALVE"
	LOADING_LINE_DEPRESS_VENT_VALVE Valve = "LOADING_LINE_DEPRESS_VENT_VALVE"
)

type Command struct {
	CommandType CommandType `json:"command_type"`
	UintValue   *uint8      `json:"uint_value,omitempty"`
	Valve       *Valve      `json:"valve,omitempty"`
	State       *LCState    `json:"state,omitempty"`
	BoolValue   *bool       `json:"bool_value,omitempty"`
	StringValue string      `json:"string_value,omitempty"`
}

func (command Command) Validate() error {
	switch command.CommandType {
	case VALVE_COMMAND:
		if command.Valve == nil {
			return fmt.Errorf("valve is required for VALVE_COMMAND")
		}
		if command.UintValue == nil {
			return fmt.Errorf("uint_value is required for VALVE_COMMAND")
		}
		if *command.UintValue > 1 {
			return fmt.Errorf("uint_value must be 0 or 1 for VALVE_COMMAND")
		}
		switch *command.Valve {
		case TANK_DEPRESS_VENT_VALVE, ENGINE_VALVE, LOADING_VALVE, LOADING_LINE_DEPRESS_VENT_VALVE:
			return nil
		default:
			return fmt.Errorf("unsupported valve %q", *command.Valve)
		}
	case SWITCH_STATE_COMMAND:
		if command.State == nil {
			return fmt.Errorf("state is required for SWITCH_STATE_COMMAND")
		}
		if _, err := command.StateCode(); err != nil {
			return err
		}
		return nil
	case SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND:
		if command.BoolValue == nil {
			return fmt.Errorf("bool_value is required for SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND")
		}
		return nil
	case EMPTY_COMMAND:
		return nil
	case RAW_COMMAND:
		trimmed := strings.TrimRight(command.StringValue, "\r\n")
		if trimmed == "" {
			return fmt.Errorf("string_value is required for RAW_COMMAND")
		}
		if strings.ContainsAny(trimmed, "\r\n") {
			return fmt.Errorf("string_value must not contain embedded newlines")
		}
		return nil
	default:
		return fmt.Errorf("unsupported command_type %q", command.CommandType)
	}
}

func (command Command) Encode() ([]byte, error) {
	if err := command.Validate(); err != nil {
		return nil, err
	}

	switch command.CommandType {
	case VALVE_COMMAND:
		prefix := ""
		switch *command.Valve {
		case TANK_DEPRESS_VENT_VALVE:
			prefix = "VCTDVV"
		case ENGINE_VALVE:
			prefix = "VCENGV"
		case LOADING_VALVE:
			prefix = "VCLDGV"
		case LOADING_LINE_DEPRESS_VENT_VALVE:
			prefix = "VCLDVV"
		}
		return []byte(fmt.Sprintf("%s%d|", prefix, *command.UintValue)), nil
	case SWITCH_STATE_COMMAND:
		code, err := command.StateCode()
		if err != nil {
			return nil, err
		}
		return []byte("SS" + code + "|"), nil
	case SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND:
		if *command.BoolValue {
			return []byte("EV1|"), nil
		}
		return []byte("EV0|"), nil
	case EMPTY_COMMAND:
		return []byte{}, nil
	case RAW_COMMAND:
		return []byte(strings.TrimRight(command.StringValue, "\r\n")), nil
	default:
		return nil, fmt.Errorf("unsupported command_type %q", command.CommandType)
	}
}

func (command Command) StateCode() (string, error) {
	if command.State == nil {
		return "", fmt.Errorf("state is required")
	}
	switch *command.State {
	case STANDBY:
		return "STBY", nil
	case STANDBY_PRESSURE_WARNING:
		return "STPW", nil
	case STANDBY_PRESSURE_WARNING_EXT_VENT:
		return "STPE", nil
	case LOADING:
		return "LDNG", nil
	case PRE_FLIGHT_CHECK:
		return "PRFC", nil
	case PRE_LAUNCH_WIND_CHECK:
		return "PRLW", nil
	case PRE_LAUNCH_UMBRILICAL_DISCONNECT:
		return "PRLU", nil
	case IGNITION_OPEN_VALVE:
		return "IGVO", nil
	case IGNITION_IGNITERS_ON:
		return "IGON", nil
	case IGNITION_IGNITERS_OFF:
		return "IGOF", nil
	case ABORT:
		return "ABRT", nil
	default:
		return "", fmt.Errorf("unsupported state %q", *command.State)
	}
}

type HealthReport struct {
	Status                string     `json:"status"`
	CommandsEnabled       bool       `json:"commands_enabled"`
	LatestStatusAvailable bool       `json:"latest_status_available"`
	LastTelemetryAt       *time.Time `json:"last_telemetry_at,omitempty"`
	TelemetryAgeSeconds   float64    `json:"telemetry_age_seconds,omitempty"`
	LastRawFrame          string     `json:"last_raw_frame,omitempty"`
	LastParseError        string     `json:"last_parse_error,omitempty"`
	LastTransportError    string     `json:"last_transport_error,omitempty"`
	LastCommand           string     `json:"last_command,omitempty"`
	LastCommandAt         *time.Time `json:"last_command_at,omitempty"`
	Subscribers           int        `json:"subscribers"`
}
