package hostmatch

import (
	"net"
	"strings"
)

// Match reports whether pattern matches host. A wildcard matches exactly one
// subdomain level: *.example.com matches grafana.example.com, but not
// a.b.example.com or example.com.
func Match(pattern, host string) bool {
	if IsWildcard(pattern) {
		base := pattern[2:]
		if !strings.HasSuffix(host, "."+base) {
			return false
		}
		subdomain := strings.TrimSuffix(host, "."+base)
		return subdomain != "" && !strings.Contains(subdomain, ".")
	}
	return pattern == host
}

func IsWildcard(pattern string) bool {
	return strings.HasPrefix(pattern, "*.")
}

// Normalize strips a port and brackets and lowercases the host.
func Normalize(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	return strings.ToLower(host)
}

// Set is a collection of exact and one-level wildcard host patterns.
type Set struct {
	patterns []string
}

func NewSet(patterns ...string) Set {
	s := Set{patterns: make([]string, 0, len(patterns))}
	for _, p := range patterns {
		if p = Normalize(p); p != "" {
			s.patterns = append(s.patterns, p)
		}
	}
	return s
}

func (s Set) Contains(host string) bool {
	host = Normalize(host)
	if host == "" {
		return false
	}
	for _, p := range s.patterns {
		if Match(p, host) {
			return true
		}
	}
	return false
}

func (s Set) Patterns() []string {
	out := make([]string, len(s.patterns))
	copy(out, s.patterns)
	return out
}
