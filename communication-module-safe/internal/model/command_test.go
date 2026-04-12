package model

import "testing"

func TestValveCommandEncodesASCIIValue(t *testing.T) {
	valve := ENGINE_VALVE
	value := uint8(1)
	command := Command{
		CommandType: VALVE_COMMAND,
		Valve:       &valve,
		UintValue:   &value,
	}

	got, err := command.Encode()
	if err != nil {
		t.Fatalf("Encode() returned error: %v", err)
	}

	want := "VCENGV1|"
	if string(got) != want {
		t.Fatalf("Encode() = %q, want %q", string(got), want)
	}
}

func TestRawCommandRejectsEmbeddedNewlines(t *testing.T) {
	command := Command{
		CommandType: RAW_COMMAND,
		StringValue: "SSSTBY|\nEV1|",
	}

	if err := command.Validate(); err == nil {
		t.Fatalf("Validate() expected error for embedded newline")
	}
}
