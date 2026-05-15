package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort     = 8080
	defaultLogLevel = "info"
	defaultDataDir  = "data"
)

// Config holds application settings loaded from the environment.
type Config struct {
	DatabaseURL string
	Port        int
	LogLevel    string
	DataDir     string
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	return LoadFromEnv(os.LookupEnv)
}

// LookupFunc reads an environment value by key.
type LookupFunc func(key string) (string, bool)

// LoadFromEnv builds Config using the provided lookup function.
func LoadFromEnv(lookup LookupFunc) (Config, error) {
	config := Config{
		Port:     defaultPort,
		LogLevel: defaultLogLevel,
		DataDir:  defaultDataDir,
	}

	config.DatabaseURL = strings.TrimSpace(envString(lookup, "DATABASE_URL", ""))
	if config.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	port, err := envInt(lookup, "PORT", defaultPort)
	if err != nil {
		return Config{}, err
	}
	if port <= 0 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be between 1 and 65535")
	}
	config.Port = port

	config.LogLevel = strings.ToLower(strings.TrimSpace(envString(lookup, "LOG_LEVEL", defaultLogLevel)))
	if !isAllowedLogLevel(config.LogLevel) {
		return Config{}, fmt.Errorf("LOG_LEVEL must be one of: debug, info, warn, error")
	}

	config.DataDir = strings.TrimSpace(envString(lookup, "DATA_DIR", defaultDataDir))
	if config.DataDir == "" {
		return Config{}, fmt.Errorf("DATA_DIR must not be empty")
	}

	return config, nil
}

// Addr returns the HTTP listen address for net/http.
func (c Config) Addr() string {
	return ":" + strconv.Itoa(c.Port)
}

func envString(lookup LookupFunc, key, fallback string) string {
	value, ok := lookup(key)
	if !ok {
		return fallback
	}

	return value
}

func envInt(lookup LookupFunc, key string, fallback int) (int, error) {
	value := strings.TrimSpace(envString(lookup, key, ""))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be integer", key)
	}

	return parsed, nil
}

func isAllowedLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}
