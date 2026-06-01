package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"kranz/communication-module-safe/internal/config"
	"kranz/communication-module-safe/internal/csvreplay"
	"kranz/communication-module-safe/internal/httpapi"
	"kranz/communication-module-safe/internal/model"
	"kranz/communication-module-safe/internal/protocol"
	"kranz/communication-module-safe/internal/pubsub"
	"kranz/communication-module-safe/internal/serialio"
	"kranz/communication-module-safe/internal/store"
	"kranz/communication-module-safe/internal/tracker"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	logger := log.New(os.Stdout, "[communication-module-safe] ", log.LstdFlags|log.Lmicroseconds)

	var csvFrames []csvreplay.Frame
	if cfg.TelemetrySource == config.TelemetrySourceCSV {
		csvFrames, err = csvreplay.Load(cfg.TelemetryCSVPath)
		if err != nil {
			logger.Fatalf("failed to load CSV replay file %q: %v", cfg.TelemetryCSVPath, err)
		}
		logger.Printf("loaded %d CSV replay frames from %s at %.3f Hz", len(csvFrames), cfg.TelemetryCSVPath, cfg.TelemetryCSVRateHz)
	}

	rawLogWriter, rawLogCloser, err := openRawLog(cfg.RawLogDir)
	if err != nil {
		logger.Printf("raw logging disabled: %v", err)
	}
	if rawLogCloser != nil {
		defer rawLogCloser.Close()
	}

	var device *serialio.Device
	var port serialio.Port
	if cfg.TelemetrySource == config.TelemetrySourceSerial {
		port, err = serialio.Open(cfg.SerialPort, cfg.SerialBaud, cfg.SerialReadTimeout)
		if err != nil {
			logger.Fatalf("failed to open serial port %q: %v", cfg.SerialPort, err)
		}
		defer port.Close()
		device = serialio.NewDevice(port, logger, rawLogWriter)
	}

	var trackerDevice *serialio.Device
	var trackerPort serialio.Port
	if cfg.TrackerSerialPort != "" {
		trackerPort, err = serialio.Open(cfg.TrackerSerialPort, cfg.TrackerSerialBaud, cfg.SerialReadTimeout)
		if err != nil {
			logger.Fatalf("failed to open tracker serial port %q: %v", cfg.TrackerSerialPort, err)
		}
		defer trackerPort.Close()
		logger.Printf("tracker forwarding enabled on %s at %d baud", cfg.TrackerSerialPort, cfg.TrackerSerialBaud)
	}
	if trackerPort != nil {
		trackerDevice = serialio.NewDevice(trackerPort, logger, rawLogWriter)
	}
	statusStore := store.New()
	hub := pubsub.New[model.Telemetry](8)
	server := httpapi.New(cfg, hub, statusStore, device, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.TelemetrySource == config.TelemetrySourceSerial {
		go runSerialLoop(ctx, cfg, device, trackerDevice, statusStore, hub, logger)
		go runTelemetryStaleLoop(ctx, cfg, statusStore, hub)
	} else {
		go runCSVReplayLoop(ctx, cfg, csvFrames, trackerDevice, statusStore, hub, logger)
	}

	go func() {
		logger.Printf("listening on %s", cfg.ListenAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Printf("http server stopped with error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Printf("shutdown requested")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("graceful shutdown error: %v", err)
	}
}

func runSerialLoop(
	ctx context.Context,
	cfg config.Config,
	device *serialio.Device,
	trackerDevice *serialio.Device,
	statusStore *store.Store,
	hub *pubsub.Hub[model.Telemetry],
	logger *log.Logger,
) {
	err := device.ReadBinaryFrameLoop(ctx, protocol.TelemetryHeader, protocol.TelemetryPayloadBytes, func(frame []byte, rawFrame []byte, receivedAt time.Time) {
		rawFrameHex := serialio.FormatBytes(rawFrame)
		statusStore.RecordRawFrame(rawFrameHex, receivedAt)

		telemetry, err := protocol.ParseTelemetryFrame(frame, receivedAt)
		if err != nil {
			statusStore.RecordParseError(rawFrameHex, receivedAt, err)
			logger.Printf("dropping malformed telemetry frame: %v", err)
			return
		}

		statusStore.UpdateTelemetry(telemetry, rawFrameHex, receivedAt)
		hub.Publish(telemetry)

		forwardTracker(cfg, trackerDevice, statusStore, telemetry, logger)
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		statusStore.RecordTransportError(err)
		logger.Printf("serial loop stopped: %v", err)
	}
}

func runCSVReplayLoop(
	ctx context.Context,
	cfg config.Config,
	frames []csvreplay.Frame,
	trackerDevice *serialio.Device,
	statusStore *store.Store,
	hub *pubsub.Hub[model.Telemetry],
	logger *log.Logger,
) {
	statusStore.SetCSVReplayStatus(csvreplay.StatusRunning)

	err := csvreplay.Run(ctx, frames, cfg.TelemetryCSVRateHz, func(frame csvreplay.Frame, receivedAt time.Time) error {
		telemetry, err := frame.Telemetry(receivedAt)
		if err != nil {
			statusStore.RecordParseError(frame.RawFrame, receivedAt, err)
			return fmt.Errorf("parse CSV replay row %d: %w", frame.Row, err)
		}

		telemetry.ConnectionStatus = "OK"
		statusStore.UpdateTelemetry(telemetry, frame.RawFrame, receivedAt)
		hub.Publish(telemetry)
		forwardTracker(cfg, trackerDevice, statusStore, telemetry, logger)
		return nil
	})
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			statusStore.RecordTransportError(err)
			logger.Printf("CSV replay stopped with error: %v", err)
		}
		return
	}

	statusStore.SetCSVReplayStatus(csvreplay.StatusCompleted)
	if latest, ok := statusStore.Latest(); ok {
		completedAt := time.Now().UTC()
		latest.ReceivedAt = completedAt
		latest.ConnectionStatus = csvreplay.ConnectionStatusComplete
		statusStore.UpdateTelemetry(latest, "CSV replay complete", completedAt)
		hub.Publish(latest)
	}
	logger.Printf("CSV replay completed after %d frames", len(frames))
}

func forwardTracker(
	cfg config.Config,
	trackerDevice *serialio.Device,
	statusStore *store.Store,
	telemetry model.Telemetry,
	logger *log.Logger,
) {
	if trackerDevice == nil {
		return
	}

	packet := tracker.FormatPositionPacket(
		tracker.AntennaPosition{
			X: cfg.TrackerAntennaX,
			Y: cfg.TrackerAntennaY,
			Z: cfg.TrackerAntennaZ,
		},
		telemetry,
	)
	if err := trackerDevice.WriteCommand(packet); err != nil {
		statusStore.RecordTransportError(fmt.Errorf("tracker serial write failed: %w", err))
		logger.Printf("tracker serial write failed: %v", err)
	}
}

func runTelemetryStaleLoop(
	ctx context.Context,
	cfg config.Config,
	statusStore *store.Store,
	hub *pubsub.Hub[model.Telemetry],
) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if staleTelemetry, ok := statusStore.StaleTelemetry(now, cfg.TelemetryStaleAfter); ok {
				hub.Publish(staleTelemetry)
			}
		}
	}
}

func openRawLog(dir string) (io.Writer, io.Closer, error) {
	if dir == "" {
		return nil, nil, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create raw log directory: %w", err)
	}

	fileName := filepath.Join(dir, time.Now().UTC().Format("20060102T150405Z")+"_serial.log")
	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("open raw log file: %w", err)
	}

	writer := bufio.NewWriter(file)
	return writer, writeCloser{
		flush: writer.Flush,
		file:  file,
	}, nil
}

type writeCloser struct {
	flush func() error
	file  *os.File
}

func (w writeCloser) Close() error {
	if w.flush != nil {
		if err := w.flush(); err != nil {
			_ = w.file.Close()
			return err
		}
	}
	return w.file.Close()
}
