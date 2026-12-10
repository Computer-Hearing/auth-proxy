package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	envconfig "github.com/Computer-Hearing/auth-proxy/shared/config"
	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
)

type Config struct {
	Env      string
	LogLevel string

	DataAddr  string
	AdminAddr string
	AdminHost string

	AuthPublicURL string
	LoginURL      string
	AuthAdminURL  string
	ProxyAdminURL string

	PostgresDSN string

	CORSAllowedOrigins []string
	TLSAllowedHosts    []string
	ShutdownTimeout    time.Duration
}

func Load() (Config, error) {
	r := envconfig.NewReader()

	dataAddr := r.String("PROXY_DATA_ADDR", r.String("PROXY_ADDR", ":5000"))

	cfg := Config{
		Env:      strings.TrimSpace(r.String("ENV", "development")),
		LogLevel: r.String("LOG_LEVEL", "info"),

		DataAddr:  dataAddr,
		AdminAddr: r.String("PROXY_ADMIN_ADDR", ":5001"),
		AdminHost: hostmatch.Normalize(r.String("ADMIN_HOST", "admin.localhost")),

		AuthPublicURL: strings.TrimRight(r.String("AUTH_PUBLIC_URL", "http://auth.localhost"), "/"),
		LoginURL:      strings.TrimRight(r.String("LOGIN_URL", "http://localhost:5175/login"), "/"),
		AuthAdminURL:  strings.TrimRight(r.String("AUTH_ADMIN_URL", "http://auth:6001"), "/"),
		ProxyAdminURL: strings.TrimRight(r.String("PROXY_ADMIN_URL", "http://127.0.0.1:5001"), "/"),

		PostgresDSN: r.String("POSTGRES_DSN", "postgres://auth:auth@localhost:5432/auth?sslmode=disable"),

		CORSAllowedOrigins: r.Strings("CORS_ALLOWED_ORIGINS", nil),
		TLSAllowedHosts:    r.Strings("TLS_ALLOWED_HOSTS", nil),
		ShutdownTimeout:    r.Duration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}

	if err := r.Err(); err != nil {
		return Config{}, err
	}
	if cfg.DataAddr == "" || cfg.AdminAddr == "" {
		return Config{}, fmt.Errorf("PROXY_DATA_ADDR and PROXY_ADMIN_ADDR must not be empty")
	}
	for name, raw := range map[string]string{
		"AUTH_PUBLIC_URL": cfg.AuthPublicURL,
		"LOGIN_URL":       cfg.LoginURL,
		"AUTH_ADMIN_URL":  cfg.AuthAdminURL,
		"PROXY_ADMIN_URL": cfg.ProxyAdminURL,
	} {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("%s must be an absolute http(s) URL, got %q", name, raw)
		}
	}
	if cfg.ShutdownTimeout <= 0 {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be positive")
	}
	return cfg, nil
}
