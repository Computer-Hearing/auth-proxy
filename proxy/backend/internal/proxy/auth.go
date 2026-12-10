package proxy

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
)

type identity struct {
	UserID int64
	Role   string
}

func identityFromHeaders(r *http.Request) (identity, bool) {
	rawID := strings.TrimSpace(r.Header.Get("X-Auth-User-Id"))
	role := strings.TrimSpace(r.Header.Get("X-Auth-User-Role"))
	if rawID == "" || role == "" {
		return identity{}, false
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return identity{}, false
	}
	if _, ok := authz.RankOf(role); !ok {
		return identity{}, false
	}
	return identity{UserID: id, Role: role}, true
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request, route routes.Route, ident identity) bool {
	switch route.AuthMethod {
	case routes.AuthNone:
		return true
	case routes.AuthSession:
		if ident.UserID == 0 {
			h.redirectOrUnauthorized(w, r)
			return false
		}
		if len(route.RequiredRoles) > 0 && !roleAllowed(route.RequiredRoles, ident.Role) {
			h.forbidden(w, r, ident.Role)
			return false
		}
		return true
	default:
		h.forbidden(w, r, ident.Role)
		return false
	}
}

func roleAllowed(required []string, role string) bool {
	for _, allowed := range required {
		if allowed == role {
			return true
		}
	}
	return false
}

func (h *Handler) redirectOrUnauthorized(w http.ResponseWriter, r *http.Request) {
	if acceptsHTML(r) {
		h.redirectToAuth(w, r)
		return
	}
	httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
}

func (h *Handler) redirectToAuth(w http.ResponseWriter, r *http.Request) {
	loginURL, err := url.Parse(h.cfg.LoginURL)
	if err != nil || loginURL.Scheme == "" || loginURL.Host == "" {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "login URL is not configured")
		return
	}
	query := loginURL.Query()
	query.Set("next", requestURL(r))
	loginURL.RawQuery = query.Encode()
	http.Redirect(w, r, loginURL.String(), http.StatusFound)
}

func (h *Handler) forbidden(w http.ResponseWriter, r *http.Request, role string) {
	if acceptsHTML(r) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(forbiddenHTML))
		if h.logger != nil {
			h.logger.Debug("route denied", "path", r.URL.Path, "role", role, "request_id", r.Header.Get("X-Request-ID"))
		}
		return
	}
	httpx.WriteError(w, http.StatusForbidden, "forbidden", "insufficient role")
}

func (h *Handler) logDenied(r *http.Request, ident identity, route routes.Route) {
	if h.logger != nil {
		h.logger.Debug("route authorized",
			"host", r.Host, "path", r.URL.Path,
			"user_id", ident.UserID, "role", ident.Role,
			"route_id", route.ID,
		)
	}
}

func requestURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		proto, _, _ = strings.Cut(proto, ",")
		if proto = strings.ToLower(strings.TrimSpace(proto)); proto == "http" || proto == "https" {
			scheme = proto
		}
	}
	return scheme + "://" + r.Host + r.URL.RequestURI()
}

const forbiddenHTML = `<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><title>403</title></head>
<body style="font:16px system-ui;margin:10vh auto;max-width:520px">
<h1>403</h1><p>Недостаточно прав для доступа к этому разделу.</p>
</body></html>`
