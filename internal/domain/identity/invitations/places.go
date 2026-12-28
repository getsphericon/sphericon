package invitations

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitationworkspace"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Place is a Workspace an Invitation admits to and the Role it gives there.
type Place struct {
	WorkspaceID int64
	Role        memberrole.Invited
}

// A row the release before this one wrote has its one Workspace and Role in columns of its own and no
// InvitationWorkspace (ADR 0368). That release goes on writing such rows while an Upgrade rolls out,
// so they are read where they are and never moved. This file is where they are read, and it goes with
// the columns.

// AdmitsTo is the Invitations that admit to one of the Workspaces of ids.
func AdmitsTo(ids ...int64) predicate.Invitation {
	return invitation.Or(
		invitation.HasPlacesWith(invitationworkspace.WorkspaceIDIn(ids...)),
		invitation.And(
			invitation.Not(invitation.HasPlaces()),
			invitation.WorkspaceIDIn(ids...),
		),
	)
}

// PlacesOf is the Workspaces inv, loaded with its Places, admits to. The Place of a row of the
// previous release has no id.
func PlacesOf(inv *ent.Invitation) []*ent.InvitationWorkspace {
	if len(inv.Edges.Places) > 0 {
		return inv.Edges.Places
	}
	ws, role := inv.WorkspaceID, inv.Role
	if ws == nil || role == nil {
		return nil
	}
	return []*ent.InvitationWorkspace{{WorkspaceID: *ws, InvitationID: inv.ID, Role: *role}}
}

// clearPreviousReleaseColumns drops what a row of the previous release said of its Workspace from
// one this release renews, which then says it in InvitationWorkspace rows.
func clearPreviousReleaseColumns(u *ent.InvitationUpdateOne) {
	u.ClearWorkspaceID().ClearRole()
}

func workspaceIDs(places []*ent.InvitationWorkspace) []int64 {
	return lo.Map(places, func(p *ent.InvitationWorkspace, _ int) int64 { return p.WorkspaceID })
}

func toPlaces(rows []*ent.InvitationWorkspace) []Place {
	return lo.Map(rows, func(p *ent.InvitationWorkspace, _ int) Place { return Place{WorkspaceID: p.WorkspaceID, Role: p.Role} })
}
