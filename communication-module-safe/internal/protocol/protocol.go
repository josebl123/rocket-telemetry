package protocol

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"kranz/communication-module-safe/internal/model"
)

var TelemetryHeader = []byte{0x5A, 0xA5}

const (
	TelemetryPayloadBytes = 136
	telemetryCRCOffset    = TelemetryPayloadBytes - 2
)

func ParseTelemetryFrame(frame []byte, receivedAt time.Time) (model.Telemetry, error) {
	if len(frame) != TelemetryPayloadBytes {
		return model.Telemetry{}, fmt.Errorf("unexpected telemetry payload length %d, want %d", len(frame), TelemetryPayloadBytes)
	}

	crc16 := binary.LittleEndian.Uint16(frame[telemetryCRCOffset:TelemetryPayloadBytes])
	calculatedCRC16 := CRC16CCITTFalse(frame[:telemetryCRCOffset])
	if crc16 != calculatedCRC16 {
		return model.Telemetry{}, fmt.Errorf("crc16 mismatch: got 0x%04X, want 0x%04X", crc16, calculatedCRC16)
	}

	timestampUS := binary.LittleEndian.Uint64(frame[0:8])
	frameNumber := binary.LittleEndian.Uint32(frame[8:12])
	imuTimestampUS := binary.LittleEndian.Uint64(frame[12:20])

	imuAccelXG := readFloat32(frame[20:24])
	imuAccelYG := readFloat32(frame[24:28])
	imuAccelZG := readFloat32(frame[28:32])
	imuGyroXDPS := readFloat32(frame[32:36])
	imuGyroYDPS := readFloat32(frame[36:40])
	imuGyroZDPS := readFloat32(frame[40:44])
	imuTemp1C := readFloat32(frame[44:48])
	imuTemp2C := readFloat32(frame[48:52])
	imuErrorCount := binary.LittleEndian.Uint32(frame[52:56])

	adxlXG := readFloat32(frame[56:60])
	adxlYG := readFloat32(frame[60:64])
	adxlZG := readFloat32(frame[64:68])

	baroPressureMbar := readFloat32(frame[68:72])
	baroTemperatureC := readFloat32(frame[72:76])
	baroAltitudeM := readFloat32(frame[76:80])

	batteryMV := binary.LittleEndian.Uint16(frame[80:82])

	gnssITOWMS := binary.LittleEndian.Uint32(frame[82:86])
	gnssLonDegE7 := int32(binary.LittleEndian.Uint32(frame[86:90]))
	gnssLatDegE7 := int32(binary.LittleEndian.Uint32(frame[90:94]))
	gnssHeightMM := int32(binary.LittleEndian.Uint32(frame[94:98]))
	gnssHMSLMM := int32(binary.LittleEndian.Uint32(frame[98:102]))
	gnssVelNMMs := int32(binary.LittleEndian.Uint32(frame[102:106]))
	gnssVelEMMs := int32(binary.LittleEndian.Uint32(frame[106:110]))
	gnssVelDMMs := int32(binary.LittleEndian.Uint32(frame[110:114]))
	gnssGSpeedMMs := int32(binary.LittleEndian.Uint32(frame[114:118]))
	gnssHAccMM := binary.LittleEndian.Uint32(frame[118:122])
	gnssVAccMM := binary.LittleEndian.Uint32(frame[122:126])
	gnssSAccMMs := binary.LittleEndian.Uint32(frame[126:130])
	gnssFixType := frame[130]
	gnssNumSV := frame[131]
	gnssFlags := frame[132]
	freshness := frame[133]

	floatFields := map[string]float64{
		"imu.accel_x_g":      imuAccelXG,
		"imu.accel_y_g":      imuAccelYG,
		"imu.accel_z_g":      imuAccelZG,
		"imu.gyro_x_dps":     imuGyroXDPS,
		"imu.gyro_y_dps":     imuGyroYDPS,
		"imu.gyro_z_dps":     imuGyroZDPS,
		"imu.temp1_c":        imuTemp1C,
		"imu.temp2_c":        imuTemp2C,
		"adxl.x_g":           adxlXG,
		"adxl.y_g":           adxlYG,
		"adxl.z_g":           adxlZG,
		"baro.pressure_mbar": baroPressureMbar,
		"baro.temperature_c": baroTemperatureC,
		"baro.altitude_m":    baroAltitudeM,
	}
	for field, value := range floatFields {
		if !isFinite(value) {
			return model.Telemetry{}, fmt.Errorf("%s must be finite, got %v", field, value)
		}
	}
	if batteryMV == 0 {
		return model.Telemetry{}, fmt.Errorf("battery_mv must be positive")
	}
	if gnssFixType > 5 {
		return model.Telemetry{}, fmt.Errorf("gnss.fixType must be between 0 and 5, got %d", gnssFixType)
	}
	if gnssNumSV > 64 {
		return model.Telemetry{}, fmt.Errorf("gnss.numSV must be between 0 and 64, got %d", gnssNumSV)
	}

	gnssLatitude := float64(gnssLatDegE7) / 1e7
	gnssLongitude := float64(gnssLonDegE7) / 1e7
	if gnssLatitude < -90 || gnssLatitude > 90 {
		return model.Telemetry{}, fmt.Errorf("gnss latitude out of range: %.7f", gnssLatitude)
	}
	if gnssLongitude < -180 || gnssLongitude > 180 {
		return model.Telemetry{}, fmt.Errorf("gnss longitude out of range: %.7f", gnssLongitude)
	}

	gnssHeightM := float64(gnssHeightMM) / 1000
	gnssHMSLM := float64(gnssHMSLMM) / 1000
	gnssVelNMS := float64(gnssVelNMMs) / 1000
	gnssVelEMS := float64(gnssVelEMMs) / 1000
	gnssVelDMS := float64(gnssVelDMMs) / 1000
	gnssGroundSpeedMS := float64(gnssGSpeedMMs) / 1000
	gnssHAccM := float64(gnssHAccMM) / 1000
	gnssVAccM := float64(gnssVAccMM) / 1000
	gnssSAccMS := float64(gnssSAccMMs) / 1000
	baroPressureKPA := baroPressureMbar / 10
	batteryV := float64(batteryMV) / 1000
	adxlMagnitudeG := magnitude(adxlXG, adxlYG, adxlZG)
	imuAccelMagnitudeG := magnitude(imuAccelXG, imuAccelYG, imuAccelZG)

	return model.Telemetry{
		ReceivedAt:         receivedAt,
		ConnectionStatus:   "OK",
		TimestampUS:        timestampUS,
		IMUTimestampUS:     imuTimestampUS,
		FrameNumber:        frameNumber,
		PacketNumber:       frameNumber,
		MissionTimeSeconds: float64(timestampUS) / 1_000_000,
		IMUAccelXG:         imuAccelXG,
		IMUAccelYG:         imuAccelYG,
		IMUAccelZG:         imuAccelZG,
		IMUAccelMagnitudeG: imuAccelMagnitudeG,
		IMUGyroXDPS:        imuGyroXDPS,
		IMUGyroYDPS:        imuGyroYDPS,
		IMUGyroZDPS:        imuGyroZDPS,
		IMUTemp1C:          imuTemp1C,
		IMUTemp2C:          imuTemp2C,
		IMUErrorCount:      imuErrorCount,
		ADXLXG:             adxlXG,
		ADXLYG:             adxlYG,
		ADXLZG:             adxlZG,
		ADXLMagnitudeG:     adxlMagnitudeG,
		BaroPressureMbar:   baroPressureMbar,
		BaroPressureKPA:    baroPressureKPA,
		BaroTemperatureC:   baroTemperatureC,
		BaroAltitudeM:      baroAltitudeM,
		BatteryMV:          batteryMV,
		BatteryV:           batteryV,
		GNSSITOWMS:         gnssITOWMS,
		GNSSLongitudeDegE7: gnssLonDegE7,
		GNSSLatitudeDegE7:  gnssLatDegE7,
		GNSSHeightMM:       gnssHeightMM,
		GNSSHMSLMM:         gnssHMSLMM,
		GNSSLatitude:       gnssLatitude,
		GNSSLongitude:      gnssLongitude,
		GNSSHeightM:        gnssHeightM,
		GNSSHMSLM:          gnssHMSLM,
		GNSSAltitudeM:      gnssHMSLM,
		GNSSVelNMS:         gnssVelNMS,
		GNSSVelEMS:         gnssVelEMS,
		GNSSVelDMS:         gnssVelDMS,
		GNSSGroundSpeedMS:  gnssGroundSpeedMS,
		GNSSHAccM:          gnssHAccM,
		GNSSVAccM:          gnssVAccM,
		GNSSSAccMS:         gnssSAccMS,
		GNSSFixType:        gnssFixType,
		Satellites:         int(gnssNumSV),
		GNSSFlags:          gnssFlags,
		Freshness:          freshness,
		CRC16:              crc16,
		VelocityMS:         gnssGroundSpeedMS,
		PressureHPA:        baroPressureMbar,
		PressureKPA:        baroPressureKPA,
		TemperatureCelsius: baroTemperatureC,
	}, nil
}

func readFloat32(raw []byte) float64 {
	return float64(math.Float32frombits(binary.LittleEndian.Uint32(raw)))
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func magnitude(x, y, z float64) float64 {
	return math.Sqrt(x*x + y*y + z*z)
}

func CRC16CCITTFalse(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, value := range data {
		crc ^= uint16(value) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
