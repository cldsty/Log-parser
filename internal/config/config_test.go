package config

import "testing"

func TestLoadFromEnvUsesDefaults(t *testing.T) {
	cfg, err := LoadFromEnv(mapLookup(map[string]string{
		"DATABASE_URL": "postgres://user:pass@localhost:5432/db?sslmode=disable",
	}))
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}

	if cfg.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("expected default log level info, got %s", cfg.LogLevel)
	}
	if cfg.DataDir != "data" {
		t.Fatalf("expected default data dir data, got %s", cfg.DataDir)
	}
	if cfg.Addr() != ":8080" {
		t.Fatalf("expected addr :8080, got %s", cfg.Addr())
	}
}

func TestLoadFromEnvReadsCustomValues(t *testing.T) {
	cfg, err := LoadFromEnv(mapLookup(map[string]string{
		"DATABASE_URL": "postgres://user:pass@db:5432/log_parser?sslmode=disable",
		"PORT":         "9090",
		"LOG_LEVEL":    "debug",
		"DATA_DIR":     "/app/data",
	}))
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}

	if cfg.Port != 9090 {
		t.Fatalf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("expected debug level, got %s", cfg.LogLevel)
	}
	if cfg.DataDir != "/app/data" {
		t.Fatalf("expected /app/data, got %s", cfg.DataDir)
	}
}

func TestLoadFromEnvRequiresDatabaseURL(t *testing.T) {
	_, err := LoadFromEnv(mapLookup(map[string]string{}))
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoadFromEnvRejectsInvalidPort(t *testing.T) {
	_, err := LoadFromEnv(mapLookup(map[string]string{
		"DATABASE_URL": "postgres://user:pass@localhost:5432/db?sslmode=disable",
		"PORT":         "not-a-number",
	}))
	if err == nil {
		t.Fatal("expected error for invalid PORT")
	}
}

func TestLoadFromEnvRejectsInvalidLogLevel(t *testing.T) {
	_, err := LoadFromEnv(mapLookup(map[string]string{
		"DATABASE_URL": "postgres://user:pass@localhost:5432/db?sslmode=disable",
		"LOG_LEVEL":    "trace",
	}))
	if err == nil {
		t.Fatal("expected error for invalid LOG_LEVEL")
	}
}

func mapLookup(values map[string]string) LookupFunc {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
