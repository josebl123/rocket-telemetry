package csvreplay

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLoadParsesLogCSVFormat(t *testing.T) {
	path := writeCSVFixture(t, fixtureHeader(false), fixtureRow("0", "6362839", "-346037220", "3", "0x07"))

	frames, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if len(frames) != 1 {
		t.Fatalf("len(frames) = %d, want 1", len(frames))
	}

	receivedAt := time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)
	telemetry, err := frames[0].Telemetry(receivedAt)
	if err != nil {
		t.Fatalf("Telemetry() returned error: %v", err)
	}
	if telemetry.ReceivedAt != receivedAt {
		t.Fatalf("ReceivedAt = %v, want %v", telemetry.ReceivedAt, receivedAt)
	}
	if telemetry.TimestampUS != 6_362_839 || telemetry.IMUTimestampUS != 6_362_839 {
		t.Fatalf("timestamps = %d/%d, want fallback timestamp", telemetry.TimestampUS, telemetry.IMUTimestampUS)
	}
	if telemetry.FrameNumber != 0 || telemetry.PacketNumber != 0 {
		t.Fatalf("frame numbers = %d/%d, want 0/0", telemetry.FrameNumber, telemetry.PacketNumber)
	}
	if telemetry.GNSSLatitude != -34.603722 || telemetry.GNSSLongitude != -58.3815923 {
		t.Fatalf("GNSS = %.7f/%.7f, want -34.6037220/-58.3815923", telemetry.GNSSLatitude, telemetry.GNSSLongitude)
	}
	if telemetry.BatteryMV != 7400 || telemetry.Freshness != 7 || telemetry.ConnectionStatus != "OK" {
		t.Fatalf("battery/freshness/status = %d/%d/%s, want 7400/7/OK", telemetry.BatteryMV, telemetry.Freshness, telemetry.ConnectionStatus)
	}
}

func TestLoadCSVReplayFixtureFromEnv(t *testing.T) {
	path := os.Getenv("CSV_REPLAY_LOG_CSV")
	if path == "" {
		t.Skip("set CSV_REPLAY_LOG_CSV to validate a decoded telemetry CSV replay fixture")
	}

	frames, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if len(frames) < 1000 {
		t.Fatalf("len(frames) = %d, want at least 1000", len(frames))
	}

	first, err := frames[0].Telemetry(time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("first Telemetry() returned error: %v", err)
	}
	last, err := frames[len(frames)-1].Telemetry(time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("last Telemetry() returned error: %v", err)
	}
	if first.FrameNumber != 0 || last.FrameNumber <= first.FrameNumber {
		t.Fatalf("frame sequence = %d..%d, want increasing frames from 0", first.FrameNumber, last.FrameNumber)
	}
}

func TestLoadUsesIMUTimestampUS(t *testing.T) {
	path := writeCSVFixture(t, fixtureHeader(true), fixtureRowWithIMUTimestamp("1", "6362839", "6362000", "-346037220", "3", "0x07"))

	frames, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	telemetry, err := frames[0].Telemetry(time.Now().UTC())
	if err != nil {
		t.Fatalf("Telemetry() returned error: %v", err)
	}
	if telemetry.IMUTimestampUS != 6_362_000 {
		t.Fatalf("IMUTimestampUS = %d, want 6362000", telemetry.IMUTimestampUS)
	}
}

func TestLoadRejectsMissingColumn(t *testing.T) {
	header := strings.Replace(fixtureHeader(false), ",freshness", "", 1)
	row := strings.Replace(fixtureRow("0", "6362839", "-346037220", "3", "0x07"), ",0x07", "", 1)
	path := writeCSVFixture(t, header, row)

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "freshness") {
		t.Fatalf("Load() error = %v, want missing freshness", err)
	}
}

func TestLoadRejectsInvalidValue(t *testing.T) {
	path := writeCSVFixture(t, fixtureHeader(false), fixtureRow("0", "6362839", "-346037220", "9", "0x07"))

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "gnss.fixType") {
		t.Fatalf("Load() error = %v, want invalid fix type", err)
	}
}

func TestLoadRejectsInvalidLatitude(t *testing.T) {
	path := writeCSVFixture(t, fixtureHeader(false), fixtureRow("0", "6362839", "910000000", "3", "0x07"))

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "gnss latitude out of range") {
		t.Fatalf("Load() error = %v, want invalid latitude", err)
	}
}

func TestInterval(t *testing.T) {
	interval, err := Interval(100)
	if err != nil {
		t.Fatalf("Interval() returned error: %v", err)
	}
	if interval != 10*time.Millisecond {
		t.Fatalf("Interval(100) = %v, want 10ms", interval)
	}
	if _, err := Interval(0); err == nil {
		t.Fatalf("Interval(0) expected error")
	}
}

func TestRunPublishesInOrder(t *testing.T) {
	path := writeCSVFixture(
		t,
		fixtureHeader(false),
		fixtureRow("0", "6362839", "-346037220", "3", "0x07"),
		fixtureRow("1", "6372839", "-346037220", "3", "0x07"),
	)
	frames, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	start := time.Now()
	var rows []int
	err = Run(context.Background(), frames, 200, func(frame Frame, receivedAt time.Time) error {
		rows = append(rows, frame.Row)
		return nil
	})
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}
	if len(rows) != 2 || rows[0] != 2 || rows[1] != 3 {
		t.Fatalf("rows = %v, want [2 3]", rows)
	}
	if elapsed := time.Since(start); elapsed < 3*time.Millisecond {
		t.Fatalf("Run() elapsed = %v, want a paced replay", elapsed)
	}
}

func writeCSVFixture(t *testing.T, header string, rows ...string) string {
	t.Helper()

	path := t.TempDir() + "/telemetry.csv"
	content := header + "\n" + strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func fixtureHeader(withIMUTimestamp bool) string {
	columns := []string{
		"sync_word",
		"frame_number",
		"timestamp_us",
	}
	if withIMUTimestamp {
		columns = append(columns, "imu_timestamp_us")
	}
	columns = append(columns,
		"imu_ax_g",
		"imu_ay_g",
		"imu_az_g",
		"imu_gx_dps",
		"imu_gy_dps",
		"imu_gz_dps",
		"imu_temp1_c",
		"imu_temp2_c",
		"imu_error_count",
		"adxl_ax_g",
		"adxl_ay_g",
		"adxl_az_g",
		"pressure_mbar",
		"temperature_c",
		"altitude_m",
		"battery_mv",
		"gnss_itow_ms",
		"gnss_lon_deg_e7",
		"gnss_lat_deg_e7",
		"gnss_height_mm",
		"gnss_hmsl_mm",
		"gnss_veln_mm_s",
		"gnss_vele_mm_s",
		"gnss_veld_mm_s",
		"gnss_gspeed_mm_s",
		"gnss_hacc_mm",
		"gnss_vacc_mm",
		"gnss_sacc_mm_s",
		"gnss_fixtype",
		"gnss_numsv",
		"gnss_flags",
		"gnss_reserved",
		"freshness",
		"crc16",
	)
	return strings.Join(columns, ",")
}

func fixtureRow(frameNumber string, timestampUS string, latDegE7 string, fixType string, freshness string) string {
	return strings.Join([]string{
		"0xA55A",
		frameNumber,
		timestampUS,
		"-0.071800",
		"-0.996531",
		"0.014456",
		"0.286300",
		"-2.078600",
		"-0.861900",
		"28.750000",
		"115.949997",
		"0",
		"-0.070244",
		"-0.122927",
		"-0.960976",
		"1017.679993",
		"23.670000",
		"0.179675",
		"7400",
		"0",
		"-583815923",
		latDegE7,
		"25000",
		"25000",
		"0",
		"0",
		"0",
		"0",
		"999999",
		"999999",
		"999999",
		fixType,
		"0",
		"0x00",
		"0",
		freshness,
		"0x4A52",
	}, ",")
}

func fixtureRowWithIMUTimestamp(frameNumber string, timestampUS string, imuTimestampUS string, latDegE7 string, fixType string, freshness string) string {
	parts := strings.Split(fixtureRow(frameNumber, timestampUS, latDegE7, fixType, freshness), ",")
	parts = append(parts[:3], append([]string{imuTimestampUS}, parts[3:]...)...)
	return strings.Join(parts, ",")
}
