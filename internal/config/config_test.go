package config

import (
	"testing"
	"time"
)

func TestFromEnvironmentDefaults(t *testing.T) {
	t.Setenv("SIG_LISTEN_ADDR", "")
	t.Setenv("SIG_SHUTDOWN_TIMEOUT", "")

	cfg, err := FromEnvironment()
	if err != nil {
		t.Fatalf("FromEnvironment() error = %v", err)
	}
	if cfg.ListenAddress != defaultListenAddress {
		t.Errorf("ListenAddress = %q, want %q", cfg.ListenAddress, defaultListenAddress)
	}
	if cfg.ShutdownTimeout != defaultShutdownTimeout {
		t.Errorf("ShutdownTimeout = %s, want %s", cfg.ShutdownTimeout, defaultShutdownTimeout)
	}
}

func TestFromEnvironmentRejectsInvalidTimeout(t *testing.T) {
	t.Setenv("SIG_SHUTDOWN_TIMEOUT", "not-a-duration")
	if _, err := FromEnvironment(); err == nil {
		t.Fatal("FromEnvironment() error = nil, want error")
	}
}

func TestFromEnvironmentRejectsNonPositiveTimeout(t *testing.T) {
	t.Setenv("SIG_SHUTDOWN_TIMEOUT", "0s")
	if _, err := FromEnvironment(); err == nil {
		t.Fatal("FromEnvironment() error = nil, want error")
	}
}

func TestFromEnvironmentReadsValues(t *testing.T) {
	t.Setenv("SIG_LISTEN_ADDR", "127.0.0.1:9000")
	t.Setenv("SIG_SHUTDOWN_TIMEOUT", "5s")

	cfg, err := FromEnvironment()
	if err != nil {
		t.Fatalf("FromEnvironment() error = %v", err)
	}
	if cfg.ListenAddress != "127.0.0.1:9000" {
		t.Errorf("ListenAddress = %q", cfg.ListenAddress)
	}
	if cfg.ShutdownTimeout != 5*time.Second {
		t.Errorf("ShutdownTimeout = %s", cfg.ShutdownTimeout)
	}
}
