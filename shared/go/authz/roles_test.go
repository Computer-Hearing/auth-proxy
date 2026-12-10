package authz

import "testing"

func TestAtLeast(t *testing.T) {
	cases := []struct {
		role     string
		required string
		want     bool
	}{
		{"user", "user", true},
		{"admin", "user", true},
		{"superadmin", "admin", true},
		{"user", "admin", false},
		{"admin", "superadmin", false},
		{"unknown", "user", false},
		{"user", "unknown", false},
	}
	for _, tc := range cases {
		if got := AtLeast(tc.role, tc.required); got != tc.want {
			t.Errorf("AtLeast(%q, %q): got %v, want %v", tc.role, tc.required, got, tc.want)
		}
	}
}
