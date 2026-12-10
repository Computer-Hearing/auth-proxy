package authz

// Role is a fixed role name stored in the users table and in Redis sessions.
type Role string

const (
	RoleUser       Role = "user"
	RoleAdmin      Role = "admin"
	RoleSuperadmin Role = "superadmin"
)

// Rank is the role ladder used by the proxy: a route requiring rank N is
// available to every role with rank >= N.
type Rank int

const (
	RankUser       Rank = 10
	RankAdmin      Rank = 20
	RankSuperadmin Rank = 30
)

type RoleInfo struct {
	Name Role
	Rank Rank
}

var ordered = []RoleInfo{
	{Name: RoleUser, Rank: RankUser},
	{Name: RoleAdmin, Rank: RankAdmin},
	{Name: RoleSuperadmin, Rank: RankSuperadmin},
}

// All returns the fixed role ladder in ascending order.
func All() []RoleInfo {
	out := make([]RoleInfo, len(ordered))
	copy(out, ordered)
	return out
}

// RankOf returns the rank for a role name.
func RankOf(name string) (Rank, bool) {
	for _, r := range ordered {
		if string(r.Name) == name {
			return r.Rank, true
		}
	}
	return 0, false
}

// AtLeast reports whether role satisfies required.
func AtLeast(role, required string) bool {
	have, ok := RankOf(role)
	if !ok {
		return false
	}
	need, ok := RankOf(required)
	if !ok {
		return false
	}
	return have >= need
}

// IsAdmin reports whether role is admin or higher.
func IsAdmin(role string) bool {
	return AtLeast(role, string(RoleAdmin))
}
