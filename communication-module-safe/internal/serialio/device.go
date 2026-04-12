package serialio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	serialpkg "go.bug.st/serial"
)

type Port interface {
	io.ReadWriteCloser
	SetReadTimeout(timeout time.Duration) error
}

type Device struct {
	port      Port
	logger    *log.Logger
	portMu    sync.Mutex
	rawLogMu  sync.Mutex
	rawLogger io.Writer
}

func Open(portName string, baudRate int, readTimeout time.Duration) (Port, error) {
	mode := &serialpkg.Mode{
		BaudRate: baudRate,
		Parity:   serialpkg.NoParity,
		DataBits: 8,
		StopBits: serialpkg.OneStopBit,
	}

	port, err := serialpkg.Open(portName, mode)
	if err != nil {
		return nil, err
	}
	if err := port.SetReadTimeout(readTimeout); err != nil {
		_ = port.Close()
		return nil, err
	}
	return port, nil
}

func NewDevice(port Port, logger *log.Logger, rawLogger io.Writer) *Device {
	return &Device{
		port:      port,
		logger:    logger,
		rawLogger: rawLogger,
	}
}

func (device *Device) ReadLoop(ctx context.Context, maxFrameBytes int, onFrame func(frame string, receivedAt time.Time)) error {
	if maxFrameBytes < 1 {
		maxFrameBytes = 256
	}

	buf := make([]byte, 0, maxFrameBytes)
	one := make([]byte, 1)

	for {
		select {
		case <-ctx.Done():
			return context.Canceled
		default:
		}

		device.portMu.Lock()
		n, err := device.port.Read(one)
		device.portMu.Unlock()
		if err != nil {
			if errors.Is(err, io.EOF) {
				continue
			}
			return err
		}
		if n == 0 {
			continue
		}

		b := one[0]
		switch b {
		case 0, '\r':
			continue
		case '\n':
			if len(buf) == 0 {
				continue
			}
			frame := string(buf)
			receivedAt := time.Now().UTC()
			device.logRaw("RX", frame, receivedAt)
			onFrame(frame, receivedAt)
			buf = buf[:0]
		default:
			if len(buf) >= maxFrameBytes {
				device.logger.Printf("dropping oversized frame with %d bytes", len(buf))
				buf = buf[:0]
				continue
			}
			buf = append(buf, b)
		}
	}
}

func (device *Device) WriteCommand(payload []byte) error {
	device.portMu.Lock()
	defer device.portMu.Unlock()

	written, err := device.port.Write(payload)
	if err != nil {
		return err
	}
	if written != len(payload) {
		return io.ErrShortWrite
	}
	device.logRaw("TX", string(payload), time.Now().UTC())
	return nil
}

func (device *Device) logRaw(direction string, payload string, at time.Time) {
	if device.rawLogger == nil {
		return
	}
	device.rawLogMu.Lock()
	defer device.rawLogMu.Unlock()
	_, _ = fmt.Fprintf(device.rawLogger, "%s %s %s\n", at.Format(time.RFC3339Nano), direction, payload)
}
