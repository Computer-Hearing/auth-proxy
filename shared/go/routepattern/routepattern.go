package routepattern

import (
	"fmt"
	"regexp"
	"strings"
)

// Pattern is a compiled route prefix. Syntax: literals, * (one segment) and
// ** (any number of segments). Matching is prefix-based.
type Pattern struct {
	raw      string
	re       *regexp.Regexp
	head     string
	boundary bool
}

func Parse(prefix string) (*Pattern, error) {
	if prefix == "" {
		return nil, fmt.Errorf("route prefix is empty")
	}
	if prefix[0] != '/' {
		return nil, fmt.Errorf("route prefix %q must start with '/'", prefix)
	}

	var b strings.Builder
	b.WriteString("^")

	var head strings.Builder
	headDone := false

	for i := 0; i < len(prefix); {
		if prefix[i] == '*' {
			headDone = true
			if i+1 < len(prefix) && prefix[i+1] == '*' {
				b.WriteString(".*")
				i += 2
			} else {
				b.WriteString("[^/]*")
				i++
			}
			continue
		}

		j := i
		for j < len(prefix) && prefix[j] != '*' {
			j++
		}
		lit := prefix[i:j]
		if !headDone {
			head.WriteString(lit)
		}
		b.WriteString(regexp.QuoteMeta(lit))
		i = j
	}

	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, fmt.Errorf("compile route pattern %q: %w", prefix, err)
	}
	// A prefix ending in a literal must end at a segment boundary, so /api/v1
	// does not match /api/v10. Prefixes ending in '/' or a wildcard are already
	// valid segment prefixes.
	boundary := !strings.HasSuffix(prefix, "/") && !strings.HasSuffix(prefix, "*")
	return &Pattern{raw: prefix, re: re, head: head.String(), boundary: boundary}, nil
}

func (p *Pattern) Match(path string) bool {
	loc := p.re.FindStringIndex(path)
	if loc == nil {
		return false
	}
	if !p.boundary {
		return true
	}
	end := loc[1]
	return end == len(path) || path[end] == '/'
}

func (p *Pattern) HeadLen() int {
	return len(p.head)
}

func (p *Pattern) PatternLen() int {
	return len(p.raw)
}

func (p *Pattern) Raw() string {
	return p.raw
}
