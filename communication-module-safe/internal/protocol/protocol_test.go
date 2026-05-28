package protocol

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
)

func TestParseTelemetryFrame(t *testing.T) {
	receivedAt := time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC)
	frame := testPayload()

	got, err := ParseTelemetryFrame(frame, receivedAt)
	if err != nil {
		t.Fatalf("ParseTelemetryFrame() returned error: %v", err)
	}

	if got.ReceivedAt != receivedAt {
		t.Fatalf("ReceivedAt = %v, want %v", got.ReceivedAt, receivedAt)
	}
	if got.TimestampUS != 12_345_678 {
		t.Fatalf("TimestampUS = %d, want 12345678", got.TimestampUS)
	}
	if got.MissionTimeSeconds != 12.345678 {
		t.Fatalf("MissionTimeSeconds = %v, want 12.345678", got.MissionTimeSeconds)
	}
	if got.FrameNumber != 42 || got.PacketNumber != 42 {
		t.Fatalf("FrameNumber/PacketNumber = %d/%d, want 42/42", got.FrameNumber, got.PacketNumber)
	}
	if got.IMUTimestampUS != 12_345_000 {
		t.Fatalf("IMUTimestampUS = %d, want 12345000", got.IMUTimestampUS)
	}
	if !almostEqual(got.IMUAccelXG, 0.1) || !almostEqual(got.IMUAccelYG, -0.2) || !almostEqual(got.IMUAccelZG, 1.03) {
		t.Fatalf("IMU accel = %v/%v/%v, want 0.1/-0.2/1.03", got.IMUAccelXG, got.IMUAccelYG, got.IMUAccelZG)
	}
	if !almostEqual(got.IMUGyroXDPS, 1.5) || !almostEqual(got.IMUGyroYDPS, -2.5) || !almostEqual(got.IMUGyroZDPS, 0.25) {
		t.Fatalf("IMU gyro = %v/%v/%v, want 1.5/-2.5/0.25", got.IMUGyroXDPS, got.IMUGyroYDPS, got.IMUGyroZDPS)
	}
	if got.IMUErrorCount != 3 {
		t.Fatalf("IMUErrorCount = %d, want 3", got.IMUErrorCount)
	}
	if !almostEqual(got.ADXLXG, 0.4) || !almostEqual(got.ADXLYG, -0.5) || !almostEqual(got.ADXLZG, 12.25) {
		t.Fatalf("ADXL = %v/%v/%v, want 0.4/-0.5/12.25", got.ADXLXG, got.ADXLYG, got.ADXLZG)
	}
	if !almostEqual(got.BaroPressureMbar, 1001.5) || !almostEqual(got.PressureHPA, 1001.5) {
		t.Fatalf("BaroPressureMbar/PressureHPA = %v/%v, want 1001.5/1001.5", got.BaroPressureMbar, got.PressureHPA)
	}
	if !almostEqual(got.BaroPressureKPA, 100.15) || !almostEqual(got.PressureKPA, 100.15) {
		t.Fatalf("BaroPressureKPA/PressureKPA = %v/%v, want 100.15/100.15", got.BaroPressureKPA, got.PressureKPA)
	}
	if !almostEqual(got.BaroTemperatureC, 23.75) || !almostEqual(got.TemperatureCelsius, 23.75) {
		t.Fatalf("BaroTemperatureC/TemperatureCelsius = %v/%v, want 23.75/23.75", got.BaroTemperatureC, got.TemperatureCelsius)
	}
	if !almostEqual(got.BaroAltitudeM, 148.5) {
		t.Fatalf("BaroAltitudeM = %v, want 148.5", got.BaroAltitudeM)
	}
	if got.BatteryMV != 7420 || !almostEqual(got.BatteryV, 7.42) {
		t.Fatalf("BatteryMV/BatteryV = %d/%v, want 7420/7.42", got.BatteryMV, got.BatteryV)
	}
	if !almostEqual(got.GNSSLatitude, -34.603722) || !almostEqual(got.GNSSLongitude, -58.381592) {
		t.Fatalf("GNSS lat/lon = %.7f/%.7f, want -34.6037220/-58.3815920", got.GNSSLatitude, got.GNSSLongitude)
	}
	if !almostEqual(got.GNSSHeightM, 120.5) || !almostEqual(got.GNSSHMSLM, 98.75) || !almostEqual(got.GNSSAltitudeM, 98.75) {
		t.Fatalf("GNSS heights = %v/%v/%v, want 120.5/98.75/98.75", got.GNSSHeightM, got.GNSSHMSLM, got.GNSSAltitudeM)
	}
	if !almostEqual(got.GNSSVelNMS, 1.1) || !almostEqual(got.GNSSVelEMS, -2.2) || !almostEqual(got.GNSSVelDMS, 0.3) {
		t.Fatalf("GNSS velocities = %v/%v/%v, want 1.1/-2.2/0.3", got.GNSSVelNMS, got.GNSSVelEMS, got.GNSSVelDMS)
	}
	if !almostEqual(got.GNSSGroundSpeedMS, 2.459) || !almostEqual(got.VelocityMS, 2.459) {
		t.Fatalf("GNSSGroundSpeedMS/VelocityMS = %v/%v, want 2.459/2.459", got.GNSSGroundSpeedMS, got.VelocityMS)
	}
	if !almostEqual(got.GNSSHAccM, 0.8) || !almostEqual(got.GNSSVAccM, 1.2) || !almostEqual(got.GNSSSAccMS, 0.15) {
		t.Fatalf("GNSS accuracies = %v/%v/%v, want 0.8/1.2/0.15", got.GNSSHAccM, got.GNSSVAccM, got.GNSSSAccMS)
	}
	if got.GNSSFixType != 3 || got.Satellites != 12 || got.GNSSFlags != 0xAB || got.GNSSReserved != 0xCD {
		t.Fatalf("GNSS status = fix %d sv %d flags %d reserved %d, want 3/12/0xAB/0xCD", got.GNSSFixType, got.Satellites, got.GNSSFlags, got.GNSSReserved)
	}
	if got.Freshness != 7 || got.CRC16 != 0xBEEF {
		t.Fatalf("Freshness/CRC16 = %d/%04X, want 7/BEEF", got.Freshness, got.CRC16)
	}
}

func TestParseTelemetryFrameRejectsWrongLength(t *testing.T) {
	frame := testPayload()

	if _, err := ParseTelemetryFrame(frame[:len(frame)-1], time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for short frame")
	}
}

func TestParseTelemetryFrameRejectsInvalidFloat(t *testing.T) {
	frame := testPayload()
	putFloat32(frame, 20, float32(math.NaN()))

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for NaN float")
	}
}

func TestParseTelemetryFrameRejectsInvalidGNSS(t *testing.T) {
	frame := testPayload()
	putInt32(frame, 90, 91_0000000)

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid latitude")
	}
}

func TestParseTelemetryFrameRejectsInvalidStatus(t *testing.T) {
	frame := testPayload()
	frame[130] = 9

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid fix type")
	}

	frame = testPayload()
	frame[131] = 99
	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid satellite count")
	}
}

func testPayload() []byte {
	frame := make([]byte, TelemetryPayloadBytes)

	binary.LittleEndian.PutUint64(frame[0:8], 12_345_678)
	binary.LittleEndian.PutUint32(frame[8:12], 42)
	binary.LittleEndian.PutUint64(frame[12:20], 12_345_000)
	putFloat32(frame, 20, 0.1)
	putFloat32(frame, 24, -0.2)
	putFloat32(frame, 28, 1.03)
	putFloat32(frame, 32, 1.5)
	putFloat32(frame, 36, -2.5)
	putFloat32(frame, 40, 0.25)
	putFloat32(frame, 44, 31.1)
	putFloat32(frame, 48, 32.2)
	binary.LittleEndian.PutUint32(frame[52:56], 3)
	putFloat32(frame, 56, 0.4)
	putFloat32(frame, 60, -0.5)
	putFloat32(frame, 64, 12.25)
	putFloat32(frame, 68, 1001.5)
	putFloat32(frame, 72, 23.75)
	putFloat32(frame, 76, 148.5)
	binary.LittleEndian.PutUint16(frame[80:82], 7420)
	binary.LittleEndian.PutUint32(frame[82:86], 345_000)
	putInt32(frame, 86, -583_815_920)
	putInt32(frame, 90, -346_037_220)
	putInt32(frame, 94, 120_500)
	putInt32(frame, 98, 98_750)
	putInt32(frame, 102, 1_100)
	putInt32(frame, 106, -2_200)
	putInt32(frame, 110, 300)
	putInt32(frame, 114, 2_459)
	binary.LittleEndian.PutUint32(frame[118:122], 800)
	binary.LittleEndian.PutUint32(frame[122:126], 1_200)
	binary.LittleEndian.PutUint32(frame[126:130], 150)
	frame[130] = 3
	frame[131] = 12
	frame[132] = 0xAB
	frame[133] = 0xCD
	frame[134] = 7
	binary.LittleEndian.PutUint16(frame[135:137], 0xBEEF)
	return frame
}

func putFloat32(frame []byte, offset int, value float32) {
	binary.LittleEndian.PutUint32(frame[offset:offset+4], math.Float32bits(value))
}

func putInt32(frame []byte, offset int, value int32) {
	binary.LittleEndian.PutUint32(frame[offset:offset+4], uint32(value))
}

func almostEqual(a, b float64) bool {
	const tolerance = 0.00001
	return a > b-tolerance && a < b+tolerance
}
