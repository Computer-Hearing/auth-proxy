package routes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("route not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const routeColumns = `
id, host, prefix, target, redirect, strip_first_prefix, auth_method,
required_roles, enabled, priority, created_at, updated_at`

func (r *Repository) Get(ctx context.Context, id int64) (*Route, error) {
	row := r.pool.QueryRow(ctx, `SELECT`+routeColumns+` FROM proxy.proxy_routes WHERE id = $1`, id)
	route, err := scanRoute(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get route: %w", err)
	}
	return route, nil
}

func (r *Repository) List(ctx context.Context, query string, limit, offset int) ([]Route, int64, error) {
	where := ""
	args := make([]any, 0, 3)
	if query != "" {
		where = ` WHERE host ILIKE '%' || $1 || '%'
			OR prefix ILIKE '%' || $1 || '%'
			OR target ILIKE '%' || $1 || '%'`
		args = append(args, query)
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM proxy.proxy_routes`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count routes: %w", err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	args = append(args, limit, offset)
	listSQL := fmt.Sprintf(`SELECT%s FROM proxy.proxy_routes%s
		ORDER BY priority DESC, host ASC, prefix ASC, id ASC
		LIMIT $%d OFFSET $%d`, routeColumns, where, limitPos, offsetPos)

	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list routes: %w", err)
	}
	defer rows.Close()

	out := make([]Route, 0)
	for rows.Next() {
		route, err := scanRoute(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan route: %w", err)
		}
		out = append(out, *route)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate routes: %w", err)
	}
	return out, total, nil
}

func (r *Repository) ListEnabled(ctx context.Context) ([]Route, error) {
	rows, err := r.pool.Query(ctx, `SELECT`+routeColumns+` FROM proxy.proxy_routes
		WHERE enabled = TRUE
		ORDER BY priority DESC, host ASC, prefix ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list enabled routes: %w", err)
	}
	defer rows.Close()

	out := make([]Route, 0)
	for rows.Next() {
		route, err := scanRoute(rows)
		if err != nil {
			return nil, fmt.Errorf("scan enabled route: %w", err)
		}
		out = append(out, *route)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate enabled routes: %w", err)
	}
	return out, nil
}

func (r *Repository) Create(ctx context.Context, route Route) (*Route, error) {
	row := r.pool.QueryRow(ctx, `INSERT INTO proxy.proxy_routes
		(host, prefix, target, redirect, strip_first_prefix, auth_method, required_roles, enabled, priority)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING`+routeColumns,
		route.Host, route.Prefix, route.Target, route.Redirect, route.StripFirstPrefix,
		string(route.AuthMethod), route.RequiredRoles, route.Enabled, route.Priority,
	)
	created, err := scanRoute(row)
	if err != nil {
		return nil, fmt.Errorf("create route: %w", err)
	}
	return created, nil
}

func (r *Repository) Update(ctx context.Context, route Route) (*Route, error) {
	row := r.pool.QueryRow(ctx, `UPDATE proxy.proxy_routes SET
		host = $2, prefix = $3, target = $4, redirect = $5, strip_first_prefix = $6,
		auth_method = $7, required_roles = $8, enabled = $9, priority = $10,
		updated_at = now()
		WHERE id = $1
		RETURNING`+routeColumns,
		route.ID, route.Host, route.Prefix, route.Target, route.Redirect, route.StripFirstPrefix,
		string(route.AuthMethod), route.RequiredRoles, route.Enabled, route.Priority,
	)
	updated, err := scanRoute(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update route: %w", err)
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM proxy.proxy_routes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete route: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRoute(s rowScanner) (*Route, error) {
	var route Route
	var method string
	var createdAt, updatedAt time.Time
	if err := s.Scan(
		&route.ID, &route.Host, &route.Prefix, &route.Target,
		&route.Redirect, &route.StripFirstPrefix, &method,
		&route.RequiredRoles, &route.Enabled, &route.Priority,
		&createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	route.AuthMethod = AuthMethod(method)
	route.CreatedAt = createdAt
	route.UpdatedAt = updatedAt
	return &route, nil
}
