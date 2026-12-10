package routes

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"

	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
	"github.com/Computer-Hearing/auth-proxy/shared/routepattern"
)

type Builder func(route Route) (http.Handler, error)

type Rule struct {
	Route    Route
	Upstream http.Handler
	pattern  *routepattern.Pattern
	host     string
	hostRank int
}

const (
	rankAnyHost = iota
	rankWildcardHost
	rankExactHost
)

type Engine struct {
	rules []*Rule
}

func NewEngine(list []Route, build Builder) (*Engine, error) {
	rules := make([]*Rule, 0, len(list))
	for _, raw := range list {
		route := raw.Normalize()
		if err := route.Validate(); err != nil {
			return nil, fmt.Errorf("route %d (%s %s): %w", route.ID, route.Host, route.Prefix, err)
		}
		pattern, err := routepattern.Parse(route.Prefix)
		if err != nil {
			return nil, fmt.Errorf("route %d: %w", route.ID, err)
		}
		upstream, err := build(route)
		if err != nil {
			return nil, fmt.Errorf("build route %d: %w", route.ID, err)
		}
		rules = append(rules, &Rule{
			Route:    route,
			Upstream: upstream,
			pattern:  pattern,
			host:     route.Host,
			hostRank: hostRank(route.Host),
		})
	}

	slices.SortStableFunc(rules, func(a, b *Rule) int {
		return cmp.Or(
			cmp.Compare(b.Route.Priority, a.Route.Priority),
			cmp.Compare(b.hostRank, a.hostRank),
			cmp.Compare(b.pattern.HeadLen(), a.pattern.HeadLen()),
			cmp.Compare(b.pattern.PatternLen(), a.pattern.PatternLen()),
			cmp.Compare(a.Route.ID, b.Route.ID),
		)
	})
	return &Engine{rules: rules}, nil
}

func hostRank(host string) int {
	switch {
	case host == "":
		return rankAnyHost
	case hostmatch.IsWildcard(host):
		return rankWildcardHost
	default:
		return rankExactHost
	}
}

// Match expects host to be normalized (hostmatch.Normalize).
func (e *Engine) Match(host, path string) (*Rule, bool) {
	if e == nil {
		return nil, false
	}
	for _, rule := range e.rules {
		if rule.host != "" && !hostmatch.Match(rule.host, host) {
			continue
		}
		if rule.pattern.Match(path) {
			return rule, true
		}
	}
	return nil, false
}

// HasHost reports whether an enabled route has an explicit host that matches
// host. Catch-all routes with an empty host are ignored so they cannot be used
// to obtain on-demand TLS certificates for arbitrary domains.
func (e *Engine) HasHost(host string) bool {
	if e == nil {
		return false
	}
	host = hostmatch.Normalize(host)
	if host == "" {
		return false
	}
	for _, rule := range e.rules {
		if rule.host == "" {
			continue
		}
		if hostmatch.Match(rule.host, host) {
			return true
		}
	}
	return false
}

func (e *Engine) Len() int {
	if e == nil {
		return 0
	}
	return len(e.rules)
}
