package authhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Computer-Hearing/auth-proxy/auth/internal/config"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/session"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/users"
	"github.com/Computer-Hearing/auth-proxy/shared/password"
)

type fakeUsers struct {
	byLogin map[string]*users.User
	byID    map[int64]*users.User
}

func (f *fakeUsers) GetByLogin(_ context.Context, login string) (*users.User, error) {
	u, ok := f.byLogin[strings.ToLower(login)]
	if !ok {
		return nil, users.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (*users.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, users.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) MarkLogin(_ context.Context, _ int64) error { return nil }

type fakeSessions struct {
	data map[string]*session.Data
	next int
}

func newFakeSessions() *fakeSessions {
	return &fakeSessions{data: make(map[string]*session.Data)}
}

func (f *fakeSessions) Create(_ context.Context, userID int64, role string) (string, error) {
	f.next++
	sid := fmt.Sprintf("sid-%d", f.next)
	f.data[sid] = &session.Data{
		UserID:    userID,
		Role:      role,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(2 * time.Hour),
	}
	return sid, nil
}

func (f *fakeSessions) Get(_ context.Context, sid string) (*session.Data, error) {
	d, ok := f.data[sid]
	if !ok {
		return nil, session.ErrNotFound
	}
	return d, nil
}

func (f *fakeSessions) Delete(_ context.Context, sid string) error {
	delete(f.data, sid)
	return nil
}

func (f *fakeSessions) DeleteUserSessions(_ context.Context, userID int64) error {
	for sid, d := range f.data {
		if d.UserID == userID {
			delete(f.data, sid)
		}
	}
	return nil
}

type fakeLimiter struct {
	allowed bool
	err     error
	resets  []string
}

func (f *fakeLimiter) Allow(_ context.Context, _ string) (bool, error) {
	return f.allowed, f.err
}

func (f *fakeLimiter) Reset(_ context.Context, keys ...string) {
	f.resets = append(f.resets, keys...)
}

func testConfig() config.Config {
	return config.Config{
		Env:           "test",
		PublicBaseURL: "http://localhost:6000",
		SessionTTL:    2 * time.Hour,
		Cookie:        config.CookieConfig{Name: "sid", Domain: ".example.com"},
		CORSAllowedOrigins: []string{
			"https://portal.example.com",
		},
		AllowedRedirectHosts: []string{"localhost", "example.com", "*.example.com"},
		Argon2: password.Params{
			Memory:     8 * 1024,
			Iterations: 1,
			Threads:    1,
			SaltLength: 16,
			KeyLength:  32,
		},
	}
}

func testService(t *testing.T, cfg config.Config, repo *fakeUsers, sessions *fakeSessions, limiter *fakeLimiter) *Service {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc, err := New(cfg, logger, repo, sessions, limiter)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return svc
}

func jsonRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func makeUser(t *testing.T, id int64, login, raw string) *users.User {
	t.Helper()
	hash, err := password.Hash(raw, password.Params{
		Memory:     8 * 1024,
		Iterations: 1,
		Threads:    1,
		SaltLength: 16,
		KeyLength:  32,
	})
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	return &users.User{
		ID:           id,
		Login:        login,
		Role:         "admin",
		RoleRank:     20,
		PasswordHash: hash,
	}
}

func TestLoginMeCaddyLogout(t *testing.T) {
	user := makeUser(t, 1, "alice", "correct-password")
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"alice": user},
		byID:    map[int64]*users.User{1: user},
	}
	sessions := newFakeSessions()
	limiter := &fakeLimiter{allowed: true}
	svc := testService(t, testConfig(), repo, sessions, limiter)
	handler := svc.Handler()

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "alice",
		Password: "correct-password",
		Next:     "https://app.example.com/dashboard",
	}))
	if rr.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var response loginResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if response.RedirectTo != "https://app.example.com/dashboard" {
		t.Fatalf("redirect_to = %q", response.RedirectTo)
	}
	if response.User.Login != "alice" || response.User.Role != "admin" {
		t.Fatalf("unexpected user: %+v", response.User)
	}
	if strings.Contains(rr.Body.String(), "must_change_password") {
		t.Fatalf("login response still contains must_change_password: %s", rr.Body.String())
	}

	cookies := rr.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login did not set a cookie")
	}
	cookie := cookies[0]
	if cookie.Name != "sid" || cookie.Value == "" {
		t.Fatalf("unexpected cookie: %+v", cookie)
	}
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie flags = HttpOnly:%v SameSite:%v", cookie.HttpOnly, cookie.SameSite)
	}
	if cookie.Domain != "example.com" {
		t.Fatalf("cookie domain = %q", cookie.Domain)
	}
	if cookie.MaxAge != int((2 * time.Hour).Seconds()) {
		t.Fatalf("cookie max age = %d", cookie.MaxAge)
	}

	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/user/me", nil)
	req.AddCookie(cookie)
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("me status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"login":"alice"`) {
		t.Fatalf("me body = %s", rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "must_change_password") {
		t.Fatalf("me response still contains must_change_password: %s", rr.Body.String())
	}

	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/_caddy/auth", nil)
	req.AddCookie(cookie)
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("caddy auth status = %d, want 200", rr.Code)
	}
	if got := rr.Header().Get("X-Auth-User-Id"); got != "1" {
		t.Fatalf("X-Auth-User-Id = %q, want 1", got)
	}
	if got := rr.Header().Get("X-Auth-User-Role"); got != "admin" {
		t.Fatalf("X-Auth-User-Role = %q, want admin", got)
	}

	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/logout", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", rr.Code)
	}
	if _, ok := sessions.data[cookie.Value]; ok {
		t.Fatal("session still exists after logout")
	}
	if len(limiter.resets) != 2 {
		t.Fatalf("limiter resets = %v, want ip and user keys", limiter.resets)
	}
}

func TestLoginValidationAndOrigin(t *testing.T) {
	user := makeUser(t, 2, "carol", "correct-password")
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"carol": user},
		byID:    map[int64]*users.User{2: user},
	}
	svc := testService(t, testConfig(), repo, newFakeSessions(), &fakeLimiter{allowed: true})
	handler := svc.Handler()

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "carol",
		Password: "wrong-password",
	}))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("bad password status = %d, want 401", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `"code":"invalid_credentials"`) {
		t.Fatalf("bad password body = %s", rr.Body.String())
	}

	req := jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "carol",
		Password: "correct-password",
	})
	req.Header.Set("Origin", "https://evil.example")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("bad origin status = %d, want 403", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"login":"carol","password":"correct-password"}`))
	req.Header.Set("Content-Type", "text/plain")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("bad content type status = %d, want 415", rr.Code)
	}

	req = jsonRequest(t, http.MethodPost, "/api/login", loginRequest{Login: "carol"})
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing password status = %d, want 400", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("logout without JSON status = %d, want 415", rr.Code)
	}
}

func TestLoginRejectsDisabledUser(t *testing.T) {
	user := makeUser(t, 3, "dave", "correct-password")
	user.Disabled = true
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"dave": user},
		byID:    map[int64]*users.User{3: user},
	}
	svc := testService(t, testConfig(), repo, newFakeSessions(), &fakeLimiter{allowed: true})

	rr := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rr, jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "dave",
		Password: "correct-password",
	}))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}
}

func TestLoginRateLimited(t *testing.T) {
	user := makeUser(t, 4, "erin", "correct-password")
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"erin": user},
		byID:    map[int64]*users.User{4: user},
	}
	svc := testService(t, testConfig(), repo, newFakeSessions(), &fakeLimiter{allowed: false})

	rr := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rr, jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "erin",
		Password: "correct-password",
	}))
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rr.Code)
	}
	if got := rr.Header().Get("Retry-After"); got != "900" {
		t.Fatalf("Retry-After = %q, want 900", got)
	}
}

func TestLoginNextIsSanitized(t *testing.T) {
	user := makeUser(t, 5, "frank", "correct-password")
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"frank": user},
		byID:    map[int64]*users.User{5: user},
	}
	svc := testService(t, testConfig(), repo, newFakeSessions(), &fakeLimiter{allowed: true})

	rr := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rr, jsonRequest(t, http.MethodPost, "/api/login", loginRequest{
		Login:    "frank",
		Password: "correct-password",
		Next:     "https://evil.example/steal",
	}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var response loginResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.RedirectTo != "/" {
		t.Fatalf("redirect_to = %q, want /", response.RedirectTo)
	}
}

func TestCaddyAuthAnonymousAndAuthenticated(t *testing.T) {
	user := makeUser(t, 6, "grace", "correct-password")
	repo := &fakeUsers{
		byLogin: map[string]*users.User{"grace": user},
		byID:    map[int64]*users.User{6: user},
	}
	sessions := newFakeSessions()
	svc := testService(t, testConfig(), repo, sessions, &fakeLimiter{allowed: true})

	rr := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/_caddy/auth", nil))
	if rr.Code != http.StatusOK || rr.Header().Get("X-Auth-User-Id") != "" {
		t.Fatalf("anonymous caddy auth: status=%d headers=%v", rr.Code, rr.Header())
	}

	sid, err := sessions.Create(context.Background(), 6, "admin")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/_caddy/auth", nil)
	req.AddCookie(&http.Cookie{Name: "sid", Value: sid})
	svc.Handler().ServeHTTP(rr, req)
	if got := rr.Header().Get("X-Auth-User-Id"); got != "6" {
		t.Fatalf("X-Auth-User-Id = %q, want 6", got)
	}
	if got := rr.Header().Get("X-Auth-User-Role"); got != "admin" {
		t.Fatalf("X-Auth-User-Role = %q, want admin", got)
	}
}

func TestHtmlRoutesAreGone(t *testing.T) {
	repo := &fakeUsers{
		byLogin: map[string]*users.User{},
		byID:    map[int64]*users.User{},
	}
	svc := testService(t, testConfig(), repo, newFakeSessions(), &fakeLimiter{allowed: true})

	for _, path := range []string{"/", "/login", "/password"} {
		rr := httptest.NewRecorder()
		svc.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", path, rr.Code)
		}
	}
}
