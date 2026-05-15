package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cldsty/log-parser/internal/archive"
	"github.com/cldsty/log-parser/internal/config"
	httpapi "github.com/cldsty/log-parser/internal/http"
	"github.com/cldsty/log-parser/internal/logging"
	"github.com/cldsty/log-parser/internal/service"
	"github.com/cldsty/log-parser/internal/storage"

	_ "github.com/lib/pq"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.NewLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	logger.Info(
		"application starting",
		"port", cfg.Port,
		"log_level", cfg.LogLevel,
		"data_dir", cfg.DataDir,
	)

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("database close failed", "error", err.Error())
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return err
	}

	if err := storage.NewMigrator(db, "migrations").Up(ctx); err != nil {
		return err
	}

	repository := storage.NewRepository(db)
	extractor := archive.NewExtractor(cfg.DataDir)
	appService := service.New(extractor, repository, logger)
	handler := httpapi.NewServerWithLogger(appService, logger)

	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http server started", "addr", cfg.Addr())
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case sig := <-shutdownSignals:
		logger.Info("shutdown signal received", "signal", sig.String())
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	logger.Info("application stopped")
	return nil
}
