package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Computer-Hearing/auth-proxy/auth/internal/users"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/password"
)

// EnsureAdmin creates the first superadmin when the users table is empty.
// The random password is printed exactly once, at creation time.
func EnsureAdmin(ctx context.Context, pool *pgxpool.Pool, repo *users.Repository, params password.Params, login string, logger *slog.Logger) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire bootstrap connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext('auth_bootstrap_admin')::bigint)`); err != nil {
		return fmt.Errorf("acquire bootstrap lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock(hashtext('auth_bootstrap_admin')::bigint)`)
	}()

	count, err := repo.Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	rawPassword, err := password.Random(24)
	if err != nil {
		return err
	}
	hash, err := password.Hash(rawPassword, params)
	if err != nil {
		return err
	}
	user, err := repo.Create(ctx, login, "", "", hash, string(authz.RoleSuperadmin))
	if err != nil {
		return fmt.Errorf("create bootstrap admin: %w", err)
	}

	logger.Warn("bootstrap admin created; change the password in the admin panel",
		"login", user.Login,
		"password", rawPassword,
		"user_id", user.ID,
	)
	return nil
}
