// Package memberrole names the roles of a Workspace member: the role a Membership holds and the ones an Invitation may offer.
package memberrole

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Role is what a member may do in a Workspace.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Role string

const (
	Owner  Role = "owner"
	Admin  Role = "admin"
	Member Role = "member"
)

// roleOrder is every Role, in the order of the closed list.
var roleOrder = closedset.Order[Role]{
	Owner:  0,
	Admin:  1,
	Member: 2,
}

// Values is every Role as a string, for the ent enum columns typed with it.
func (Role) Values() []string { return roleOrder.Values() }

// Invited is a role an Invitation offers: an owner is never invited.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Invited string

const (
	InvitedAdmin  Invited = "admin"
	InvitedMember Invited = "member"
)

// invitedOrder is every Invited, in the order of the closed list.
var invitedOrder = closedset.Order[Invited]{
	InvitedAdmin:  0,
	InvitedMember: 1,
}

// Values is every Invited as a string, for the ent enum columns typed with it.
func (Invited) Values() []string { return invitedOrder.Values() }
