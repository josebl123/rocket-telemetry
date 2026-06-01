package main

import (
	"context"
	"encoding/binary"
	"io"
	"log"
	"math"
	"testing"

	"kranz/communication-module-safe/internal/config"
	"kranz/communication-module-safe/internal/csvreplay"
	"kranz/communication-module-safe/internal/model"
	"kranz/communication-module-safe/internal/protocol"
	"kranz/communication-module-safe/internal/pubsub"
	"kranz/communication-module-safe/internal/store"
)

func TestRunCSVReplayLoopMarksComplete(t *testing.T) {
	statusStore := store.New()
	hub := pubsub.New[model.Telemetry](4)
	frame := csvreplay.Frame{
		Payload:  testTelemetryPayload(),
		RawFrame: "CSV test row",
		Row:      2,
	}

	runCSVReplayLoop(
		context.Background(),
		config.Config{
			TelemetrySource:    config.TelemetrySourceCSV,
			TelemetryCSVRateHz: 100,
		},
		[]csvreplay.Frame{frame},
		nil,
		statusStore,
		hub,
		log.New(io.Discard, "", 0),
	)

	if got := statusStore.CSVReplayStatus(); got != csvreplay.StatusCompleted {
		t.Fatalf("CSVReplayStatus = %q, want %q", got, csvreplay.StatusCompleted)
	}
	latest, ok := statusStore.Latest()
	if !ok {
		t.Fatalf("Latest() = false, want completed telemetry")
	}
	if latest.ConnectionStatus != csvreplay.ConnectionStatusComplete {
		t.Fatalf("ConnectionStatus = %q, want %q", latest.ConnectionStatus, csvreplay.ConnectionStatusComplete)
	}
}

func testTelemetryPayload() []byte {
	frame := make([]byte, protocol.TelemetryPayloadBytes)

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
	binary.LittleEndian.PutUint16(frame[134:136], protocol.CRC16CCITTFalse(frame[:134]))
	return frame
}

func putFloat32(frame []byte, offset int, value float32) {
	binary.LittleEndian.PutUint32(frame[offset:offset+4], math.Float32bits(value))
}

func putInt32(frame []byte, offset int, value int32) {
	binary.LittleEndian.PutUint32(frame[offset:offset+4], uint32(value))
}
