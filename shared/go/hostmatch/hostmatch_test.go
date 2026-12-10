package hostmatch

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern string
		host    string
		want    bool
	}{
		{"example.com", "example.com", true},
		{"example.com", "www.example.com", false},
		{"*.example.com", "grafana.example.com", true},
		{"*.example.com", "example.com", false},
		{"*.example.com", "a.b.example.com", false},
		{"*.example.com", "notexample.com", false},
	}
	for _, tc := range cases {
		if got := Match(tc.pattern, tc.host); got != tc.want {
			t.Errorf("Match(%q, %q): got %v, want %v", tc.pattern, tc.host, got, tc.want)
		}
	}
}

func TestSetContainsNormalizesPort(t *testing.T) {
	set := NewSet("Example.COM", "*.example.org")
	for _, host := range []string{"example.com", "EXAMPLE.COM:443", "a.example.org:8080"} {
		if !set.Contains(host) {
			t.Errorf("Contains(%q): got false, want true", host)
		}
	}
	for _, host := range []string{"", "evil.com", "a.b.example.org"} {
		if set.Contains(host) {
			t.Errorf("Contains(%q): got true, want false", host)
		}
	}
}
