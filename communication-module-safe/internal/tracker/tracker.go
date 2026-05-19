package tracker

import (
	"fmt"

	"kranz/communication-module-safe/internal/model"
)

type AntennaPosition struct {
	X float64
	Y float64
	Z float64
}

func FormatPositionPacket(antenna AntennaPosition, telemetry model.Telemetry) []byte {
	return []byte(fmt.Sprintf(
		"P,%.7f,%.7f,%.2f,%.7f,%.7f,%.2f,;\n",
		antenna.X,
		antenna.Y,
		antenna.Z,
		telemetry.GNSSLatitude,
		telemetry.GNSSLongitude,
		float64(telemetry.GNSSAltitudeM),
	))
}
