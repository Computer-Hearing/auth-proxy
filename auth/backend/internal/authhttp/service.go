package authhttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Computer-Hearing/auth-proxy/auth/internal/config"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/session"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/users"
	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
	"github.com/Computer-Hearing/auth-proxy/shared/password"
)

type UserStore interface {
	GetByLogin(ctx context.Context, login string) (*users.User, error)
	GetByID(ctx context.Context, id int64) (*users.User, error)
	MarkLogin(ctx context.Context, id int64) error
}

type SessionStore interface {
	Create(ctx context.Context, userID int64, role string) (string, error)
	Get(ctx context.Context, sid string) (*session.Data, error)
	Delete(ctx context.Context, sid string) error
	DeleteUserSessions(ctx context.Context, userID int64) error
}

type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
	Reset(ctx context.Context, keys ...string)
}

type Service struct {
	cfg      config.Config
	logger   *slog.Logger
	users    UserStore
	sessions SessionStore
	limiter  Limiter

	dummyHash     string
	origins       map[string]struct{}
	redirectHosts hostmatch.Set
}

func New(cfg config.Config, logger *slog.Logger, repo UserStore, sessions SessionStore, limiter Limiter) (*Service, error) {
	publicURL, err := url.Parse(cfg.PublicBaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse PUBLIC_BASE_URL: %w", err)
	}

	dummyHash, err := password.Hash("bootstrap-dummy-password", cfg.Argon2)
	if err != nil {
		return nil, fmt.Errorf("create dummy password hash: %w", err)
	}

	origins := make(map[string]struct{}, len(cfg.CORSAllowedOrigins)+1)
	origins[publicURL.Scheme+"://"+publicURL.Host] = struct{}{}
	for _, origin := range cfg.CORSAllowedOrigins {
		origins[origin] = struct{}{}
	}

	return &Service{
		cfg:           cfg,
		logger:        logger,
		users:         repo,
		sessions:      sessions,
		limiter:       limiter,
		dummyHash:     dummyHash,
		origins:       origins,
		redirectHosts: hostmatch.NewSet(cfg.AllowedRedirectHosts...),
	}, nil
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/logout", s.handleLogout)
	mux.HandleFunc("GET /user/me", s.handleMe)
	mux.HandleFunc("GET /_caddy/auth", s.handleCaddyAuth)

	return httpx.Chain(mux,
		httpx.Recover(s.logger),
		httpx.RequestID,
		httpx.Log(s.logger),
		httpx.SecurityHeaders,
		httpx.CORS(s.cfg.CORSAllowedOrigins),
	)
}

func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Next     string `json:"next"`
}

type loginResponse struct {
	User       meResponse `json:"user"`
	RedirectTo string     `json:"redirect_to"`
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.originAllowed(r) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "origin is not allowed")
		return
	}

	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	login := strings.TrimSpace(req.Login)
	rawPassword := req.Password
	if login == "" || rawPassword == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "login and password are required")
		return
	}

	ipKey := "login:ip:" + httpx.ClientIP(r)
	userKey := "login:user:" + strings.ToLower(login)
	allowed, err := s.limiter.Allow(r.Context(), ipKey)
	if err != nil {
		s.logger.Error("login rate limit", "error", err)
		httpx.WriteError(w, http.StatusServiceUnavailable, "unavailable", "login is temporarily unavailable")
		return
	}
	if allowed {
		allowed, err = s.limiter.Allow(r.Context(), userKey)
		if err != nil {
			s.logger.Error("login rate limit", "error", err)
			httpx.WriteError(w, http.StatusServiceUnavailable, "unavailable", "login is temporarily unavailable")
			return
		}
	}
	if !allowed {
		w.Header().Set("Retry-After", "900")
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "too many login attempts")
		return
	}

	user, err := s.users.GetByLogin(r.Context(), login)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			_, _ = password.Verify(rawPassword, s.dummyHash)
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid login or password")
			return
		}
		s.logger.Error("lookup user", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	ok, err := password.Verify(rawPassword, user.PasswordHash)
	if err != nil {
		s.logger.Error("verify password", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	if !ok || user.Disabled {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid login or password")
		return
	}

	s.limiter.Reset(r.Context(), ipKey, userKey)

	sid, err := s.sessions.Create(r.Context(), user.ID, user.Role)
	if err != nil {
		s.logger.Error("create session", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	s.setSessionCookie(w, sid)
	if err := s.users.MarkLogin(r.Context(), user.ID); err != nil {
		s.logger.Warn("mark login", "error", err)
	}

	httpx.WriteJSON(w, http.StatusOK, loginResponse{
		User:       toMeResponse(user),
		RedirectTo: s.safeNext(req.Next),
	})
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !s.originAllowed(r) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "origin is not allowed")
		return
	}
	if !requireJSON(w, r) {
		return
	}
	if cookie, err := r.Cookie(s.cfg.Cookie.Name); err == nil {
		if err := s.sessions.Delete(r.Context(), cookie.Value); err != nil {
			s.logger.Error("delete session", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
			return
		}
	}
	s.clearSessionCookie(w)
	httpx.NoContent(w)
}

type meResponse struct {
	ID       int64  `json:"id"`
	Login    string `json:"login"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	RoleRank int    `json:"role_rank"`
}

func toMeResponse(user *users.User) meResponse {
	return meResponse{
		ID:       user.ID,
		Login:    user.Login,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     user.Role,
		RoleRank: user.RoleRank,
	}
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	sess, err := s.sessionFromRequest(r)
	if err != nil {
		if errors.Is(err, session.ErrNotFound) {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		s.logger.Error("read session", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	user, err := s.users.GetByID(r.Context(), sess.UserID)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			_ = s.sessions.Delete(r.Context(), sess.SID)
			s.clearSessionCookie(w)
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		s.logger.Error("load user", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	if user.Disabled || user.Role != sess.Role {
		_ = s.sessions.Delete(r.Context(), sess.SID)
		s.clearSessionCookie(w)
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toMeResponse(user))
}

func (s *Service) handleCaddyAuth(w http.ResponseWriter, r *http.Request) {
	sess, err := s.sessionFromRequest(r)
	if err != nil {
		if errors.Is(err, session.ErrNotFound) {
			w.WriteHeader(http.StatusOK)
			return
		}
		s.logger.Error("caddy auth session", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	w.Header().Set("X-Auth-User-Id", strconv.FormatInt(sess.UserID, 10))
	w.Header().Set("X-Auth-User-Role", sess.Role)
	w.WriteHeader(http.StatusOK)
}

type sessionContext struct {
	SID string
	*session.Data
}

func (s *Service) sessionFromRequest(r *http.Request) (*sessionContext, error) {
	cookie, err := r.Cookie(s.cfg.Cookie.Name)
	if err != nil {
		return nil, session.ErrNotFound
	}
	data, err := s.sessions.Get(r.Context(), cookie.Value)
	if err != nil {
		return nil, err
	}
	return &sessionContext{SID: cookie.Value, Data: data}, nil
}

func (s *Service) setSessionCookie(w http.ResponseWriter, sid string) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.Cookie.Name,
		Value:    sid,
		Path:     "/",
		Domain:   s.cfg.Cookie.Domain,
		HttpOnly: true,
		Secure:   s.cfg.Cookie.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.cfg.SessionTTL.Seconds()),
		Expires:  time.Now().Add(s.cfg.SessionTTL).UTC(),
	})
}

func (s *Service) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.Cookie.Name,
		Value:    "",
		Path:     "/",
		Domain:   s.cfg.Cookie.Domain,
		HttpOnly: true,
		Secure:   s.cfg.Cookie.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
}

func (s *Service) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	_, ok := s.origins[origin]
	return ok
}

func (s *Service) safeNext(next string) string {
	return httpx.SafeNext(next, s.redirectHosts.Contains)
}

func requireJSON(w http.ResponseWriter, r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httpx.WriteError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
		return false
	}
	return true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if !requireJSON(w, r) {
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return false
	}
	return true
}
