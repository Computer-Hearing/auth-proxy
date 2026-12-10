package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID           int64      `json:"id"`
	Login        string     `json:"login"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	PasswordHash string     `json:"-"`
	Role         string     `json:"role"`
	RoleRank     int        `json:"role_rank"`
	Disabled     bool       `json:"disabled"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const userSelect = `
SELECT u.id, u.login, u.email, u.full_name, u.password_hash,
       r.name, r.rank, u.disabled,
       u.created_at, u.updated_at, u.last_login_at
FROM auth.users u
JOIN auth.roles r ON r.id = u.role_id`

func (r *Repository) GetByLogin(ctx context.Context, login string) (*User, error) {
	return r.getOne(ctx, userSelect+` WHERE lower(u.login) = lower($1)`, login)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*User, error) {
	return r.getOne(ctx, userSelect+` WHERE u.id = $1`, id)
}

func (r *Repository) getOne(ctx context.Context, query string, arg any) (*User, error) {
	u, err := scanUser(r.pool.QueryRow(ctx, query, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	return u, nil
}

func (r *Repository) List(ctx context.Context, query string, limit, offset int) ([]User, int64, error) {
	where := ""
	args := make([]any, 0, 3)
	if query != "" {
		where = ` WHERE u.login ILIKE '%' || $1 || '%'
			OR u.email ILIKE '%' || $1 || '%'
			OR u.full_name ILIKE '%' || $1 || '%'`
		args = append(args, query)
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM auth.users u`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	args = append(args, limit, offset)
	listSQL := fmt.Sprintf(`%s%s ORDER BY u.id LIMIT $%d OFFSET $%d`, userSelect, where, limitPos, offsetPos)

	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	out := make([]User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		out = append(out, *u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return out, total, nil
}

func (r *Repository) Update(ctx context.Context, id int64, email, fullName, role string) (*User, error) {
	var roleID int64
	if err := r.pool.QueryRow(ctx, `SELECT id FROM auth.roles WHERE name = $1`, role).Scan(&roleID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("role %q not found", role)
		}
		return nil, fmt.Errorf("lookup role: %w", err)
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE auth.users
		SET email = $2, full_name = $3, role_id = $4, updated_at = now()
		WHERE id = $1`,
		id, email, fullName, roleID,
	)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) SetDisabled(ctx context.Context, id int64, disabled bool) (*User, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE auth.users SET disabled = $2, updated_at = now() WHERE id = $1`, id, disabled)
	if err != nil {
		return nil, fmt.Errorf("set user disabled: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM auth.users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) CountByRole(ctx context.Context, role string, activeOnly bool) (int64, error) {
	query := `SELECT count(*) FROM auth.users u JOIN auth.roles r ON r.id = u.role_id WHERE r.name = $1`
	if activeOnly {
		query += ` AND u.disabled = FALSE`
	}
	var n int64
	if err := r.pool.QueryRow(ctx, query, role).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users by role: %w", err)
	}
	return n, nil
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	var n int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM auth.users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

func (r *Repository) Create(ctx context.Context, login, email, fullName, passwordHash, role string) (*User, error) {
	var roleID int64
	if err := r.pool.QueryRow(ctx, `SELECT id FROM auth.roles WHERE name = $1`, role).Scan(&roleID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("role %q not found", role)
		}
		return nil, fmt.Errorf("lookup role: %w", err)
	}

	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO auth.users (login, email, full_name, password_hash, role_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		login, email, fullName, passwordHash, roleID,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE auth.users
		SET password_hash = $2, updated_at = now()
		WHERE id = $1`,
		id, passwordHash,
	)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) MarkLogin(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE auth.users SET last_login_at = now() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("mark login: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(s rowScanner) (*User, error) {
	var u User
	if err := s.Scan(
		&u.ID, &u.Login, &u.Email, &u.FullName, &u.PasswordHash,
		&u.Role, &u.RoleRank, &u.Disabled,
		&u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt,
	); err != nil {
		return nil, err
	}
	return &u, nil
}
