package service

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/cldsty/log-parser/internal/archive"
	"github.com/cldsty/log-parser/internal/domain"
)

type fakeRepository struct {
	createdPath   string
	failedLogID   int64
	failedMessage string
}

func (f *fakeRepository) CreateProcessingLog(_ context.Context, filePath string) (domain.Log, error) {
	f.createdPath = filePath
	return domain.Log{ID: 10, FilePath: filePath, Status: domain.LogStatusProcessing}, nil
}

func (f *fakeRepository) SaveParsedLogData(_ context.Context, logID int64, parsed domain.ParsedLog) (domain.Log, error) {
	return domain.Log{
		ID:        logID,
		Status:    domain.LogStatusParsed,
		NodeCount: len(parsed.Nodes),
		PortCount: len(parsed.Ports),
	}, nil
}

func (f *fakeRepository) MarkLogFailed(_ context.Context, logID int64, message string) error {
	f.failedLogID = logID
	f.failedMessage = message
	return nil
}

func (f *fakeRepository) GetTopology(context.Context, int64) (domain.TopologyGraph, error) {
	return domain.TopologyGraph{}, nil
}

func (f *fakeRepository) GetNode(context.Context, int64) (domain.Node, error) {
	return domain.Node{}, nil
}

func (f *fakeRepository) GetPortsByNode(context.Context, int64) ([]domain.Port, error) {
	return nil, nil
}

func (f *fakeRepository) GetLog(context.Context, int64) (domain.Log, error) {
	return domain.Log{}, nil
}

func (f *fakeRepository) ListLogs(context.Context) ([]domain.Log, error) {
	return nil, nil
}

func (f *fakeRepository) Ping(context.Context) error {
	return nil
}

func TestParseArchiveCreatesFailedLogWhenParsingFails(t *testing.T) {
	dataDir := t.TempDir()
	archivePath := filepath.Join(dataDir, "missing.zip")
	repository := &fakeRepository{}
	service := New(archive.NewExtractor(dataDir), repository, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	logRecord, err := service.ParseArchive(context.Background(), archivePath)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if repository.createdPath != archivePath {
		t.Fatalf("expected processing log for %q, got %q", archivePath, repository.createdPath)
	}
	if repository.failedLogID != 10 {
		t.Fatalf("expected failed log id 10, got %d", repository.failedLogID)
	}
	if repository.failedMessage == "" {
		t.Fatal("expected failed message")
	}
	if logRecord.Status != domain.LogStatusFailed {
		t.Fatalf("expected failed status, got %s", logRecord.Status)
	}
}
