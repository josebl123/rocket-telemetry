package protocol

import (
	"encoding/binary"
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"strings"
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
	if got.GNSSFixType != 3 || got.Satellites != 12 || got.GNSSFlags != 0xAB {
		t.Fatalf("GNSS status = fix %d sv %d flags %d, want 3/12/0xAB", got.GNSSFixType, got.Satellites, got.GNSSFlags)
	}
	expectedCRC16 := CRC16CCITTFalse(frame[:telemetryCRCOffset])
	if got.Freshness != 7 || got.CRC16 != expectedCRC16 {
		t.Fatalf("Freshness/CRC16 = %d/%04X, want 7/%04X", got.Freshness, got.CRC16, expectedCRC16)
	}
}

func TestCRC16CCITTFalse(t *testing.T) {
	if got := CRC16CCITTFalse([]byte("123456789")); got != 0x29B1 {
		t.Fatalf("CRC16CCITTFalse() = 0x%04X, want 0x29B1", got)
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
	setCRC16(frame)

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for NaN float")
	}
}

func TestParseTelemetryFrameRejectsInvalidGNSS(t *testing.T) {
	frame := testPayload()
	putInt32(frame, 90, 91_0000000)
	setCRC16(frame)

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid latitude")
	}
}

func TestParseTelemetryFrameRejectsInvalidStatus(t *testing.T) {
	frame := testPayload()
	frame[130] = 9
	setCRC16(frame)

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid fix type")
	}

	frame = testPayload()
	frame[131] = 99
	setCRC16(frame)
	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for invalid satellite count")
	}
}

func TestParseTelemetryFrameRejectsCRC16Mismatch(t *testing.T) {
	frame := testPayload()
	frame[20] ^= 0x01

	if _, err := ParseTelemetryFrame(frame, time.Now()); err == nil {
		t.Fatalf("ParseTelemetryFrame() expected error for CRC mismatch")
	}
}

func TestParseTelemetryFrameWithCSVFixture(t *testing.T) {
	path := os.Getenv("TELEMETRY_LOG_CSV")
	if path == "" {
		t.Skip("set TELEMETRY_LOG_CSV to validate a decoded telemetry CSV fixture")
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open TELEMETRY_LOG_CSV: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("read TELEMETRY_LOG_CSV: %v", err)
	}
	if len(records) < 2 {
		t.Fatalf("TELEMETRY_LOG_CSV must contain a header and at least one sample")
	}

	header := csvHeader(records[0])
	parsed := 0
	var firstFrame, lastFrame uint32
	var firstTimestampUS, lastTimestampUS uint64
	var firstBatteryMV uint16
	var firstLatitude, firstLongitude float64
	batteryChanges := 0
	gpsChanges := 0
	for rowNumber, row := range records[1:] {
		frame := csvTelemetryPayload(t, header, row)
		got, err := ParseTelemetryFrame(frame, time.Unix(0, 0))
		if err != nil {
			t.Fatalf("parse CSV row %d: %v", rowNumber+2, err)
		}

		wantFrameNumber := uint32(csvUint(t, header, row, "frame_number", 32))
		wantTimestampUS := csvUint(t, header, row, "timestamp_us", 64)
		if got.FrameNumber != wantFrameNumber || got.TimestampUS != wantTimestampUS {
			t.Fatalf("CSV row %d parsed frame/timestamp = %d/%d, want %d/%d", rowNumber+2, got.FrameNumber, got.TimestampUS, wantFrameNumber, wantTimestampUS)
		}
		if rowNumber == 0 {
			firstFrame = got.FrameNumber
			firstTimestampUS = got.TimestampUS
			firstBatteryMV = got.BatteryMV
			firstLatitude = got.GNSSLatitude
			firstLongitude = got.GNSSLongitude
		} else {
			if got.BatteryMV != firstBatteryMV {
				batteryChanges++
			}
			if got.GNSSLatitude != firstLatitude || got.GNSSLongitude != firstLongitude {
				gpsChanges++
			}
		}
		lastFrame = got.FrameNumber
		lastTimestampUS = got.TimestampUS
		parsed++
	}

	if parsed < 1000 {
		t.Fatalf("parsed %d CSV samples, want at least 1000", parsed)
	}
	if firstFrame != 0 || lastFrame <= firstFrame {
		t.Fatalf("CSV frame sequence = %d..%d, want increasing frames from 0", firstFrame, lastFrame)
	}
	durationSeconds := float64(lastTimestampUS-firstTimestampUS) / 1_000_000
	rateHz := float64(parsed-1) / durationSeconds
	if rateHz < 95 || rateHz > 105 {
		t.Fatalf("CSV sample rate = %.2f Hz, want about 100 Hz", rateHz)
	}
	if batteryChanges != 0 {
		t.Fatalf("CSV battery changed %d times, fixture was expected to be hardcoded", batteryChanges)
	}
	if gpsChanges != 0 {
		t.Fatalf("CSV GPS changed %d times, fixture was expected to be hardcoded", gpsChanges)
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
	frame[133] = 7
	setCRC16(frame)
	return frame
}

func csvTelemetryPayload(t *testing.T, header map[string]int, row []string) []byte {
	t.Helper()
	frame := make([]byte, TelemetryPayloadBytes)

	timestampUS := csvUint(t, header, row, "timestamp_us", 64)
	binary.LittleEndian.PutUint64(frame[0:8], timestampUS)
	binary.LittleEndian.PutUint32(frame[8:12], uint32(csvUint(t, header, row, "frame_number", 32)))
	binary.LittleEndian.PutUint64(frame[12:20], timestampUS)
	putFloat32(frame, 20, float32(csvFloat(t, header, row, "imu_ax_g")))
	putFloat32(frame, 24, float32(csvFloat(t, header, row, "imu_ay_g")))
	putFloat32(frame, 28, float32(csvFloat(t, header, row, "imu_az_g")))
	putFloat32(frame, 32, float32(csvFloat(t, header, row, "imu_gx_dps")))
	putFloat32(frame, 36, float32(csvFloat(t, header, row, "imu_gy_dps")))
	putFloat32(frame, 40, float32(csvFloat(t, header, row, "imu_gz_dps")))
	putFloat32(frame, 44, float32(csvFloat(t, header, row, "imu_temp1_c")))
	putFloat32(frame, 48, float32(csvFloat(t, header, row, "imu_temp2_c")))
	binary.LittleEndian.PutUint32(frame[52:56], uint32(csvUint(t, header, row, "imu_error_count", 32)))
	putFloat32(frame, 56, float32(csvFloat(t, header, row, "adxl_ax_g")))
	putFloat32(frame, 60, float32(csvFloat(t, header, row, "adxl_ay_g")))
	putFloat32(frame, 64, float32(csvFloat(t, header, row, "adxl_az_g")))
	putFloat32(frame, 68, float32(csvFloat(t, header, row, "pressure_mbar")))
	putFloat32(frame, 72, float32(csvFloat(t, header, row, "temperature_c")))
	putFloat32(frame, 76, float32(csvFloat(t, header, row, "altitude_m")))
	binary.LittleEndian.PutUint16(frame[80:82], uint16(csvUint(t, header, row, "battery_mv", 16)))
	binary.LittleEndian.PutUint32(frame[82:86], uint32(csvUint(t, header, row, "gnss_itow_ms", 32)))
	putInt32(frame, 86, int32(csvInt(t, header, row, "gnss_lon_deg_e7", 32)))
	putInt32(frame, 90, int32(csvInt(t, header, row, "gnss_lat_deg_e7", 32)))
	putInt32(frame, 94, int32(csvInt(t, header, row, "gnss_height_mm", 32)))
	putInt32(frame, 98, int32(csvInt(t, header, row, "gnss_hmsl_mm", 32)))
	putInt32(frame, 102, int32(csvInt(t, header, row, "gnss_veln_mm_s", 32)))
	putInt32(frame, 106, int32(csvInt(t, header, row, "gnss_vele_mm_s", 32)))
	putInt32(frame, 110, int32(csvInt(t, header, row, "gnss_veld_mm_s", 32)))
	putInt32(frame, 114, int32(csvInt(t, header, row, "gnss_gspeed_mm_s", 32)))
	binary.LittleEndian.PutUint32(frame[118:122], uint32(csvUint(t, header, row, "gnss_hacc_mm", 32)))
	binary.LittleEndian.PutUint32(frame[122:126], uint32(csvUint(t, header, row, "gnss_vacc_mm", 32)))
	binary.LittleEndian.PutUint32(frame[126:130], uint32(csvUint(t, header, row, "gnss_sacc_mm_s", 32)))
	frame[130] = byte(csvUint(t, header, row, "gnss_fixtype", 8))
	frame[131] = byte(csvUint(t, header, row, "gnss_numsv", 8))
	frame[132] = byte(csvUint(t, header, row, "gnss_flags", 8))
	frame[133] = byte(csvUint(t, header, row, "freshness", 8))
	setCRC16(frame)
	return frame
}

func csvHeader(columns []string) map[string]int {
	header := make(map[string]int, len(columns))
	for index, column := range columns {
		header[column] = index
	}
	return header
}

func csvValue(t *testing.T, header map[string]int, row []string, column string) string {
	t.Helper()
	index, ok := header[column]
	if !ok {
		t.Fatalf("CSV column %q is missing", column)
	}
	if index >= len(row) {
		t.Fatalf("CSV row has %d columns, want column %q at index %d", len(row), column, index)
	}
	return strings.TrimSpace(row[index])
}

func csvUint(t *testing.T, header map[string]int, row []string, column string, bitSize int) uint64 {
	t.Helper()
	value := csvValue(t, header, row, column)
	base := 10
	if strings.HasPrefix(value, "0x") || strings.HasPrefix(value, "0X") {
		base = 16
		value = value[2:]
	}
	parsed, err := strconv.ParseUint(value, base, bitSize)
	if err != nil {
		t.Fatalf("parse CSV uint column %q value %q: %v", column, value, err)
	}
	return parsed
}

func csvInt(t *testing.T, header map[string]int, row []string, column string, bitSize int) int64 {
	t.Helper()
	value := csvValue(t, header, row, column)
	parsed, err := strconv.ParseInt(value, 10, bitSize)
	if err != nil {
		t.Fatalf("parse CSV int column %q value %q: %v", column, value, err)
	}
	return parsed
}

func csvFloat(t *testing.T, header map[string]int, row []string, column string) float64 {
	t.Helper()
	value := csvValue(t, header, row, column)
	parsed, err := strconv.ParseFloat(value, 32)
	if err != nil {
		t.Fatalf("parse CSV float column %q value %q: %v", column, value, err)
	}
	return parsed
}

func setCRC16(frame []byte) {
	binary.LittleEndian.PutUint16(frame[telemetryCRCOffset:TelemetryPayloadBytes], CRC16CCITTFalse(frame[:telemetryCRCOffset]))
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
