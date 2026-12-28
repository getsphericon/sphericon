package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
)

// CreateInput is a Workspace a Verified User creates: its name, the Organization they chose or
// name anew (organizations.CreateWorkspaceInput), and whether the User's session meets the
// Two-factor requirement by itself (Caller.StrongSession).
type CreateInput struct {
	UserID           int64
	Name             string
	OrganizationID   *int64
	OrganizationName string
	StrongSession    bool
}

// Create creates a Workspace for a Verified User, who becomes its Owner (ADR 0043), and answers its
// View for them. Names are free text and need not be unique. The use case refuses an Unverified
// User first (users.ErrEmailNotVerified); the Organization it goes to and the rules of making it
// there are organizations.Module.CreateWorkspaceIn's (ADR 0411). A User's first Workspace, made
// with their Organization, is the Sign-up's (internal/domain/identity/signup).
func (u *UseCase) Create(ctx context.Context, in CreateInput) (View, error) {
	var (
		ws  *ent.Workspace
		usr *ent.User
	)
	err := u.bus.WithinTx(ctx, func(tx *ent.Client) error {
		var err error
		if usr, err = u.users.VerifiedIn(ctx, tx, in.UserID); err != nil {
			return err
		}
		ws, err = u.organizations.CreateWorkspaceIn(ctx, tx, organizations.CreateWorkspaceInput{
			Creator: usr, Name: in.Name, OrganizationID: in.OrganizationID, OrganizationName: in.OrganizationName,
		})
		return err
	})
	if err != nil {
		return View{}, err
	}
	return u.memberView(ctx, usr, ws.ID, in.StrongSession)
}

// memberView is the View of the live Workspace workspaceID for its member usr, whose Membership
// the use case resolves as the scope middleware would (memberships.Module.Scope).
func (u *UseCase) memberView(ctx context.Context, usr *ent.User, workspaceID int64, strongSession bool) (View, error) {
	member, err := u.memberships.Scope(ctx, usr, workspaceID)
	if err != nil {
		return View{}, err
	}
	m := member.Membership
	return u.view(ctx, member.Scope, m, strongSession, m.Edges.Workspace)
}
