package teammembers

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// OrganizationRoleChangeInput is a Role change from the Organization: the Workspace, the Membership
// in it and the Role it gets.
type OrganizationRoleChangeInput struct {
	WorkspaceID  int64
	MembershipID int64
	Role         memberrole.Role
}

// change is the input as the memberships module takes it.
func (in OrganizationRoleChangeInput) change() memberships.ChangeRoleInput {
	return memberships.ChangeRoleInput{ID: in.MembershipID, Role: in.Role}
}

// OrganizationRoleChange is a Membership of a Workspace of an Organization, loaded with its User,
// and that Workspace.
type OrganizationRoleChange struct {
	Membership *ent.Membership
	Workspace  *ent.Workspace
	// Ends is what a preview says ends with the change; the change itself leaves it empty.
	Ends Admissions
}

// ChangeRoleInOrganization is ChangeRole from the Organization, with no Membership in the Workspace,
// between the Roles below owner (ADR 0412). See memberships.Module.ChangeRoleForOrganizationIn for
// the rules and the refusals. A Workspace that is not of the caller's Organization, or is deleted,
// is workspaces.ErrNotFound.
func (u *UseCase) ChangeRoleInOrganization(ctx context.Context, c organizations.Caller, in OrganizationRoleChangeInput) (OrganizationRoleChange, error) {
	return u.organizationRoleChange(ctx, c, in, func(ts *scoped.Scoped) (*ent.Membership, error) {
		m, _, err := u.changeRoleIn(ctx, ts, c, in)
		return m, err
	})
}

// changeRoleIn is the change from the Organization on the Workspace ts, under its lock, with what
// ends with it.
func (u *UseCase) changeRoleIn(ctx context.Context, ts *scoped.Scoped, c organizations.Caller, in OrganizationRoleChangeInput) (*ent.Membership, Admissions, error) {
	m, err := u.memberships.ChangeRoleForOrganizationIn(ctx, ts, c.Owner(), in.change())
	if err != nil {
		return nil, Admissions{}, err
	}
	if memberships.Allows(m.Role, memberships.PermMembersManage) {
		return m, Admissions{}, nil
	}
	ended, err := u.endAdmissionsIn(ctx, ts, m)
	return m, ended, err
}

// errPreviewed rolls back the change a preview ran.
var errPreviewed = errors.New("teammembers: previewed")

// PreviewRoleChangeInOrganization is whose Role ChangeRoleInOrganization would change now, with the
// Role they have and what would end with it, under the same refusals: it runs the change and rolls it
// back.
func (u *UseCase) PreviewRoleChangeInOrganization(ctx context.Context, c organizations.Caller, in OrganizationRoleChangeInput) (OrganizationRoleChange, error) {
	var out OrganizationRoleChange
	_, err := u.organizationRoleChange(ctx, c, in, func(ts *scoped.Scoped) (*ent.Membership, error) {
		current, err := u.memberships.CheckRoleChangeForOrganizationIn(ctx, ts, c.Owner(), in.change())
		if err != nil {
			return nil, err
		}
		out.Membership = current
		if out.Workspace, err = ts.Workspace(ctx); err != nil {
			return nil, err
		}
		if _, out.Ends, err = u.changeRoleIn(ctx, ts, c, in); err != nil {
			return nil, err
		}
		return nil, errPreviewed
	})
	if !errors.Is(err, errPreviewed) {
		return OrganizationRoleChange{}, err
	}
	return out, nil
}

// organizationRoleChange runs write on the Workspace of in, under its lock.
func (u *UseCase) organizationRoleChange(ctx context.Context, c organizations.Caller, in OrganizationRoleChangeInput, write func(ts *scoped.Scoped) (*ent.Membership, error)) (OrganizationRoleChange, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return OrganizationRoleChange{}, err
	}
	s, err := u.memberships.OrganizationScope(ctx, c.Owner(), in.WorkspaceID)
	if err != nil {
		return OrganizationRoleChange{}, err
	}
	var out OrganizationRoleChange
	err = u.locked(ctx, s, func(ts *scoped.Scoped) error {
		m, err := write(ts)
		if err != nil {
			return err
		}
		out.Membership = m
		out.Workspace, err = ts.Workspace(ctx)
		return err
	})
	if err != nil {
		return OrganizationRoleChange{}, err
	}
	return out, nil
}
