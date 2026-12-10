package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNotFound = errors.New("session not found")

type Data struct {
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

func New(rdb *redis.Client, ttl time.Duration) *Store {
	return &Store{rdb: rdb, ttl: ttl}
}

func (s *Store) Create(ctx context.Context, userID int64, role string) (string, error) {
	sid, err := newSessionID()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	data := Data{
		UserID:    userID,
		Role:      role,
		CreatedAt: now,
		ExpiresAt: now.Add(s.ttl),
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("marshal session: %w", err)
	}

	key := s.sessionKey(sid)
	userKey := s.userKey(userID)
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, key, payload, s.ttl)
	pipe.SAdd(ctx, userKey, hashSessionID(sid))
	pipe.Expire(ctx, userKey, s.ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return sid, nil
}

func (s *Store) Get(ctx context.Context, sid string) (*Data, error) {
	if sid == "" {
		return nil, ErrNotFound
	}
	payload, err := s.rdb.Get(ctx, s.sessionKey(sid)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	var data Data
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("decode session: %w", err)
	}
	if !data.ExpiresAt.IsZero() && time.Now().UTC().After(data.ExpiresAt) {
		_ = s.Delete(ctx, sid)
		return nil, ErrNotFound
	}
	return &data, nil
}

func (s *Store) Delete(ctx context.Context, sid string) error {
	if sid == "" {
		return nil
	}
	payload, err := s.rdb.Get(ctx, s.sessionKey(sid)).Bytes()
	if err == nil {
		var data Data
		if json.Unmarshal(payload, &data) == nil && data.UserID != 0 {
			_ = s.rdb.SRem(ctx, s.userKey(data.UserID), hashSessionID(sid)).Err()
		}
	} else if !errors.Is(err, redis.Nil) {
		return fmt.Errorf("read session before delete: %w", err)
	}
	if err := s.rdb.Del(ctx, s.sessionKey(sid)).Err(); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) error {
	userKey := s.userKey(userID)
	hashes, err := s.rdb.SMembers(ctx, userKey).Result()
	if err != nil {
		return fmt.Errorf("list user sessions: %w", err)
	}
	if len(hashes) > 0 {
		pipe := s.rdb.TxPipeline()
		for _, h := range hashes {
			pipe.Del(ctx, s.sessionKeyByHash(h))
		}
		pipe.Del(ctx, userKey)
		if _, err := pipe.Exec(ctx); err != nil {
			return fmt.Errorf("delete user sessions: %w", err)
		}
		return nil
	}
	if err := s.rdb.Del(ctx, userKey).Err(); err != nil {
		return fmt.Errorf("delete user session set: %w", err)
	}
	return nil
}

func (s *Store) sessionKey(sid string) string {
	return s.sessionKeyByHash(hashSessionID(sid))
}

func (s *Store) sessionKeyByHash(hash string) string {
	return "auth:sess:" + hash
}

func (s *Store) userKey(userID int64) string {
	return fmt.Sprintf("auth:user:%d:sessions", userID)
}

func newSessionID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate session id: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func hashSessionID(sid string) string {
	sum := sha256.Sum256([]byte(sid))
	return hex.EncodeToString(sum[:])
}
