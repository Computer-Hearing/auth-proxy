package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	envconfig "github.com/Computer-Hearing/auth-proxy/shared/config"
	"github.com/Computer-Hearing/auth-proxy/shared/password"
)

type Config struct {
	Env           string
	LogLevel      string
	PublicAddr    string
	AdminAddr     string
	PublicBaseURL string

	PostgresDSN   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	SessionTTL time.Duration
	Cookie     CookieConfig

	CORSAllowedOrigins   []string
	AllowedRedirectHosts []string

	BootstrapAdminLogin string
	Argon2              password.Params
	ShutdownTimeout     time.Duration
}

type CookieConfig struct {
	Name   string
	Domain string
	Secure bool
}

func Load() (Config, error) {
	r := envconfig.NewReader()

	env := strings.TrimSpace(r.String("ENV", "development"))
	publicBase := strings.TrimRight(strings.TrimSpace(r.String("PUBLIC_BASE_URL", "http://localhost:6000")), "/")
	publicURL, err := url.Parse(publicBase)
	if err != nil || publicURL.Scheme == "" || publicURL.Host == "" {
		return Config{}, fmt.Errorf("PUBLIC_BASE_URL must be an absolute URL, got %q", publicBase)
	}

	defaultHosts := []string{publicURL.Hostname(), "localhost", "127.0.0.1"}
	allowedRedirectHosts := r.Strings("ALLOWED_REDIRECT_HOSTS", defaultHosts)

	argonDefaults := password.DefaultParams()
	cfg := Config{
		Env:           env,
		LogLevel:      r.String("LOG_LEVEL", "info"),
		PublicAddr:    r.String("AUTH_PUBLIC_ADDR", ":6000"),
		AdminAddr:     r.String("AUTH_ADMIN_ADDR", ":6001"),
		PublicBaseURL: publicBase,

		PostgresDSN:   r.String("POSTGRES_DSN", "postgres://auth:auth@localhost:5432/auth?sslmode=disable"),
		RedisAddr:     r.String("REDIS_ADDR", "localhost:6379"),
		RedisPassword: r.String("REDIS_PASSWORD", ""),
		RedisDB:       r.Int("REDIS_DB", 0),

		SessionTTL: r.Duration("SESSION_TTL", 2*time.Hour),
		Cookie: CookieConfig{
			Name:   r.String("SESSION_COOKIE_NAME", "sid"),
			Domain: r.String("SESSION_COOKIE_DOMAIN", ""),
			Secure: r.Bool("SESSION_COOKIE_SECURE", strings.EqualFold(env, "production")),
		},

		CORSAllowedOrigins:   r.Strings("CORS_ALLOWED_ORIGINS", nil),
		AllowedRedirectHosts: allowedRedirectHosts,

		BootstrapAdminLogin: r.String("BOOTSTRAP_ADMIN_LOGIN", "admin"),
		Argon2: password.Params{
			Memory:     uint32(r.Int("ARGON2_MEMORY", int(argonDefaults.Memory))),
			Iterations: uint32(r.Int("ARGON2_ITERATIONS", int(argonDefaults.Iterations))),
			Threads:    uint8(r.Int("ARGON2_THREADS", int(argonDefaults.Threads))),
			SaltLength: uint32(r.Int("ARGON2_SALT_LENGTH", int(argonDefaults.SaltLength))),
			KeyLength:  uint32(r.Int("ARGON2_KEY_LENGTH", int(argonDefaults.KeyLength))),
		},
		ShutdownTimeout: r.Duration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}

	if err := r.Err(); err != nil {
		return Config{}, err
	}
	if cfg.SessionTTL <= 0 {
		return Config{}, fmt.Errorf("SESSION_TTL must be positive")
	}
	if cfg.BootstrapAdminLogin == "" {
		return Config{}, fmt.Errorf("BOOTSTRAP_ADMIN_LOGIN must not be empty")
	}
	if cfg.Cookie.Name == "" {
		return Config{}, fmt.Errorf("SESSION_COOKIE_NAME must not be empty")
	}
	if cfg.Argon2.Memory < 8*1024 {
		return Config{}, fmt.Errorf("ARGON2_MEMORY must be at least 8192 KiB")
	}
	if cfg.Argon2.Iterations == 0 {
		return Config{}, fmt.Errorf("ARGON2_ITERATIONS must be positive")
	}
	if cfg.Argon2.Threads == 0 {
		return Config{}, fmt.Errorf("ARGON2_THREADS must be positive")
	}
	if cfg.Argon2.SaltLength < 8 {
		return Config{}, fmt.Errorf("ARGON2_SALT_LENGTH must be at least 8")
	}
	if cfg.Argon2.KeyLength < 16 {
		return Config{}, fmt.Errorf("ARGON2_KEY_LENGTH must be at least 16")
	}
	return cfg, nil
}
