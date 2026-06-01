package csvreplay

import (
	"context"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"kranz/communication-module-safe/internal/model"
	"kranz/communication-module-safe/internal/protocol"
	"kranz/communication-module-safe/internal/serialio"
)

const (
	StatusRunning            = "running"
	StatusCompleted          = "completed"
	ConnectionStatusComplete = "CSV_REPLAY_COMPLETE"
)

type Frame struct {
	Payload  []byte
	RawFrame string
	Row      int
}

func Load(path string) ([]Frame, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open CSV replay file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	headerRow, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}
	header := csvHeader(headerRow)
	if err := requireColumns(header); err != nil {
		return nil, err
	}

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV rows: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("CSV replay file must contain at least one sample")
	}

	frames := make([]Frame, 0, len(records))
	for index, row := range records {
		rowNumber := index + 2
		payload, err := payloadFromRow(header, row)
		if err != nil {
			return nil, fmt.Errorf("CSV row %d: %w", rowNumber, err)
		}
		if _, err := protocol.ParseTelemetryFrame(payload, time.Unix(0, 0).UTC()); err != nil {
			return nil, fmt.Errorf("CSV row %d: %w", rowNumber, err)
		}

		rawFrame := make([]byte, 0, len(protocol.TelemetryHeader)+len(payload))
		rawFrame = append(rawFrame, protocol.TelemetryHeader...)
		rawFrame = append(rawFrame, payload...)
		frames = append(frames, Frame{
			Payload:  payload,
			RawFrame: serialio.FormatBytes(rawFrame),
			Row:      rowNumber,
		})
	}
	return frames, nil
}

func (frame Frame) Telemetry(receivedAt time.Time) (model.Telemetry, error) {
	return protocol.ParseTelemetryFrame(frame.Payload, receivedAt)
}

func Interval(rateHz float64) (time.Duration, error) {
	if rateHz <= 0 {
		return 0, fmt.Errorf("CSV replay rate must be positive")
	}
	return time.Duration(float64(time.Second) / rateHz), nil
}

func Run(ctx context.Context, frames []Frame, rateHz float64, onFrame func(Frame, time.Time) error) error {
	if len(frames) == 0 {
		return fmt.Errorf("CSV replay requires at least one frame")
	}
	interval, err := Interval(rateHz)
	if err != nil {
		return err
	}

	for index, frame := range frames {
		select {
		case <-ctx.Done():
			return context.Canceled
		default:
		}

		if err := onFrame(frame, time.Now().UTC()); err != nil {
			return err
		}
		if index == len(frames)-1 {
			return nil
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return context.Canceled
		case <-timer.C:
		}
	}
	return nil
}

func payloadFromRow(header map[string]int, row []string) ([]byte, error) {
	frame := make([]byte, protocol.TelemetryPayloadBytes)

	timestampUS, err := csvUint(header, row, "timestamp_us", 64)
	if err != nil {
		return nil, err
	}
	imuTimestampUS := timestampUS
	if hasColumn(header, "imu_timestamp_us") {
		imuTimestampUS, err = csvUint(header, row, "imu_timestamp_us", 64)
		if err != nil {
			return nil, err
		}
	}

	binary.LittleEndian.PutUint64(frame[0:8], timestampUS)
	if err := putUint32(frame, 8, header, row, "frame_number"); err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint64(frame[12:20], imuTimestampUS)

	floatFields := []struct {
		offset int
		column string
	}{
		{20, "imu_ax_g"},
		{24, "imu_ay_g"},
		{28, "imu_az_g"},
		{32, "imu_gx_dps"},
		{36, "imu_gy_dps"},
		{40, "imu_gz_dps"},
		{44, "imu_temp1_c"},
		{48, "imu_temp2_c"},
		{56, "adxl_ax_g"},
		{60, "adxl_ay_g"},
		{64, "adxl_az_g"},
		{68, "pressure_mbar"},
		{72, "temperature_c"},
		{76, "altitude_m"},
	}
	for _, field := range floatFields {
		if err := putFloat32(frame, field.offset, header, row, field.column); err != nil {
			return nil, err
		}
	}

	if err := putUint32(frame, 52, header, row, "imu_error_count"); err != nil {
		return nil, err
	}
	batteryMV, err := csvUint(header, row, "battery_mv", 16)
	if err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint16(frame[80:82], uint16(batteryMV))
	if err := putUint32(frame, 82, header, row, "gnss_itow_ms"); err != nil {
		return nil, err
	}

	intFields := []struct {
		offset int
		column string
	}{
		{86, "gnss_lon_deg_e7"},
		{90, "gnss_lat_deg_e7"},
		{94, "gnss_height_mm"},
		{98, "gnss_hmsl_mm"},
		{102, "gnss_veln_mm_s"},
		{106, "gnss_vele_mm_s"},
		{110, "gnss_veld_mm_s"},
		{114, "gnss_gspeed_mm_s"},
	}
	for _, field := range intFields {
		if err := putInt32(frame, field.offset, header, row, field.column); err != nil {
			return nil, err
		}
	}

	uintFields := []struct {
		offset int
		column string
	}{
		{118, "gnss_hacc_mm"},
		{122, "gnss_vacc_mm"},
		{126, "gnss_sacc_mm_s"},
	}
	for _, field := range uintFields {
		if err := putUint32(frame, field.offset, header, row, field.column); err != nil {
			return nil, err
		}
	}

	if err := putByte(frame, 130, header, row, "gnss_fixtype"); err != nil {
		return nil, err
	}
	if err := putByte(frame, 131, header, row, "gnss_numsv"); err != nil {
		return nil, err
	}
	if err := putByte(frame, 132, header, row, "gnss_flags"); err != nil {
		return nil, err
	}
	if err := putByte(frame, 133, header, row, "freshness"); err != nil {
		return nil, err
	}

	binary.LittleEndian.PutUint16(frame[134:136], protocol.CRC16CCITTFalse(frame[:134]))
	return frame, nil
}

func requireColumns(header map[string]int) error {
	required := []string{
		"frame_number",
		"timestamp_us",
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
		"freshness",
	}
	for _, column := range required {
		if !hasColumn(header, column) {
			return fmt.Errorf("CSV column %q is required", column)
		}
	}
	return nil
}

func putFloat32(frame []byte, offset int, header map[string]int, row []string, column string) error {
	value, err := csvFloat(header, row, column)
	if err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(frame[offset:offset+4], math.Float32bits(float32(value)))
	return nil
}

func putUint32(frame []byte, offset int, header map[string]int, row []string, column string) error {
	value, err := csvUint(header, row, column, 32)
	if err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(frame[offset:offset+4], uint32(value))
	return nil
}

func putInt32(frame []byte, offset int, header map[string]int, row []string, column string) error {
	value, err := csvInt(header, row, column, 32)
	if err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(frame[offset:offset+4], uint32(int32(value)))
	return nil
}

func putByte(frame []byte, offset int, header map[string]int, row []string, column string) error {
	value, err := csvUint(header, row, column, 8)
	if err != nil {
		return err
	}
	frame[offset] = byte(value)
	return nil
}

func csvHeader(columns []string) map[string]int {
	header := make(map[string]int, len(columns))
	for index, column := range columns {
		header[strings.TrimSpace(column)] = index
	}
	return header
}

func hasColumn(header map[string]int, column string) bool {
	_, ok := header[column]
	return ok
}

func csvValue(header map[string]int, row []string, column string) (string, error) {
	index, ok := header[column]
	if !ok {
		return "", fmt.Errorf("CSV column %q is required", column)
	}
	if index >= len(row) {
		return "", fmt.Errorf("CSV column %q is missing from row", column)
	}
	value := strings.TrimSpace(row[index])
	if value == "" {
		return "", fmt.Errorf("CSV column %q is empty", column)
	}
	return value, nil
}

func csvUint(header map[string]int, row []string, column string, bitSize int) (uint64, error) {
	value, err := csvValue(header, row, column)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseUint(value, 0, bitSize)
	if err != nil {
		return 0, fmt.Errorf("parse CSV uint column %q value %q: %w", column, value, err)
	}
	return parsed, nil
}

func csvInt(header map[string]int, row []string, column string, bitSize int) (int64, error) {
	value, err := csvValue(header, row, column)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseInt(value, 10, bitSize)
	if err != nil {
		return 0, fmt.Errorf("parse CSV int column %q value %q: %w", column, value, err)
	}
	return parsed, nil
}

func csvFloat(header map[string]int, row []string, column string) (float64, error) {
	value, err := csvValue(header, row, column)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseFloat(value, 32)
	if err != nil {
		return 0, fmt.Errorf("parse CSV float column %q value %q: %w", column, value, err)
	}
	return parsed, nil
}
