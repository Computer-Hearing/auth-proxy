package routes

import (
	"net/http"
	"testing"
)

func TestRouteValidate(t *testing.T) {
	valid := Route{
		Host:          "app.example.com",
		Prefix:        "/api",
		Target:        "http://app:8080",
		AuthMethod:    AuthSession,
		RequiredRoles: []string{"user", "admin"},
		Enabled:       true,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid route: %v", err)
	}

	cases := []struct {
		name  string
		route Route
	}{
		{name: "bad prefix", route: Route{Prefix: "api", Target: "http://app", AuthMethod: AuthSession}},
		{name: "bad target", route: Route{Prefix: "/api", Target: "app", AuthMethod: AuthSession}},
		{name: "userinfo target", route: Route{Prefix: "/api", Target: "http://u:p@app", AuthMethod: AuthSession}},
		{name: "bad auth method", route: Route{Prefix: "/api", Target: "http://app", AuthMethod: "jwt"}},
		{name: "none with roles", route: Route{Prefix: "/api", Target: "http://app", AuthMethod: AuthNone, RequiredRoles: []string{"admin"}}},
		{name: "unknown role", route: Route{Prefix: "/api", Target: "http://app", AuthMethod: AuthSession, RequiredRoles: []string{"root"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.route.Validate(); err == nil {
				t.Fatalf("Validate(%+v) expected error", tc.route)
			}
		})
	}
}

func TestEngineMatchPriority(t *testing.T) {
	build := func(route Route) (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), nil
	}
	engine, err := NewEngine([]Route{
		{ID: 1, Host: "", Prefix: "/api", Target: "http://any", AuthMethod: AuthNone, Enabled: true, Priority: 0},
		{ID: 2, Host: "*.example.com", Prefix: "/api", Target: "http://wild", AuthMethod: AuthNone, Enabled: true, Priority: 0},
		{ID: 3, Host: "app.example.com", Prefix: "/api", Target: "http://exact", AuthMethod: AuthNone, Enabled: true, Priority: 0},
		{ID: 4, Host: "app.example.com", Prefix: "/api/admin", Target: "http://long", AuthMethod: AuthNone, Enabled: true, Priority: 0},
		{ID: 5, Host: "app.example.com", Prefix: "/api/priority", Target: "http://priority", AuthMethod: AuthNone, Enabled: true, Priority: 10},
	}, build)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	cases := []struct {
		host string
		path string
		want int64
	}{
		{host: "app.example.com", path: "/api", want: 3},
		{host: "app.example.com", path: "/api/admin", want: 4},
		{host: "app.example.com", path: "/api/priority", want: 5},
		{host: "other.example.com", path: "/api", want: 2},
		{host: "unrelated.test", path: "/api", want: 1},
		{host: "app.example.com", path: "/other", want: 0},
	}
	for _, tc := range cases {
		rule, ok := engine.Match(tc.host, tc.path)
		if tc.want == 0 {
			if ok {
				t.Errorf("Match(%q,%q) = %d, want no match", tc.host, tc.path, rule.Route.ID)
			}
			continue
		}
		if !ok {
			t.Errorf("Match(%q,%q) = no match, want %d", tc.host, tc.path, tc.want)
			continue
		}
		if rule.Route.ID != tc.want {
			t.Errorf("Match(%q,%q) = %d, want %d", tc.host, tc.path, rule.Route.ID, tc.want)
		}
	}
}

func TestEngineHasHostIgnoresCatchAll(t *testing.T) {
	build := func(route Route) (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), nil
	}
	engine, err := NewEngine([]Route{
		{ID: 1, Host: "", Prefix: "/", Target: "http://any", AuthMethod: AuthNone, Enabled: true},
		{ID: 2, Host: "*.example.com", Prefix: "/", Target: "http://wild", AuthMethod: AuthNone, Enabled: true},
		{ID: 3, Host: "app.example.com", Prefix: "/api", Target: "http://exact", AuthMethod: AuthNone, Enabled: true},
	}, build)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	for _, host := range []string{"app.example.com", "other.example.com"} {
		if !engine.HasHost(host) {
			t.Errorf("HasHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"", "unrelated.test", "a.b.example.com", "example.com"} {
		if engine.HasHost(host) {
			t.Errorf("HasHost(%q) = true, want false", host)
		}
	}
}
