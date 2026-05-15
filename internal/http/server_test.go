package http

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cldsty/log-parser/internal/archive"
	"github.com/cldsty/log-parser/internal/domain"
	"github.com/cldsty/log-parser/internal/parser"
)

type fakeApplication struct {
	parsePath string
	parseErr  error
	readyErr  error
}

func (f *fakeApplication) ParseArchive(_ context.Context, path string) (domain.Log, error) {
	f.parsePath = path
	if f.parseErr != nil {
		return domain.Log{}, f.parseErr
	}

	return domain.Log{
		ID:     42,
		Status: domain.LogStatusParsed,
	}, nil
}

func (f *fakeApplication) GetTopology(_ context.Context, logID int64) (domain.TopologyGraph, error) {
	return domain.TopologyGraph{
		LogID: logID,
		Nodes: []domain.TopologyNode{
			{
				ID:   "node:0xhost1",
				GUID: "0xhost1",
				Name: "HOST_1",
				Type: domain.NodeTypeHost,
			},
		},
	}, nil
}

func (f *fakeApplication) GetNode(_ context.Context, nodeID int64) (domain.Node, error) {
	return domain.Node{
		ID:          nodeID,
		Description: "HOST_1",
		Type:        domain.NodeTypeHost,
		NodeGUID:    "0xhost1",
	}, nil
}

func (f *fakeApplication) GetPortsByNode(_ context.Context, nodeID int64) ([]domain.Port, error) {
	return []domain.Port{
		{
			ID:       1,
			NodeID:   nodeID,
			NodeGUID: "0xhost1",
			PortNum:  1,
		},
	}, nil
}

func (f *fakeApplication) GetLog(_ context.Context, logID int64) (domain.Log, error) {
	now := time.Date(2026, 5, 12, 10, 0, 0, 0, time.UTC)
	return domain.Log{
		ID:         logID,
		FilePath:   "data/sample.zip",
		Status:     domain.LogStatusParsed,
		NodeCount:  1,
		PortCount:  1,
		UploadedAt: now,
		ParsedAt:   &now,
	}, nil
}

func (f *fakeApplication) ListLogs(_ context.Context) ([]domain.Log, error) {
	return []domain.Log{
		{
			ID:     1,
			Status: domain.LogStatusParsed,
		},
	}, nil
}

func (f *fakeApplication) Ready(_ context.Context) error {
	return f.readyErr
}

func TestHealthz(t *testing.T) {
	server := NewServer(&fakeApplication{})
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
}

func TestReadyzReturnsDatabaseErrorWhenApplicationIsNotReady(t *testing.T) {
	server := NewServer(&fakeApplication{readyErr: errors.New("db down")})
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", response.Code)
	}
	assertErrorCode(t, response, string(ErrorCodeDatabase))
}

func TestServerLogsHTTPRequests(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	server := NewServerWithLogger(&fakeApplication{}, logger)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	output := logs.String()
	if !strings.Contains(output, `"msg":"http request completed"`) {
		t.Fatalf("expected request log, got %s", output)
	}
	if !strings.Contains(output, `"method":"GET"`) {
		t.Fatalf("expected method field, got %s", output)
	}
	if !strings.Contains(output, `"path":"/healthz"`) {
		t.Fatalf("expected path field, got %s", output)
	}
	if !strings.Contains(output, `"status":200`) {
		t.Fatalf("expected status field, got %s", output)
	}
}

func TestParse(t *testing.T) {
	app := &fakeApplication{}
	server := NewServer(app)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/sample.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", response.Code, response.Body.String())
	}
	if app.parsePath != "data/sample.zip" {
		t.Fatalf("expected parse path data/sample.zip, got %q", app.parsePath)
	}

	var body parseResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.LogID != 42 {
		t.Fatalf("expected log_id 42, got %d", body.LogID)
	}
}

func TestParseRejectsInvalidJSON(t *testing.T) {
	server := NewServer(&fakeApplication{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}

	assertErrorCode(t, response, string(ErrorCodeInvalidJSON))
}

func TestParseRejectsUnknownJSONField(t *testing.T) {
	server := NewServer(&fakeApplication{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/sample.zip","extra":true}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}

	assertErrorCode(t, response, string(ErrorCodeInvalidJSON))
}

func TestParseRejectsWrongMethod(t *testing.T) {
	server := NewServer(&fakeApplication{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/parse/", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", response.Code)
	}

	assertErrorCode(t, response, string(ErrorCodeMethodNotAllowed))
}

func TestParseReturnsApplicationError(t *testing.T) {
	server := NewServer(&fakeApplication{parseErr: InvalidArchive("zip archive is invalid").WithCause(errors.New("bad central directory"))})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/sample.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}

	assertErrorCode(t, response, string(ErrorCodeInvalidArchive))
}

func TestParseMapsMissingArchiveToNotFound(t *testing.T) {
	server := NewServer(&fakeApplication{parseErr: os.ErrNotExist})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/missing.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", response.Code)
	}
	assertErrorCode(t, response, string(ErrorCodeArchiveNotFound))
}

func TestParseMapsInvalidZipToBadRequest(t *testing.T) {
	server := NewServer(&fakeApplication{parseErr: fmt.Errorf("%w: %w", archive.ErrInvalidArchive, zip.ErrFormat)})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/bad.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
	assertErrorCode(t, response, string(ErrorCodeInvalidArchive))
}

func TestParseMapsMissingRequiredFileToBadRequest(t *testing.T) {
	server := NewServer(&fakeApplication{parseErr: &archive.RequiredFileMissingError{Path: archive.RequiredSharpInfoInArchive}})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/sample.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
	assertErrorCode(t, response, string(ErrorCodeRequiredFileMissing))
}

func TestParseMapsInvalidLogFormatToBadRequest(t *testing.T) {
	server := NewServer(&fakeApplication{parseErr: fmt.Errorf("%w: required section PORTS is missing", parser.ErrInvalidLogFormat)})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/parse/", strings.NewReader(`{"path":"data/sample.zip"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
	assertErrorCode(t, response, string(ErrorCodeInvalidLogFormat))
}

func TestGetTopology(t *testing.T) {
	server := NewServer(&fakeApplication{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/topology/7", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", response.Code, response.Body.String())
	}

	var body domain.TopologyGraph
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.LogID != 7 {
		t.Fatalf("expected log id 7, got %d", body.LogID)
	}
}

func assertErrorCode(t *testing.T, response *httptest.ResponseRecorder, expected string) {
	t.Helper()

	var body errorResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != expected {
		t.Fatalf("expected error code %s, got %s", expected, body.Error.Code)
	}
}
