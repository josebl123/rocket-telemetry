package serialio

import (
	"context"
	"io"
	"testing"
	"time"
)

type fakePort struct {
	readData  []byte
	writeData []byte
}

func (port *fakePort) Read(buf []byte) (int, error) {
	if len(port.readData) == 0 {
		return 0, nil
	}
	n := copy(buf, port.readData)
	port.readData = port.readData[n:]
	return n, nil
}

func (port *fakePort) Write(buf []byte) (int, error) {
	port.writeData = append(port.writeData, buf...)
	return len(buf), nil
}

func (port *fakePort) Close() error {
	return nil
}

func (port *fakePort) SetReadTimeout(time.Duration) error {
	return nil
}

func TestReadBinaryFrameLoopFindsHeaderAndPayload(t *testing.T) {
	header := []byte{0x5A, 0xA5}
	payload := []byte{0x01, 0x02, 0x03, 0x04}
	port := &fakePort{readData: append([]byte{0x99, 0x00, 0x5A}, append([]byte{0xA5}, payload...)...)}
	device := NewDevice(port, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var gotPayload []byte
	var gotRaw []byte
	err := device.ReadBinaryFrameLoop(ctx, header, len(payload), func(frame []byte, rawFrame []byte, receivedAt time.Time) {
		gotPayload = append([]byte(nil), frame...)
		gotRaw = append([]byte(nil), rawFrame...)
		cancel()
	})
	if err != nil && err != context.Canceled {
		t.Fatalf("ReadBinaryFrameLoop() returned error: %v", err)
	}
	if string(gotPayload) != string(payload) {
		t.Fatalf("payload = % X, want % X", gotPayload, payload)
	}
	if string(gotRaw) != string(append(header, payload...)) {
		t.Fatalf("raw frame = % X, want % X", gotRaw, append(header, payload...))
	}
}

func TestFormatBytes(t *testing.T) {
	got := FormatBytes([]byte{0x5A, 0xA5, 0x00, 0xFF})
	want := "5A A5 00 FF"
	if got != want {
		t.Fatalf("FormatBytes() = %q, want %q", got, want)
	}
}

func TestWriteCommandWritesBytes(t *testing.T) {
	port := &fakePort{}
	device := NewDevice(port, nil, nil)

	if err := device.WriteCommand([]byte("CMD|")); err != nil {
		t.Fatalf("WriteCommand() returned error: %v", err)
	}
	if string(port.writeData) != "CMD|" {
		t.Fatalf("writeData = %q, want CMD|", string(port.writeData))
	}
}

var _ Port = (*fakePort)(nil)
var _ io.ReadWriteCloser = (*fakePort)(nil)
