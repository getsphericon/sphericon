package memberships

import (
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// The Roles of a Membership for code that needs to know one for something other than access: the
// last owner, whom to mail, raising a Role on an Invitation. This file holds the only comparisons
// with a Role outside the Permission table (permissions.go); an access decision asks a Permission
// instead (ADR 0061).

// IsOwner reports whether role is the owner Role.
func IsOwner(role membership.Role) bool { return role == membership.RoleOwner }

// IsAdmin reports whether role is the admin Role.
func IsAdmin(role membership.Role) bool { return role == membership.RoleAdmin }

// IsMember reports whether role is the member Role.
func IsMember(role membership.Role) bool { return role == membership.RoleMember }

// OwnerRole selects Memberships that hold the owner Role.
func OwnerRole() predicate.Membership { return membership.RoleEQ(membership.RoleOwner) }

// InvitedRole is the Membership role an accepted Invitation of role r gives. An Invitation never
// makes an owner, so owner is not a role it can name.
func InvitedRole(r invitation.Role) membership.Role {
	switch r {
	case invitation.RoleAdmin:
		return membership.RoleAdmin
	case invitation.RoleMember:
		return membership.RoleMember
	}
	panic("memberships: unknown Invitation role " + string(r))
}
