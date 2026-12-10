package proxy

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"github.com/Computer-Hearing/auth-proxy/shared/httpx"
)

const redirectStatus = http.StatusFound

// New builds a handler for one route: reverse proxy or redirect.
func New(route routes.Route, logger *slog.Logger) (http.Handler, error) {
	if logger == nil {
		logger = slog.Default()
	}
	target, err := url.Parse(route.Target)
	if err != nil {
		return nil, err
	}
	if route.Redirect {
		return &redirectHandler{target: target, stripFirst: route.StripFirstPrefix}, nil
	}
	return newProxy(target, route.StripFirstPrefix, logger), nil
}

func newProxy(target *url.URL, stripFirst bool, logger *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			if stripFirst {
				pr.Out.URL.Path = StripFirstPath(pr.In.URL.Path)
				pr.Out.URL.RawPath = ""
			}
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("reverse proxy: target unreachable",
				"method", r.Method,
				"path", r.URL.Path,
				"target", target.String(),
				"request_id", r.Header.Get("X-Request-ID"),
				"error", err,
			)
			if acceptsHTML(r) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte(badGatewayHTML))
				return
			}
			httpx.WriteError(w, http.StatusBadGateway, "bad_gateway", "target service is unreachable")
		},
	}
}

type redirectHandler struct {
	target     *url.URL
	stripFirst bool
}

func (h *redirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if h.stripFirst {
		path = StripFirstPath(path)
	}
	location := *h.target
	location.Path = joinPaths(location.Path, path)
	location.RawPath = ""
	http.Redirect(w, r, location.String(), redirectStatus)
}

func StripFirstPath(path string) string {
	p := strings.TrimPrefix(path, "/")
	idx := strings.IndexByte(p, '/')
	if idx == -1 {
		return "/"
	}
	return "/" + p[idx+1:]
}

func joinPaths(base, sub string) string {
	if base == "" {
		return sub
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(sub, "/")
}

func acceptsHTML(r *http.Request) bool {
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
}

const badGatewayHTML = `<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><title>502</title></head>
<body style="font:16px system-ui;margin:10vh auto;max-width:520px">
<h1>502</h1><p>Сервис временно недоступен.</p>
</body></html>`
