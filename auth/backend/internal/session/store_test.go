package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestStore(t *testing.T) (*Store, *miniredis.Miniredis) {
	t.Helper()
	srv := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return New(client, 2*time.Hour), srv
}

func TestCreateGetDelete(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	sid, err := store.Create(ctx, 42, "admin")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sid == "" {
		t.Fatal("Create returned empty sid")
	}

	data, err := store.Get(ctx, sid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if data.UserID != 42 || data.Role != "admin" {
		t.Fatalf("unexpected session data: %+v", data)
	}

	if err := store.Delete(ctx, sid); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Get(ctx, sid); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete: got %v, want ErrNotFound", err)
	}
}

func TestExpiry(t *testing.T) {
	store, srv := newTestStore(t)
	ctx := context.Background()

	sid, err := store.Create(ctx, 7, "user")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	srv.FastForward(2*time.Hour + time.Second)
	if _, err := store.Get(ctx, sid); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after TTL: got %v, want ErrNotFound", err)
	}
}

func TestDeleteUserSessions(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	first, err := store.Create(ctx, 9, "user")
	if err != nil {
		t.Fatalf("Create first: %v", err)
	}
	second, err := store.Create(ctx, 9, "user")
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	other, err := store.Create(ctx, 10, "user")
	if err != nil {
		t.Fatalf("Create other: %v", err)
	}

	if err := store.DeleteUserSessions(ctx, 9); err != nil {
		t.Fatalf("DeleteUserSessions: %v", err)
	}
	for _, sid := range []string{first, second} {
		if _, err := store.Get(ctx, sid); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get after DeleteUserSessions: got %v, want ErrNotFound", err)
		}
	}
	if _, err := store.Get(ctx, other); err != nil {
		t.Fatalf("other user's session should survive: %v", err)
	}
}
