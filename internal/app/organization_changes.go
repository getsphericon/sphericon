package app

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/mcpserver"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// organizationChanges gives MCP the previews of an Organization's changes, which use cases hold.
type organizationChanges struct {
	members    *teammembers.UseCase
	workspaces *workspaceview.UseCase
}

var _ mcpserver.OrganizationChanges = organizationChanges{}

func (o organizationChanges) PreviewRename(ctx context.Context, c organizations.Caller, in mcpserver.Rename) error {
	return o.workspaces.PreviewRenameOfOrganization(ctx, c, workspaceview.RenameOfOrganizationInput{
		WorkspaceID: in.WorkspaceID, Revision: &in.Revision, Name: in.Name,
	})
}

func (o organizationChanges) PreviewRoleChange(ctx context.Context, c organizations.Caller, in mcpserver.RoleChange) (mcpserver.RoleHeld, error) {
	found, err := o.members.PreviewRoleChangeInOrganization(ctx, c, teammembers.OrganizationRoleChangeInput{
		WorkspaceID: in.WorkspaceID, MembershipID: in.MembershipID, Role: in.Role,
	})
	return mcpserver.RoleHeld{Membership: found.Membership, Workspace: found.Workspace, Ends: mcpserver.Admissions(found.Ends)}, err
}

func (o organizationChanges) PreviewDeactivation(ctx context.Context, c organizations.Caller, userID int64) (mcpserver.Loss, error) {
	found, err := o.members.PreviewEverywhere(ctx, c, userID)
	return mcpserver.Loss{Person: found.Person, Workspaces: found.Loses, BillingRole: found.EndsBillingRole, Ends: mcpserver.Admissions(found.Ends)}, err
}
