package tracker

import (
	"testing"

	"kranz/communication-module-safe/internal/model"
)

func TestFormatPositionPacket(t *testing.T) {
	got := string(FormatPositionPacket(
		AntennaPosition{X: -34.603722, Y: -58.381592, Z: 25.4},
		model.Telemetry{
			GNSSLatitude:  28.7561111111,
			GNSSLongitude: -80.3958333333,
			GNSSAltitudeM: 123,
		},
	))

	want := "P,-34.6037220,-58.3815920,25.40,28.7561111,-80.3958333,123.00,;\n"
	if got != want {
		t.Fatalf("FormatPositionPacket() = %q, want %q", got, want)
	}
}
