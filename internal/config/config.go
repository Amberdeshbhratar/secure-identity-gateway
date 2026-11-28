package config

import (
	"fmt"
	"os"
	"time"
)

const (
	defaultListenAddress   = ":8080"
	defaultShutdownTimeout = 10 * time.Second
)

// Config holds only non-secret process configuration for the foundation milestone.
type Config struct {
	ListenAddress   string
	ShutdownTimeout time.Duration
}

// FromEnvironment reads configuration from environment variables and rejects invalid values.
func FromEnvironment() (Config, error) {
	cfg := Config{
		ListenAddress:   valueOrDefault("SIG_LISTEN_ADDR", defaultListenAddress),
		ShutdownTimeout: defaultShutdownTimeout,
	}

	if rawTimeout := os.Getenv("SIG_SHUTDOWN_TIMEOUT"); rawTimeout != "" {
		timeout, err := time.ParseDuration(rawTimeout)
		if err != nil {
			return Config{}, fmt.Errorf("parse SIG_SHUTDOWN_TIMEOUT: %w", err)
		}
		if timeout <= 0 {
			return Config{}, fmt.Errorf("SIG_SHUTDOWN_TIMEOUT must be positive")
		}
		cfg.ShutdownTimeout = timeout
	}

	return cfg, nil
}

func valueOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
