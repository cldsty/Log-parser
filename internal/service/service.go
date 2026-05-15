package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/cldsty/log-parser/internal/archive"
	"github.com/cldsty/log-parser/internal/domain"
)

// Repository defines persistence methods required by Service.
type Repository interface {
	CreateProcessingLog(ctx context.Context, filePath string) (domain.Log, error)
	SaveParsedLogData(ctx context.Context, logID int64, parsed domain.ParsedLog) (domain.Log, error)
	MarkLogFailed(ctx context.Context, logID int64, message string) error
	GetTopology(ctx context.Context, logID int64) (domain.TopologyGraph, error)
	GetNode(ctx context.Context, nodeID int64) (domain.Node, error)
	GetPortsByNode(ctx context.Context, nodeID int64) ([]domain.Port, error)
	GetLog(ctx context.Context, logID int64) (domain.Log, error)
	ListLogs(ctx context.Context) ([]domain.Log, error)
	Ping(ctx context.Context) error
}

// Service coordinates archive parsing and persisted read operations.
type Service struct {
	extractor  archive.Extractor
	repository Repository
	logger     *slog.Logger
}

// New creates a Service.
func New(extractor archive.Extractor, repository Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{
		extractor:  extractor,
		repository: repository,
		logger:     logger,
	}
}

// ParseArchive parses an archive and stores the result.
func (s *Service) ParseArchive(ctx context.Context, path string) (domain.Log, error) {
	start := time.Now()
	s.logger.InfoContext(ctx, "archive parsing started", "archive_path", path)

	logRecord, err := s.repository.CreateProcessingLog(ctx, path)
	if err != nil {
		s.logger.ErrorContext(ctx, "processing log creation failed", "archive_path", path, "error", err.Error())
		return domain.Log{}, err
	}

	parsed, err := s.extractor.ParseArchive(path)
	if err != nil {
		s.logger.ErrorContext(ctx, "archive parsing failed", "archive_path", path, "error", err.Error())
		if failErr := s.repository.MarkLogFailed(ctx, logRecord.ID, err.Error()); failErr != nil {
			return domain.Log{}, failErr
		}
		logRecord.Status = domain.LogStatusFailed
		logRecord.Error = err.Error()
		return logRecord, err
	}

	logRecord, err = s.repository.SaveParsedLogData(ctx, logRecord.ID, parsed)
	if err != nil {
		s.logger.ErrorContext(ctx, "parsed log saving failed", "archive_path", path, "error", err.Error())
		if failErr := s.repository.MarkLogFailed(ctx, logRecord.ID, err.Error()); failErr != nil {
			return domain.Log{}, failErr
		}
		logRecord.Status = domain.LogStatusFailed
		logRecord.Error = err.Error()
		return logRecord, err
	}

	s.logger.InfoContext(
		ctx,
		"archive parsing completed",
		"archive_path", path,
		"log_id", logRecord.ID,
		"nodes", len(parsed.Nodes),
		"ports", len(parsed.Ports),
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return logRecord, nil
}

// GetTopology returns the graph for a parsed log.
func (s *Service) GetTopology(ctx context.Context, logID int64) (domain.TopologyGraph, error) {
	return s.repository.GetTopology(ctx, logID)
}

// GetNode returns a node by database id.
func (s *Service) GetNode(ctx context.Context, nodeID int64) (domain.Node, error) {
	return s.repository.GetNode(ctx, nodeID)
}

// GetPortsByNode returns ports that belong to a node.
func (s *Service) GetPortsByNode(ctx context.Context, nodeID int64) ([]domain.Port, error) {
	return s.repository.GetPortsByNode(ctx, nodeID)
}

// GetLog returns log metadata by id.
func (s *Service) GetLog(ctx context.Context, logID int64) (domain.Log, error) {
	return s.repository.GetLog(ctx, logID)
}

// ListLogs returns recent log records.
func (s *Service) ListLogs(ctx context.Context) ([]domain.Log, error) {
	return s.repository.ListLogs(ctx)
}

// Ready checks whether the service can reach its storage backend.
func (s *Service) Ready(ctx context.Context) error {
	return s.repository.Ping(ctx)
}
