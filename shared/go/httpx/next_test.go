package httpx

import (
	"testing"

	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
)

func TestSafeNextRelative(t *testing.T) {
	cases := []struct {
		next string
		want string
	}{
		{"/", "/"},
		{"/api/users", "/api/users"},
		{"/api/users?page=2", "/api/users?page=2"},
		{"/a/b:c", "/a/b:c"},
		{"/static/app.js?x=1:2", "/static/app.js?x=1:2"},
		{"", "/"},
		{"api/users", "/"},
		{"//evil.com", "/"},
		{"https://evil.com", "/"},
		{"/http://evil.com", "/"},
		{"/javascript:alert(1)", "/"},
		{"/:x", "/"},
	}
	for _, tc := range cases {
		if got := SafeNext(tc.next, nil); got != tc.want {
			t.Errorf("SafeNext(%q): got %q, want %q", tc.next, got, tc.want)
		}
	}
}

func TestSafeNextAbsolute(t *testing.T) {
	allowed := hostmatch.NewSet("gw.example.com", "*.example.com", "localhost")
	cases := []struct {
		next string
		want string
	}{
		{"https://grafana.example.com/d/abc?x=1", "https://grafana.example.com/d/abc?x=1"},
		{"https://gw.example.com/", "https://gw.example.com/"},
		{"http://localhost:5000/api", "http://localhost:5000/api"},
		{"https://evil.com/", "/"},
		{"https://user@grafana.example.com/", "/"},
		{"javascript://grafana.example.com/%0aalert(1)", "/"},
		{"ftp://grafana.example.com/", "/"},
		{"https:///path", "/"},
	}
	for _, tc := range cases {
		if got := SafeNext(tc.next, allowed.Contains); got != tc.want {
			t.Errorf("SafeNext(%q): got %q, want %q", tc.next, got, tc.want)
		}
	}
}
