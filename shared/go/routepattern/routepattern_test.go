package routepattern

import "testing"

func TestParseAndMatch(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"/api/v1", "/api/v1", true},
		{"/api/v1", "/api/v1/users", true},
		{"/api/v1", "/api/v10", false},
		{"/api/v1", "/api/v2", false},
		{"/api/*/v1", "/api/admin/v1", true},
		{"/api/*/v1", "/api/admin/net/v1", false},
		{"/api/**/v1", "/api/admin/net/v1", true},
		{"/static/*.js", "/static/app.js", true},
		{"/static/*.js", "/static/js/app.js", false},
	}
	for _, tc := range cases {
		p, err := Parse(tc.pattern)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.pattern, err)
		}
		if got := p.Match(tc.path); got != tc.want {
			t.Errorf("Match(%q, %q): got %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

func TestParseRejectsBadPrefix(t *testing.T) {
	for _, prefix := range []string{"", "api/v1"} {
		if _, err := Parse(prefix); err == nil {
			t.Errorf("Parse(%q) expected error", prefix)
		}
	}
}
