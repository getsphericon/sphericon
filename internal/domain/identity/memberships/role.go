package memberships

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// The Roles of a Membership for code that needs to know one for something other than access: the
// last owner, whom to mail, raising a Role on an Invitation. This file holds the only comparisons
// with a Role outside the Permission table (permissions.go); an access decision asks a Permission
// instead (ADR 0061).

// IsOwner reports whether role is the owner Role.
func IsOwner(role memberrole.Role) bool { return role == memberrole.Owner }

// IsAdmin reports whether role is the admin Role.
func IsAdmin(role memberrole.Role) bool { return role == memberrole.Admin }

// IsMember reports whether role is the member Role.
func IsMember(role memberrole.Role) bool { return role == memberrole.Member }

// Active selects the Memberships with access: not deactivated (ADR 0318). Access checks, the
// Workspace list, the Owners and the Two-factor requirement read only these.
func Active() predicate.Membership { return membership.DeactivatedAtIsNil() }

// Deactivated reports whether the Membership is deactivated (ADR 0318).
func Deactivated(m *ent.Membership) bool { return m.DeactivatedAt != nil }

// OwnerRole selects the Memberships that hold the owner Role and have access: a Deactivated
// member counts as no Owner (ADR 0318).
func OwnerRole() predicate.Membership {
	return membership.And(membership.RoleEQ(memberrole.Owner), Active())
}

// countsAsOwner reports whether m is an Owner the Owner invariant counts: the owner Role and access.
func countsAsOwner(m *ent.Membership) bool { return IsOwner(m.Role) && !Deactivated(m) }

// InvitedRole is the Membership role an accepted Invitation of role r gives. An Invitation never
// makes an owner, so owner is not a role it can name.
func InvitedRole(r memberrole.Invited) memberrole.Role {
	switch r {
	case memberrole.InvitedAdmin:
		return memberrole.Admin
	case memberrole.InvitedMember:
		return memberrole.Member
	}
	panic("memberships: unknown Invitation role " + string(r))
}
