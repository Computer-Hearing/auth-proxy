package routes

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/hostmatch"
	"github.com/Computer-Hearing/auth-proxy/shared/routepattern"
)

type AuthMethod string

const (
	AuthNone    AuthMethod = "none"
	AuthSession AuthMethod = "session"
)

type Route struct {
	ID               int64      `json:"id"`
	Host             string     `json:"host"`
	Prefix           string     `json:"prefix"`
	Target           string     `json:"target"`
	Redirect         bool       `json:"redirect"`
	StripFirstPrefix bool       `json:"strip_first_prefix"`
	AuthMethod       AuthMethod `json:"auth_method"`
	RequiredRoles    []string   `json:"required_roles"`
	Enabled          bool       `json:"enabled"`
	Priority         int        `json:"priority"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (r Route) Normalize() Route {
	r.Host = hostmatch.Normalize(r.Host)
	r.Prefix = strings.TrimSpace(r.Prefix)
	r.Target = strings.TrimSpace(r.Target)
	if r.AuthMethod == "" {
		r.AuthMethod = AuthSession
	}
	r.RequiredRoles = normalizeRoles(r.RequiredRoles)
	return r
}

func (r Route) Validate() error {
	if r.Host != "" && strings.Contains(r.Host, "://") {
		return fmt.Errorf("host must be a hostname, not a URL")
	}
	if _, err := routepattern.Parse(r.Prefix); err != nil {
		return err
	}
	u, err := url.Parse(r.Target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("target must be an absolute http(s) URL")
	}
	if u.User != nil {
		return fmt.Errorf("target must not contain userinfo")
	}
	switch r.AuthMethod {
	case AuthNone, AuthSession:
	default:
		return fmt.Errorf("auth_method must be one of none, session")
	}
	if r.AuthMethod == AuthNone && len(r.RequiredRoles) > 0 {
		return fmt.Errorf("required_roles must be empty for auth_method=none")
	}
	for _, role := range r.RequiredRoles {
		if _, ok := authz.RankOf(role); !ok {
			return fmt.Errorf("unknown role %q", role)
		}
	}
	return nil
}

func normalizeRoles(roles []string) []string {
	seen := make(map[string]struct{}, len(roles))
	out := make([]string, 0, len(roles))
	for _, role := range roles {
		role = strings.TrimSpace(role)
		if role == "" {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		out = append(out, role)
	}
	return out
}
