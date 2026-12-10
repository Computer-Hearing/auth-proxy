package httpx

import (
	"net/url"
	"strings"
)

// SafeNext protects against open redirects. It accepts a relative path or an
// absolute http(s) URL whose host is allowed.
func SafeNext(next string, allowHost func(host string) bool) string {
	if strings.HasPrefix(next, "/") {
		return safePath(next)
	}

	u, err := url.Parse(next)
	if err != nil || allowHost == nil {
		return "/"
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "/"
	}
	if u.Host == "" || u.User != nil || !allowHost(u.Host) {
		return "/"
	}
	return u.String()
}

func IsAbsolute(next string) bool {
	return strings.HasPrefix(next, "http://") || strings.HasPrefix(next, "https://")
}

func safePath(next string) string {
	if strings.HasPrefix(next, "//") {
		return "/"
	}

	rest := next[1:]
	segEnd := strings.IndexByte(rest, '/')
	if segEnd == -1 {
		segEnd = len(rest)
	}
	if strings.Contains(rest[:segEnd], ":") {
		return "/"
	}
	return next
}
