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

	proxyv1connect "github.com/Computer-Hearing/auth-proxy/contracts/gen/go/proxy/v1/proxyv1connect"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/admin"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/config"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/db"
	proxyhttp "github.com/Computer-Hearing/auth-proxy/proxy/internal/proxy"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/connectutil"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
	"github.com/Computer-Hearing/auth-proxy/shared/postgres"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
	data   *http.Server
	admin  *http.Server
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	pool, err := postgres.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			pool.Close()
		}
	}()

	if err := postgres.Migrate(ctx, pool, db.Migrations, "migrations", "proxy"); err != nil {
		return nil, err
	}

	repo := routes.NewRepository(pool)
	builder := func(route routes.Route) (http.Handler, error) {
		return proxyhttp.New(route, logger)
	}
	manager, err := routes.NewManager(ctx, repo, builder, logger)
	if err != nil {
		return nil, err
	}

	dataHandler, err := proxyhttp.NewHandler(cfg, logger, manager)
	if err != nil {
		return nil, err
	}
	dataServer := &http.Server{
		Addr:              cfg.DataAddr,
		Handler:           dataHandler.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	adminService := admin.NewService(repo, manager, logger)
	adminPath, adminHandler := proxyv1connect.NewAdminServiceHandler(
		adminService,
		connect.WithInterceptors(connectutil.UnaryInterceptor(string(authz.RoleAdmin))),
	)
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	adminMux.Handle(adminPath, adminHandler)
	adminServer := &http.Server{
		Addr:              cfg.AdminAddr,
		Handler:           httpx.Chain(adminMux, httpx.Recover(logger), httpx.RequestID, httpx.Log(logger), httpx.SecurityHeaders),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	cleanup = false
	return &App{
		cfg:    cfg,
		logger: logger,
		pool:   pool,
		data:   dataServer,
		admin:  adminServer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	defer a.pool.Close()

	errCh := make(chan error, 2)
	go func() {
		a.logger.Info("proxy data listener started", "addr", a.cfg.DataAddr)
		if err := a.data.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("data server: %w", err)
		}
	}()
	go func() {
		a.logger.Info("proxy admin listener started", "addr", a.cfg.AdminAddr)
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
	if err := a.data.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("shutdown data: %w", err))
	}
	if err := a.admin.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		shutdownErrs = append(shutdownErrs, fmt.Errorf("shutdown admin: %w", err))
	}
	return errors.Join(append([]error{runErr}, shutdownErrs...)...)
}
