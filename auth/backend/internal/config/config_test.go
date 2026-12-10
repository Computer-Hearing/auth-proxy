package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "http://localhost:6000")
	t.Setenv("ARGON2_MEMORY", "8192")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PublicAddr != ":6000" {
		t.Fatalf("PublicAddr = %q", cfg.PublicAddr)
	}
	if cfg.AdminAddr != ":6001" {
		t.Fatalf("AdminAddr = %q", cfg.AdminAddr)
	}
	if cfg.SessionTTL != 2*time.Hour {
		t.Fatalf("SessionTTL = %v", cfg.SessionTTL)
	}
	if cfg.Cookie.Name != "sid" {
		t.Fatalf("Cookie.Name = %q", cfg.Cookie.Name)
	}
	if cfg.Cookie.Secure {
		t.Fatal("development cookie must not be Secure by default")
	}
	if len(cfg.AllowedRedirectHosts) == 0 {
		t.Fatal("AllowedRedirectHosts is empty")
	}
}

func TestLoadProductionCookieSecure(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("PUBLIC_BASE_URL", "https://auth.example.com")
	t.Setenv("ARGON2_MEMORY", "8192")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Cookie.Secure {
		t.Fatal("production cookie must be Secure by default")
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	t.Run("public base", func(t *testing.T) {
		t.Setenv("PUBLIC_BASE_URL", "localhost:6000")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PUBLIC_BASE_URL") {
			t.Fatalf("Load error = %v", err)
		}
	})
	t.Run("session ttl", func(t *testing.T) {
		t.Setenv("PUBLIC_BASE_URL", "http://localhost:6000")
		t.Setenv("SESSION_TTL", "0s")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SESSION_TTL") {
			t.Fatalf("Load error = %v", err)
		}
	})
}
