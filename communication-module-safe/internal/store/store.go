package store

import (
	"fmt"
	"sync"
	"time"

	"kranz/communication-module-safe/internal/model"
)

type Store struct {
	mu sync.RWMutex

	latestTelemetry       model.Telemetry
	hasLatestTelemetry    bool
	lastRawTelemetryAt    time.Time
	lastValidTelemetryAt  time.Time
	lastRawFrame          string
	lastParseError        string
	lastTransportError    string
	lastCommand           string
	lastCommandAt         time.Time
	lastStaleBroadcastFor int64
	csvReplayStatus       string
}

func New() *Store {
	return &Store{}
}

func (store *Store) UpdateTelemetry(telemetry model.Telemetry, rawFrame string, receivedAt time.Time) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.latestTelemetry = telemetry
	store.hasLatestTelemetry = true
	store.lastRawTelemetryAt = receivedAt
	store.lastValidTelemetryAt = receivedAt
	store.lastRawFrame = rawFrame
	store.lastParseError = ""
	store.lastStaleBroadcastFor = 0
}

func (store *Store) RecordRawFrame(rawFrame string, receivedAt time.Time) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.lastRawFrame = rawFrame
	store.lastRawTelemetryAt = receivedAt
}

func (store *Store) RecordParseError(rawFrame string, receivedAt time.Time, err error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.lastRawFrame = rawFrame
	store.lastRawTelemetryAt = receivedAt
	store.lastParseError = err.Error()
}

func (store *Store) RecordTransportError(err error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.lastTransportError = err.Error()
}

func (store *Store) RecordCommand(command string, sentAt time.Time) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.lastCommand = command
	store.lastCommandAt = sentAt
}

func (store *Store) SetCSVReplayStatus(status string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.csvReplayStatus = status
}

func (store *Store) CSVReplayStatus() string {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.csvReplayStatus
}

func (store *Store) Latest() (model.Telemetry, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.latestTelemetry, store.hasLatestTelemetry
}

func (store *Store) StaleTelemetry(now time.Time, staleAfter time.Duration) (model.Telemetry, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if !store.hasLatestTelemetry || store.lastValidTelemetryAt.IsZero() {
		return model.Telemetry{}, false
	}

	age := now.Sub(store.lastValidTelemetryAt)
	if age < staleAfter {
		store.lastStaleBroadcastFor = 0
		return model.Telemetry{}, false
	}

	roundedSeconds := int64(age.Seconds())
	if roundedSeconds == store.lastStaleBroadcastFor {
		return model.Telemetry{}, false
	}
	store.lastStaleBroadcastFor = roundedSeconds

	telemetry := store.latestTelemetry
	telemetry.ConnectionStatus = fmt.Sprintf("STALE: last telemetry %.1fs ago", age.Seconds())
	return telemetry, true
}

func (store *Store) Health(now time.Time, staleAfter time.Duration, subscribers int) model.HealthReport {
	store.mu.RLock()
	defer store.mu.RUnlock()

	report := model.HealthReport{
		LatestStatusAvailable: store.hasLatestTelemetry,
		LastRawFrame:          store.lastRawFrame,
		LastParseError:        store.lastParseError,
		LastTransportError:    store.lastTransportError,
		LastCommand:           store.lastCommand,
		CSVReplayStatus:       store.csvReplayStatus,
		Subscribers:           subscribers,
	}

	if !store.lastRawTelemetryAt.IsZero() {
		lastTelemetryAt := store.lastRawTelemetryAt
		report.LastTelemetryAt = &lastTelemetryAt
		report.TelemetryAgeSeconds = now.Sub(store.lastRawTelemetryAt).Seconds()
	}
	if !store.lastCommandAt.IsZero() {
		lastCommandAt := store.lastCommandAt
		report.LastCommandAt = &lastCommandAt
	}

	switch {
	case !store.hasLatestTelemetry && store.lastParseError != "":
		report.Status = "degraded"
	case !store.hasLatestTelemetry:
		report.Status = "starting"
	case !store.lastValidTelemetryAt.IsZero() && now.Sub(store.lastValidTelemetryAt) >= staleAfter:
		report.Status = "degraded"
	case store.lastParseError != "" || store.lastTransportError != "":
		report.Status = "degraded"
	default:
		report.Status = "ok"
	}

	return report
}
