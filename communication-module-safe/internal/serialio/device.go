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

func (device *Device) ReadBinaryFrameLoop(
	ctx context.Context,
	header []byte,
	payloadBytes int,
	onFrame func(payload []byte, rawFrame []byte, receivedAt time.Time),
) error {
	if len(header) == 0 {
		return fmt.Errorf("binary frame header is required")
	}
	if payloadBytes < 1 {
		return fmt.Errorf("payloadBytes must be positive")
	}

	matched := 0
	one := make([]byte, 1)

	for {
		select {
		case <-ctx.Done():
			return context.Canceled
		default:
		}

		n, err := device.read(one)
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
		if b == header[matched] {
			matched++
			if matched < len(header) {
				continue
			}

			payload := make([]byte, payloadBytes)
			if err := device.readFull(ctx, payload); err != nil {
				return err
			}

			rawFrame := make([]byte, 0, len(header)+len(payload))
			rawFrame = append(rawFrame, header...)
			rawFrame = append(rawFrame, payload...)
			receivedAt := time.Now().UTC()
			device.logRawBytes("RX", rawFrame, receivedAt)
			onFrame(payload, rawFrame, receivedAt)
			matched = 0
			continue
		}

		if b == header[0] {
			matched = 1
		} else {
			matched = 0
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
	device.logRawBytes("TX", payload, time.Now().UTC())
	return nil
}

func (device *Device) read(buf []byte) (int, error) {
	device.portMu.Lock()
	defer device.portMu.Unlock()
	return device.port.Read(buf)
}

func (device *Device) readFull(ctx context.Context, buf []byte) error {
	offset := 0
	for offset < len(buf) {
		select {
		case <-ctx.Done():
			return context.Canceled
		default:
		}

		n, err := device.read(buf[offset:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				continue
			}
			return err
		}
		if n == 0 {
			continue
		}
		offset += n
	}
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

func (device *Device) logRawBytes(direction string, payload []byte, at time.Time) {
	device.logRaw(direction, FormatBytes(payload), at)
}

func FormatBytes(payload []byte) string {
	if len(payload) == 0 {
		return ""
	}

	out := make([]byte, 0, len(payload)*3-1)
	const hex = "0123456789ABCDEF"
	for i, b := range payload {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, hex[b>>4], hex[b&0x0F])
	}
	return string(out)
}
