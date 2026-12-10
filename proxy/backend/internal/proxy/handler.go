package proxy

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/Computer-Hearing/auth-proxy/proxy/internal/config"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
)

const (
	authAdminPrefix  = "/auth.v1.AdminService/"
	proxyAdminPrefix = "/proxy.v1.AdminService/"
	tlsAskPath       = "/_caddy/ask"
)

type systemProxy struct {
	prefix  string
	handler *httputil.ReverseProxy
}

type routeMatcher interface {
	Match(host, path string) (*routes.Rule, bool)
	HasHost(host string) bool
}

type Handler struct {
	cfg       config.Config
	logger    *slog.Logger
	routes    routeMatcher
	adminHost string
	tlsHosts  hostmatch.Set
	system    []systemProxy
}

func NewHandler(cfg config.Config, logger *slog.Logger, matcher routeMatcher) (*Handler, error) {
	authAdmin, err := newSystemProxy(cfg.AuthAdminURL, logger)
	if err != nil {
		return nil, fmt.Errorf("auth admin proxy: %w", err)
	}
	proxyAdmin, err := newSystemProxy(cfg.ProxyAdminURL, logger)
	if err != nil {
		return nil, fmt.Errorf("proxy admin proxy: %w", err)
	}

	return &Handler{
		cfg:       cfg,
		logger:    logger,
		routes:    matcher,
		adminHost: hostmatch.Normalize(cfg.AdminHost),
		tlsHosts:  hostmatch.NewSet(cfg.TLSAllowedHosts...),
		system: []systemProxy{
			{prefix: authAdminPrefix, handler: authAdmin},
			{prefix: proxyAdminPrefix, handler: proxyAdmin},
		},
	}, nil
}

func (h *Handler) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("/", h)

	return httpx.Chain(mux,
		httpx.Recover(h.logger),
		httpx.RequestID,
		httpx.Log(h.logger),
		httpx.SecurityHeaders,
		httpx.CORS(h.cfg.CORSAllowedOrigins),
	)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == tlsAskPath {
		h.handleTLSAsk(w, r)
		return
	}

	host := hostmatch.Normalize(r.Host)

	if h.adminHost != "" && host == h.adminHost {
		if target, ok := h.systemRoute(r.URL.Path); ok {
			h.serveAdmin(w, r, target)
			return
		}
		httpx.WriteError(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	if h.adminHost == "" {
		if target, ok := h.systemRoute(r.URL.Path); ok {
			h.serveAdmin(w, r, target)
			return
		}
	}

	rule, ok := h.routes.Match(host, r.URL.Path)
	if !ok {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}

	ident, hasIdentity := identityFromHeaders(r)
	// Never forward client-supplied identity headers to a route that did not
	// authorize them. Caddy also strips them, but defense in depth is cheap.
	r.Header.Del("X-Auth-User-Id")
	r.Header.Del("X-Auth-User-Role")

	if !h.authorize(w, r, rule.Route, ident) {
		return
	}
	if rule.Route.AuthMethod == routes.AuthSession && hasIdentity {
		r.Header.Set("X-Auth-User-Id", fmt.Sprintf("%d", ident.UserID))
		r.Header.Set("X-Auth-User-Role", ident.Role)
	}

	rule.Upstream.ServeHTTP(w, r)
}

func (h *Handler) handleTLSAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		httpx.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	domain := hostmatch.Normalize(strings.TrimSpace(r.URL.Query().Get("domain")))
	if domain == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "domain is required")
		return
	}
	if len(h.tlsHosts.Patterns()) > 0 && !h.tlsHosts.Contains(domain) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "domain is not allowed")
		return
	}
	if h.routes == nil || !h.routes.HasHost(domain) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) serveAdmin(w http.ResponseWriter, r *http.Request, target *httputil.ReverseProxy) {
	ident, ok := identityFromHeaders(r)
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "admin authentication required")
		return
	}
	if !authz.IsAdmin(ident.Role) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "admin role required")
		return
	}

	// Re-set trusted headers so the internal admin listener sees exactly what
	// the proxy validated.
	r.Header.Set("X-Auth-User-Id", fmt.Sprintf("%d", ident.UserID))
	r.Header.Set("X-Auth-User-Role", ident.Role)
	target.ServeHTTP(w, r)
}

func (h *Handler) systemRoute(path string) (*httputil.ReverseProxy, bool) {
	for _, route := range h.system {
		if strings.HasPrefix(path, route.prefix) {
			return route.handler, true
		}
	}
	return nil, false
}

func newSystemProxy(rawTarget string, logger *slog.Logger) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(rawTarget)
	if err != nil {
		return nil, err
	}
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("admin proxy: target unreachable",
				"method", r.Method,
				"path", r.URL.Path,
				"target", target.String(),
				"request_id", r.Header.Get("X-Request-ID"),
				"error", err,
			)
			httpx.WriteError(w, http.StatusBadGateway, "bad_gateway", "admin service is unreachable")
		},
	}, nil
}
