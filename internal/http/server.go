package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	stdhttp "net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cldsty/log-parser/internal/domain"
)

const maxJSONBodySize = 1 << 20

// Application defines the service methods used by HTTP handlers.
type Application interface {
	ParseArchive(ctx context.Context, path string) (domain.Log, error)

	GetTopology(ctx context.Context, logID int64) (domain.TopologyGraph, error)

	GetNode(ctx context.Context, nodeID int64) (domain.Node, error)

	GetPortsByNode(ctx context.Context, nodeID int64) ([]domain.Port, error)

	GetLog(ctx context.Context, logID int64) (domain.Log, error)

	ListLogs(ctx context.Context) ([]domain.Log, error)

	Ready(ctx context.Context) error
}

// Server routes HTTP requests to application methods.
type Server struct {
	app    Application
	mux    *stdhttp.ServeMux
	logger *slog.Logger
}

// NewServer creates a Server with the default logger.
func NewServer(app Application) *Server {
	return NewServerWithLogger(app, slog.Default())
}

// NewServerWithLogger creates a Server with an explicit logger.
func NewServerWithLogger(app Application, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	server := &Server{
		app:    app,
		mux:    stdhttp.NewServeMux(),
		logger: logger,
	}
	server.registerRoutes()

	return server
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	s.logRequest(s.mux).ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/healthz", s.handleHealth)
	s.mux.HandleFunc("/readyz", s.handleReady)

	s.mux.HandleFunc("/api/v1/parse/", s.handleParse)
	s.mux.HandleFunc("/api/v1/topology/", s.handleTopology)
	s.mux.HandleFunc("/api/v1/node/", s.handleNode)
	s.mux.HandleFunc("/api/v1/port/", s.handlePortsByNode)
	s.mux.HandleFunc("/api/v1/log/", s.handleLog)
	s.mux.HandleFunc("/api/v1/logs", s.handleLogs)
}

func (s *Server) handleHealth(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	writeJSON(w, stdhttp.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := s.app.Ready(ctx); err != nil {
		writeAppError(w, DatabaseError("service is not ready").WithCause(err))
		return
	}

	writeJSON(w, stdhttp.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleParse(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodPost) {
		return
	}
	if r.URL.Path != "/api/v1/parse/" {
		writeAppError(w, NotFound("endpoint not found"))
		return
	}

	var request parseRequest
	if err := decodeJSONBody(w, r, &request); err != nil {
		writeAppError(w, err)
		return
	}
	if strings.TrimSpace(request.Path) == "" {
		writeAppError(w, InvalidRequest("path is required"))
		return
	}

	s.logger.InfoContext(
		r.Context(),
		"parse request accepted",
		"archive_path", request.Path,
	)

	logRecord, err := s.app.ParseArchive(r.Context(), request.Path)
	if err != nil {
		s.logger.ErrorContext(
			r.Context(),
			"parse request failed",
			"archive_path", request.Path,
			"error", err.Error(),
		)
		writeAppError(w, err)
		return
	}

	s.logger.InfoContext(
		r.Context(),
		"parse request completed",
		"archive_path", request.Path,
		"log_id", logRecord.ID,
		"status", logRecord.Status,
	)

	writeJSON(w, stdhttp.StatusOK, parseResponse{
		LogID:  logRecord.ID,
		Status: string(logRecord.Status),
	})
}

func (s *Server) handleTopology(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	logID, ok := pathID(w, r.URL.Path, "/api/v1/topology/", "log_id")
	if !ok {
		return
	}

	graph, err := s.app.GetTopology(r.Context(), logID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, graph)
}

func (s *Server) handleNode(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	nodeID, ok := pathID(w, r.URL.Path, "/api/v1/node/", "node_id")
	if !ok {
		return
	}

	node, err := s.app.GetNode(r.Context(), nodeID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, node)
}

func (s *Server) handlePortsByNode(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	nodeID, ok := pathID(w, r.URL.Path, "/api/v1/port/", "node_id")
	if !ok {
		return
	}

	ports, err := s.app.GetPortsByNode(r.Context(), nodeID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, map[string]any{"ports": ports})
}

func (s *Server) handleLog(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}

	logID, ok := pathID(w, r.URL.Path, "/api/v1/log/", "log_id")
	if !ok {
		return
	}

	logRecord, err := s.app.GetLog(r.Context(), logID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, logRecord)
}

func (s *Server) handleLogs(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if !requireMethod(w, r, stdhttp.MethodGet) {
		return
	}
	if r.URL.Path != "/api/v1/logs" {
		writeAppError(w, NotFound("endpoint not found"))
		return
	}

	logs, err := s.app.ListLogs(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, map[string]any{"logs": logs})
}

func requireMethod(w stdhttp.ResponseWriter, r *stdhttp.Request, method string) bool {
	if r.Method == method {
		return true
	}

	w.Header().Set("Allow", method)
	writeAppError(w, MethodNotAllowed(method))
	return false
}

func pathID(w stdhttp.ResponseWriter, path, prefix, name string) (int64, bool) {
	rawID, ok := strings.CutPrefix(path, prefix)
	if !ok || rawID == "" || strings.Contains(rawID, "/") {
		writeAppError(w, NotFound("endpoint not found"))
		return 0, false
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeAppError(w, InvalidPath(name+" must be positive integer"))
		return 0, false
	}

	return id, true
}

// decodeJSONBody decodes a single bounded JSON request body.
func decodeJSONBody(w stdhttp.ResponseWriter, r *stdhttp.Request, target any) error {
	r.Body = stdhttp.MaxBytesReader(w, r.Body, maxJSONBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		if errorsIsMaxBytes(err) {
			return InvalidRequest("request body is too large")
		}
		return InvalidJSON("request body must be valid JSON")
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return InvalidJSON("request body must contain a single JSON object")
	}

	return nil
}

// logRequest logs method, path, status, duration, and remote address.
func (s *Server) logRequest(next stdhttp.Handler) stdhttp.Handler {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         stdhttp.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		s.logger.InfoContext(
			r.Context(),
			"http request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

// statusRecorder captures the status code written by a handler.
type statusRecorder struct {
	stdhttp.ResponseWriter
	status int
}

// WriteHeader records the status before forwarding it.
func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

type parseRequest struct {
	Path string `json:"path"`
}

type parseResponse struct {
	LogID  int64  `json:"log_id"`
	Status string `json:"status"`
}
