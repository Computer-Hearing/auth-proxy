package connectutil

import (
	"net/http"
	"testing"
)

func TestActorFromHeader(t *testing.T) {
	header := make(http.Header)
	header.Set("X-Auth-User-Id", "42")
	header.Set("X-Auth-User-Role", "admin")
	actor, err := ActorFromHeader(header)
	if err != nil {
		t.Fatalf("ActorFromHeader: %v", err)
	}
	if actor.ID != 42 || actor.Role != "admin" {
		t.Fatalf("actor = %+v", actor)
	}
}

func TestActorFromHeaderRejectsBadValues(t *testing.T) {
	cases := []http.Header{
		{},
		{"X-Auth-User-Id": {"0"}, "X-Auth-User-Role": {"admin"}},
		{"X-Auth-User-Id": {"x"}, "X-Auth-User-Role": {"admin"}},
		{"X-Auth-User-Id": {"1"}, "X-Auth-User-Role": {"root"}},
	}
	for _, header := range cases {
		if _, err := ActorFromHeader(header); err == nil {
			t.Errorf("ActorFromHeader(%v) expected error", header)
		}
	}
}
