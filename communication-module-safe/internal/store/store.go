package store

import (
	"fmt"
	"sync"
	"time"

	"kranz/communication-module-safe/internal/model"
)

type Store struct {
	mu sync.RWMutex

	latestStatus          model.SystemStatus
	hasLatestStatus       bool
	lastRawTelemetryAt    time.Time
	lastValidTelemetryAt  time.Time
	lastRawFrame          string
	lastParseError        string
	lastTransportError    string
	lastCommand           string
	lastCommandAt         time.Time
	lastStaleBroadcastFor int64
}

func New() *Store {
	return &Store{}
}

func (store *Store) UpdateStatus(status model.SystemStatus, rawFrame string, receivedAt time.Time) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.latestStatus = status
	store.hasLatestStatus = true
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

func (store *Store) Latest() (model.SystemStatus, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.latestStatus, store.hasLatestStatus
}

func (store *Store) StaleStatus(now time.Time, staleAfter time.Duration) (model.SystemStatus, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if !store.hasLatestStatus || store.lastValidTelemetryAt.IsZero() {
		return model.SystemStatus{}, false
	}

	age := now.Sub(store.lastValidTelemetryAt)
	if age < staleAfter {
		store.lastStaleBroadcastFor = 0
		return model.SystemStatus{}, false
	}

	roundedSeconds := int64(age.Seconds())
	if roundedSeconds == store.lastStaleBroadcastFor {
		return model.SystemStatus{}, false
	}
	store.lastStaleBroadcastFor = roundedSeconds

	status := store.latestStatus
	status.Launchpad.ConnectionStatus = fmt.Sprintf("STALE: last telemetry %.1fs ago", age.Seconds())
	return status, true
}

func (store *Store) Health(now time.Time, staleAfter time.Duration, subscribers int) model.HealthReport {
	store.mu.RLock()
	defer store.mu.RUnlock()

	report := model.HealthReport{
		LatestStatusAvailable: store.hasLatestStatus,
		LastRawFrame:          store.lastRawFrame,
		LastParseError:        store.lastParseError,
		LastTransportError:    store.lastTransportError,
		LastCommand:           store.lastCommand,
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
	case !store.hasLatestStatus && store.lastParseError != "":
		report.Status = "degraded"
	case !store.hasLatestStatus:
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
