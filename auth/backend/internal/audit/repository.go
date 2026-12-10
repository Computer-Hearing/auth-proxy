package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Entry struct {
	ID        int64
	ActorID   int64
	Action    string
	Entity    string
	EntityID  string
	IP        string
	UserAgent string
	CreatedAt time.Time
}

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Write(ctx context.Context, actorID int64, action, entity, entityID string, before, after any, ip, userAgent string) error {
	beforeJSON, err := marshalMaybe(before)
	if err != nil {
		return fmt.Errorf("marshal audit before: %w", err)
	}
	afterJSON, err := marshalMaybe(after)
	if err != nil {
		return fmt.Errorf("marshal audit after: %w", err)
	}
	var actor any
	if actorID > 0 {
		actor = actorID
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO auth.audit_log (actor_id, action, entity, entity_id, before, after, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::inet, $8)`,
		actor, action, entity, entityID, beforeJSON, afterJSON, ip, userAgent,
	)
	if err != nil {
		return fmt.Errorf("write audit log: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context, limit, offset int, entity, entityID string) ([]Entry, int64, error) {
	where := ""
	args := make([]any, 0, 4)
	if entity != "" {
		args = append(args, entity)
		where += fmt.Sprintf(" AND entity = $%d", len(args))
	}
	if entityID != "" {
		args = append(args, entityID)
		where += fmt.Sprintf(" AND entity_id = $%d", len(args))
	}
	if where != "" {
		where = " WHERE " + where[5:]
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM auth.audit_log`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit log: %w", err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	args = append(args, limit, offset)
	query := fmt.Sprintf(`SELECT id, COALESCE(actor_id, 0), action, entity, entity_id,
		COALESCE(ip::text, ''), user_agent, created_at
		FROM auth.audit_log%s ORDER BY id DESC LIMIT $%d OFFSET $%d`, where, limitPos, offsetPos)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit log: %w", err)
	}
	defer rows.Close()

	out := make([]Entry, 0)
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.Entity, &e.EntityID, &e.IP, &e.UserAgent, &e.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan audit log: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate audit log: %w", err)
	}
	return out, total, nil
}

func marshalMaybe(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}
