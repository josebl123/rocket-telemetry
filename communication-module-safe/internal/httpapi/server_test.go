package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kranz/communication-module-safe/internal/config"
	"kranz/communication-module-safe/internal/model"
	"kranz/communication-module-safe/internal/pubsub"
	"kranz/communication-module-safe/internal/store"
)

func TestHandleCommandRejectsWhenDisabled(t *testing.T) {
	server := &Server{
		cfg: config.Config{CommandsEnabled: false},
	}

	request := httptest.NewRequest(http.MethodPost, "/command", strings.NewReader(`{"command_type":"EMPTY_COMMAND"}`))
	response := httptest.NewRecorder()

	server.handleCommand(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("handleCommand status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if !strings.Contains(response.Body.String(), "commands are disabled") {
		t.Fatalf("handleCommand body = %q, want disabled error", response.Body.String())
	}
}

func TestHandleHealthReportsCommandsEnabled(t *testing.T) {
	server := &Server{
		cfg:   config.Config{CommandsEnabled: true, TelemetrySource: config.TelemetrySourceSerial, TelemetryStaleAfter: time.Second},
		store: store.New(),
		hub:   pubsub.New[model.Telemetry](1),
	}

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	server.handleHealth(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("handleHealth status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"commands_enabled":true`) {
		t.Fatalf("handleHealth body = %q, want commands_enabled true", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"telemetry_source":"serial"`) {
		t.Fatalf("handleHealth body = %q, want telemetry_source serial", response.Body.String())
	}
}

func TestHandleHealthReportsCSVReplay(t *testing.T) {
	statusStore := store.New()
	statusStore.SetCSVReplayStatus("running")
	server := &Server{
		cfg: config.Config{
			TelemetrySource:     config.TelemetrySourceCSV,
			TelemetryCSVRateHz:  50,
			TelemetryStaleAfter: time.Second,
		},
		store: statusStore,
		hub:   pubsub.New[model.Telemetry](1),
	}

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	server.handleHealth(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("handleHealth status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, `"telemetry_source":"csv"`) || !strings.Contains(body, `"csv_replay_status":"running"`) || !strings.Contains(body, `"csv_replay_rate_hz":50`) {
		t.Fatalf("handleHealth body = %q, want CSV replay fields", body)
	}
}
