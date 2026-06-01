package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"kranz/communication-module-safe/internal/config"
	"kranz/communication-module-safe/internal/model"
	"kranz/communication-module-safe/internal/pubsub"
	"kranz/communication-module-safe/internal/serialio"
	"kranz/communication-module-safe/internal/store"
)

type Server struct {
	cfg        config.Config
	hub        *pubsub.Hub[model.Telemetry]
	store      *store.Store
	device     *serialio.Device
	logger     *log.Logger
	upgrader   websocket.Upgrader
	httpServer *http.Server
}

func New(
	cfg config.Config,
	hub *pubsub.Hub[model.Telemetry],
	store *store.Store,
	device *serialio.Device,
	logger *log.Logger,
) *Server {
	server := &Server{
		cfg:    cfg,
		hub:    hub,
		store:  store,
		device: device,
		logger: logger,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return originAllowed(cfg.AllowedOrigins, r.Header.Get("Origin"))
			},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", server.handleHealth)
	mux.HandleFunc("/status/latest", server.handleLatestStatus)
	mux.HandleFunc("/telemetry/latest", server.handleLatestStatus)
	mux.HandleFunc("/system_status", server.handleSystemStatusWebSocket)
	mux.HandleFunc("/telemetry", server.handleSystemStatusWebSocket)
	mux.HandleFunc("/events/system_status", server.handleSystemStatusSSE)
	mux.HandleFunc("/events/telemetry", server.handleSystemStatusSSE)
	mux.HandleFunc("/command", server.handleCommand)

	server.httpServer = &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           server.withCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server
}

func (server *Server) ListenAndServe() error {
	return server.httpServer.ListenAndServe()
}

func (server *Server) Shutdown(ctx context.Context) error {
	return server.httpServer.Shutdown(ctx)
}

func (server *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	report := server.store.Health(time.Now().UTC(), server.cfg.TelemetryStaleAfter, server.hub.Count())
	report.CommandsEnabled = server.cfg.CommandsEnabled
	report.TelemetrySource = string(server.cfg.TelemetrySource)
	if server.cfg.TelemetrySource == config.TelemetrySourceCSV {
		report.CSVReplayRateHz = server.cfg.TelemetryCSVRateHz
	}
	writeJSON(w, http.StatusOK, report)
}

func (server *Server) handleLatestStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	status, ok := server.store.Latest()
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "no valid telemetry has been received yet",
		})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (server *Server) handleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	if !server.cfg.CommandsEnabled {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "commands are disabled",
		})
		return
	}

	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)

	var command model.Command
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&command); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("invalid command JSON: %v", err),
		})
		return
	}
	if err := decoder.Decode(&struct{}{}); err == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "request body must contain a single JSON object",
		})
		return
	} else if !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("invalid trailing JSON content: %v", err),
		})
		return
	}

	payload, err := command.Encode()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if err := server.device.WriteCommand(payload); err != nil {
		server.store.RecordTransportError(err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": fmt.Sprintf("failed to write command to serial port: %v", err),
		})
		return
	}

	server.store.RecordCommand(string(payload), time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]string{
		"message":     "command sent to serial port",
		"raw_message": string(payload),
	})
}

func (server *Server) handleSystemStatusWebSocket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	conn, err := server.upgrader.Upgrade(w, r, nil)
	if err != nil {
		server.logger.Printf("websocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	id, ch := server.hub.Subscribe()
	defer server.hub.Unsubscribe(id)

	if latest, ok := server.store.Latest(); ok {
		if err := server.writeWebSocketJSON(conn, latest); err != nil {
			server.logger.Printf("initial websocket send failed: %v", err)
			return
		}
	}

	clientDone := make(chan struct{})
	go func() {
		defer close(clientDone)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-clientDone:
			return
		case message, ok := <-ch:
			if !ok {
				return
			}
			if err := server.writeWebSocketJSON(conn, message); err != nil {
				if !isExpectedNetClose(err) {
					server.logger.Printf("websocket write failed: %v", err)
				}
				return
			}
		case <-pingTicker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(server.cfg.WriteTimeout))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (server *Server) handleSystemStatusSSE(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "streaming unsupported by this server",
		})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	id, ch := server.hub.Subscribe()
	defer server.hub.Unsubscribe(id)

	if latest, ok := server.store.Latest(); ok {
		if err := writeSSE(w, latest); err != nil {
			return
		}
		flusher.Flush()
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case message, ok := <-ch:
			if !ok {
				return
			}
			if err := writeSSE(w, message); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (server *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if originAllowed(server.cfg.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (server *Server) writeWebSocketJSON(conn *websocket.Conn, value any) error {
	_ = conn.SetWriteDeadline(time.Now().Add(server.cfg.WriteTimeout))
	return conn.WriteJSON(value)
}

func writeSSE(w http.ResponseWriter, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeMethodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
		"error": "method not allowed",
	})
}

func originAllowed(allowedOrigins []string, origin string) bool {
	if origin == "" {
		return true
	}
	if len(allowedOrigins) == 0 {
		return true
	}
	for _, allowed := range allowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func isExpectedNetClose(err error) bool {
	return errors.Is(err, context.Canceled) ||
		websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure)
}
