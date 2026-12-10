package admin

import (
	"net/http"
	"testing"

	"github.com/Computer-Hearing/auth-proxy/shared/connectutil"
)

func TestCanManageRole(t *testing.T) {
	cases := []struct {
		actor  string
		target string
		want   bool
	}{
		{"admin", "user", true},
		{"admin", "admin", false},
		{"admin", "superadmin", false},
		{"superadmin", "user", true},
		{"superadmin", "admin", true},
		{"superadmin", "superadmin", true},
		{"user", "user", false},
		{"unknown", "user", false},
	}
	for _, tc := range cases {
		got := canManageRole(connectutil.Actor{Role: tc.actor}, tc.target)
		if got != tc.want {
			t.Errorf("canManageRole(%q, %q) = %v, want %v", tc.actor, tc.target, got, tc.want)
		}
	}
}

func TestValidLogin(t *testing.T) {
	for _, login := range []string{"abc", "admin", "user.name", "user_name", "user-name", "User123"} {
		if !validLogin(login) {
			t.Errorf("validLogin(%q) = false, want true", login)
		}
	}
	for _, login := range []string{"", "ab", "a b", "user@example.com", "user/name", "юзер"} {
		if validLogin(login) {
			t.Errorf("validLogin(%q) = true, want false", login)
		}
	}
}

func TestAuditMeta(t *testing.T) {
	header := make(http.Header)
	header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.1")
	header.Set("User-Agent", "test-agent")
	ip, ua := auditMeta(header)
	if ip != "203.0.113.7" {
		t.Fatalf("ip = %q", ip)
	}
	if ua != "test-agent" {
		t.Fatalf("ua = %q", ua)
	}
}
