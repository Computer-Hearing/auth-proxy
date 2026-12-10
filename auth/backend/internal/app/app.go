package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	adminapi "github.com/Computer-Hearing/auth-proxy/auth/internal/admin"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/audit"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/authhttp"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/bootstrap"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/config"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/db"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/ratelimit"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/session"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/users"
	authv1connect "github.com/Computer-Hearing/auth-proxy/contracts/gen/go/auth/v1/authv1connect"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/connectutil"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
	"github.com/Computer-Hearing/auth-proxy/shared/postgres"
	"github.com/Computer-Hearing/auth-proxy/shared/redisx"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
	redis  *redis.Client
	public *http.Server
	admin  *http.Server
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	pool, err := postgres.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	cleanupPool := true
	defer func() {
		if cleanupPool {
			pool.Close()
		}
	}()

	if err := postgres.Migrate(ctx, pool, db.Migrations, "migrations", "auth"); err != nil {
		return nil, err
	}

	rdb, err := redisx.Open(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return nil, err
	}
	cleanupRedis := true
	defer func() {
		if cleanupRedis {
			_ = rdb.Close()
		}
	}()

	usersRepo := users.New(pool)
	if err := bootstrap.EnsureAdmin(ctx, pool, usersRepo, cfg.Argon2, cfg.BootstrapAdminLogin, logger); err != nil {
		return nil, err
	}

	sessions := session.New(rdb, cfg.SessionTTL)
	limiter := ratelimit.New(rdb, 10, 15*time.Minute)
	authService, err := authhttp.New(cfg, logger, usersRepo, sessions, limiter)
	if err != nil {
		return nil, err
	}

	public := &http.Server{
		Addr:              cfg.PublicAddr,
		Handler:           authService.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	auditRepo := audit.New(pool)
	adminService := adminapi.NewService(usersRepo, sessions, auditRepo, cfg.Argon2, logger)
	adminPath, adminHandler := authv1connect.NewAdminServiceHandler(
		adminService,
		connect.WithInterceptors(connectutil.UnaryInterceptor(string(authz.RoleAdmin))),
	)

	adminMux := http.NewServeMux()
	adminMux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	adminMux.Handle(adminPath, adminHandler)
	admin := &http.Server{
		Addr:              cfg.AdminAddr,
		Handler:           httpx.Chain(adminMux, httpx.Recover(logger), httpx.RequestID, httpx.Log(logger), httpx.SecurityHeaders),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	cleanupPool = false
	cleanupRedis = false
	return &App{
		cfg:    cfg,
		logger: logger,
		pool:   pool,
		redis:  rdb,
		public: public,
		admin:  admin,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	defer a.pool.Close()
	defer func() { _ = a.redis.Close() }()

	errCh := make(chan error, 2)
	go func() {
		a.logger.Info("auth public listener started", "addr", a.cfg.PublicAddr)
		if err := a.public.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("public server: %w", err)
		}
	}()
	go func() {
		a.logger.Info("auth admin listener started", "addr", a.cfg.AdminAddr)
		if err := a.admin.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("admin server: %w", err)
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
		a.logger.Info("shutdown requested")
	case runErr = <-errCh:
		a.logger.Error("listener stopped", "error", runErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout)
	defer cancel()

	var shutdownErrs []error
	if err := a.public.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("shutdown public: %w", err))
	}
	if err := a.admin.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("shutdown admin: %w", err))
	}
	return errors.Join(append([]error{runErr}, shutdownErrs...)...)
}
