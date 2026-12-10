package proxy

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Computer-Hearing/auth-proxy/proxy/internal/config"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
)

type staticMatcher struct {
	host string
	path string
	rule *routes.Rule
}

func (m staticMatcher) Match(host, path string) (*routes.Rule, bool) {
	if host == m.host && strings.HasPrefix(path, m.path) {
		return m.rule, true
	}
	return nil, false
}

func (m staticMatcher) HasHost(host string) bool {
	if m.rule == nil || m.rule.Route.Host == "" {
		return false
	}
	return hostmatch.Match(hostmatch.Normalize(m.rule.Route.Host), hostmatch.Normalize(host))
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestDataRouteAuthorization(t *testing.T) {
	upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Seen-User-Id", r.Header.Get("X-Auth-User-Id"))
		w.Header().Set("X-Seen-Role", r.Header.Get("X-Auth-User-Role"))
		w.WriteHeader(http.StatusOK)
	})
	rule := &routes.Rule{
		Route: routes.Route{
			ID:            1,
			Host:          "app.example.com",
			Prefix:        "/api",
			AuthMethod:    routes.AuthSession,
			RequiredRoles: []string{"admin"},
			Enabled:       true,
		},
		Upstream: upstream,
	}
	handler, err := NewHandler(config.Config{
		AdminHost:          "admin.example.com",
		AuthPublicURL:      "https://auth.example.com",
		AuthAdminURL:       "http://127.0.0.1:1",
		ProxyAdminURL:      "http://127.0.0.1:1",
		CORSAllowedOrigins: []string{"https://portal.example.com"},
	}, testLogger(), staticMatcher{host: "app.example.com", path: "/api", rule: rule})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	cases := []struct {
		name   string
		userID string
		role   string
		status int
	}{
		{name: "admin", userID: "7", role: "admin", status: http.StatusOK},
		{name: "anonymous", status: http.StatusUnauthorized},
		{name: "wrong role", userID: "7", role: "user", status: http.StatusForbidden},
		{name: "bad role", userID: "7", role: "root", status: http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "https://app.example.com/api/users", nil)
			req.Header.Set("Accept", "application/json")
			if tc.userID != "" {
				req.Header.Set("X-Auth-User-Id", tc.userID)
				req.Header.Set("X-Auth-User-Role", tc.role)
			}
			rr := httptest.NewRecorder()
			handler.Handler().ServeHTTP(rr, req)
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", rr.Code, tc.status, rr.Body.String())
			}
			if tc.status == http.StatusOK {
				if got := rr.Header().Get("X-Seen-User-Id"); got != tc.userID {
					t.Fatalf("upstream user id = %q, want %q", got, tc.userID)
				}
				if got := rr.Header().Get("X-Seen-Role"); got != tc.role {
					t.Fatalf("upstream role = %q, want %q", got, tc.role)
				}
			}
		})
	}
}

func TestNoneRouteStripsIdentity(t *testing.T) {
	upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Auth-User-Id") != "" || r.Header.Get("X-Auth-User-Role") != "" {
			t.Error("identity headers leaked to auth_method=none upstream")
		}
		w.WriteHeader(http.StatusOK)
	})
	rule := &routes.Rule{
		Route:    routes.Route{ID: 2, Host: "public.example.com", Prefix: "/", AuthMethod: routes.AuthNone, Enabled: true},
		Upstream: upstream,
	}
	handler, err := NewHandler(config.Config{
		AdminHost:     "admin.example.com",
		AuthPublicURL: "https://auth.example.com",
		AuthAdminURL:  "http://127.0.0.1:1",
		ProxyAdminURL: "http://127.0.0.1:1",
	}, testLogger(), staticMatcher{host: "public.example.com", path: "/", rule: rule})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "https://public.example.com/", nil)
	req.Header.Set("X-Auth-User-Id", "999")
	req.Header.Set("X-Auth-User-Role", "superadmin")
	rr := httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestAdminSystemRoutes(t *testing.T) {
	var lastAuthPath, lastProxyPath string
	authAdmin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastAuthPath = r.URL.Path
		w.Header().Set("X-Seen-User-Id", r.Header.Get("X-Auth-User-Id"))
		w.WriteHeader(http.StatusOK)
	}))
	defer authAdmin.Close()
	proxyAdmin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastProxyPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer proxyAdmin.Close()

	handler, err := NewHandler(config.Config{
		AdminHost:          "admin.example.com",
		AuthPublicURL:      "https://auth.example.com",
		AuthAdminURL:       authAdmin.URL,
		ProxyAdminURL:      proxyAdmin.URL,
		CORSAllowedOrigins: []string{"https://portal.example.com"},
	}, testLogger(), staticMatcher{})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "https://admin.example.com/auth.v1.AdminService/ListUsers", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-User-Id", "1")
	req.Header.Set("X-Auth-User-Role", "admin")
	req.Header.Set("Origin", "https://portal.example.com")
	rr := httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("auth admin status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if lastAuthPath != "/auth.v1.AdminService/ListUsers" {
		t.Fatalf("auth admin path = %q", lastAuthPath)
	}
	if got := rr.Header().Get("X-Seen-User-Id"); got != "1" {
		t.Fatalf("forwarded user id = %q", got)
	}

	req = httptest.NewRequest(http.MethodPost, "https://admin.example.com/proxy.v1.AdminService/ListRoutes", strings.NewReader("{}"))
	req.Header.Set("X-Auth-User-Id", "1")
	req.Header.Set("X-Auth-User-Role", "superadmin")
	rr = httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("proxy admin status = %d, want 200", rr.Code)
	}
	if lastProxyPath != "/proxy.v1.AdminService/ListRoutes" {
		t.Fatalf("proxy admin path = %q", lastProxyPath)
	}
}

func TestAdminSystemRouteRequiresAdmin(t *testing.T) {
	handler, err := NewHandler(config.Config{
		AdminHost:          "admin.example.com",
		AuthPublicURL:      "https://auth.example.com",
		AuthAdminURL:       "http://127.0.0.1:1",
		ProxyAdminURL:      "http://127.0.0.1:1",
		CORSAllowedOrigins: []string{"https://portal.example.com"},
	}, testLogger(), staticMatcher{})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	for _, tc := range []struct {
		name   string
		role   string
		status int
	}{
		{name: "anonymous", status: http.StatusUnauthorized},
		{name: "user", role: "user", status: http.StatusForbidden},
		{name: "admin", role: "admin", status: http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://admin.example.com/auth.v1.AdminService/ListUsers", nil)
			req.Header.Set("Origin", "https://portal.example.com")
			if tc.role != "" {
				req.Header.Set("X-Auth-User-Id", "1")
				req.Header.Set("X-Auth-User-Role", tc.role)
			}
			rr := httptest.NewRecorder()
			handler.Handler().ServeHTTP(rr, req)
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", rr.Code, tc.status, rr.Body.String())
			}
			if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://portal.example.com" {
				t.Fatalf("CORS header = %q", got)
			}
		})
	}
}

func TestRedirectUsesLoginURL(t *testing.T) {
	rule := &routes.Rule{
		Route:    routes.Route{ID: 1, Host: "app.example.com", Prefix: "/", AuthMethod: routes.AuthSession, Enabled: true},
		Upstream: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	}
	handler, err := NewHandler(config.Config{
		AdminHost:     "admin.example.com",
		LoginURL:      "https://www.example.com/login?from=portal",
		AuthAdminURL:  "http://127.0.0.1:1",
		ProxyAdminURL: "http://127.0.0.1:1",
	}, testLogger(), staticMatcher{host: "app.example.com", path: "/", rule: rule})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "https://app.example.com/dashboard?tab=1", nil)
	req.Header.Set("Accept", "text/html")
	rr := httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302; body=%s", rr.Code, rr.Body.String())
	}
	want := "https://www.example.com/login?from=portal&next=https%3A%2F%2Fapp.example.com%2Fdashboard%3Ftab%3D1"
	if got := rr.Header().Get("Location"); got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
}

func TestTLSAsk(t *testing.T) {
	rule := &routes.Rule{
		Route:    routes.Route{ID: 1, Host: "*.example.com", Prefix: "/", AuthMethod: routes.AuthNone, Enabled: true},
		Upstream: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	}
	handler, err := NewHandler(config.Config{
		AdminHost:       "admin.example.com",
		LoginURL:        "https://www.example.com/login",
		AuthAdminURL:    "http://127.0.0.1:1",
		ProxyAdminURL:   "http://127.0.0.1:1",
		TLSAllowedHosts: []string{"*.example.com"},
	}, testLogger(), staticMatcher{rule: rule})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	cases := []struct {
		name   string
		method string
		domain string
		status int
	}{
		{name: "existing wildcard host", method: http.MethodGet, domain: "app.example.com", status: http.StatusOK},
		{name: "unknown host", method: http.MethodGet, domain: "other.test", status: http.StatusNotFound},
		{name: "not allowed by tls allowlist", method: http.MethodGet, domain: "a.b.example.com", status: http.StatusNotFound},
		{name: "missing domain", method: http.MethodGet, status: http.StatusBadRequest},
		{name: "wrong method", method: http.MethodPost, domain: "app.example.com", status: http.StatusMethodNotAllowed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := "/_caddy/ask"
			if tc.domain != "" {
				path += "?domain=" + tc.domain
			}
			req := httptest.NewRequest(tc.method, "http://proxy:5000"+path, nil)
			rr := httptest.NewRecorder()
			handler.Handler().ServeHTTP(rr, req)
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", rr.Code, tc.status, rr.Body.String())
			}
		})
	}
}

func TestTLSAskIgnoresCatchAllRoute(t *testing.T) {
	rule := &routes.Rule{
		Route:    routes.Route{ID: 1, Host: "", Prefix: "/", AuthMethod: routes.AuthNone, Enabled: true},
		Upstream: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	}
	handler, err := NewHandler(config.Config{
		LoginURL:      "https://www.example.com/login",
		AuthAdminURL:  "http://127.0.0.1:1",
		ProxyAdminURL: "http://127.0.0.1:1",
	}, testLogger(), staticMatcher{rule: rule})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "http://proxy:5000/_caddy/ask?domain=evil.test", nil)
	rr := httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body=%s", rr.Code, rr.Body.String())
	}
}

func TestAdminHostUnknownPathAndCORS(t *testing.T) {
	handler, err := NewHandler(config.Config{
		AdminHost:          "admin.example.com",
		AuthPublicURL:      "https://auth.example.com",
		AuthAdminURL:       "http://127.0.0.1:1",
		ProxyAdminURL:      "http://127.0.0.1:1",
		CORSAllowedOrigins: []string{"https://portal.example.com"},
	}, testLogger(), staticMatcher{})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "https://admin.example.com/other", nil)
	rr := httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}

	req = httptest.NewRequest(http.MethodOptions, "https://admin.example.com/proxy.v1.AdminService/ListRoutes", nil)
	req.Header.Set("Origin", "https://portal.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rr = httptest.NewRecorder()
	handler.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want 204", rr.Code)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://portal.example.com" {
		t.Fatalf("CORS header = %q", got)
	}
	if got := rr.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("credentials header = %q", got)
	}
}
