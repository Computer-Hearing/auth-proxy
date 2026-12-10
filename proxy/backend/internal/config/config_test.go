package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DataAddr != ":5000" {
		t.Fatalf("DataAddr = %q", cfg.DataAddr)
	}
	if cfg.AdminAddr != ":5001" {
		t.Fatalf("AdminAddr = %q", cfg.AdminAddr)
	}
	if cfg.AdminHost != "admin.localhost" {
		t.Fatalf("AdminHost = %q", cfg.AdminHost)
	}
	if cfg.AuthPublicURL != "http://auth.localhost" {
		t.Fatalf("AuthPublicURL = %q", cfg.AuthPublicURL)
	}
	if cfg.LoginURL != "http://localhost:5175/login" {
		t.Fatalf("LoginURL = %q", cfg.LoginURL)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("ShutdownTimeout = %v", cfg.ShutdownTimeout)
	}
}

func TestLoadRejectsBadURL(t *testing.T) {
	t.Setenv("AUTH_ADMIN_URL", "auth:6001")
	if _, err := Load(); err == nil {
		t.Fatal("Load expected error")
	}
}
