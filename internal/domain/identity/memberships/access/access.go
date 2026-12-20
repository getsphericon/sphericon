// Package access is the one definition of a Membership with access and a Deactivated one (ADR
// 0318). Every reader that selects or tests members by it uses this package, so the fact that the
// moment deactivated_at is set means "no access" is written once; the move between the two is the
// machine of internal/domain/identity/memberships. The package holds no logic of its own and imports
// only ent, so a module below memberships can call it.
package access

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// Active selects the Memberships with access: not deactivated. Access checks, the Workspace list,
// the Owners, the notices and the Two-factor requirement read only these.
func Active() predicate.Membership { return membership.DeactivatedAtIsNil() }

// Deactivated selects the Deactivated Memberships.
func Deactivated() predicate.Membership { return membership.DeactivatedAtNotNil() }

// IsDeactivated reports whether the Membership m is deactivated; a nil m is none.
func IsDeactivated(m *ent.Membership) bool { return m != nil && m.DeactivatedAt != nil }

// ActiveFirst orders the Memberships with access before the Deactivated ones, the Deactivated by the
// moment they were deactivated, oldest first.
func ActiveFirst() membership.OrderOption {
	return membership.ByDeactivatedAt(sql.OrderAsc(), sql.OrderNullsFirst())
}
