package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// CreateInput is a Workspace a Verified User creates: its name, and whether the User's session
// meets the Two-factor requirement by itself (Caller.StrongSession).
type CreateInput struct {
	UserID        int64
	Name          string
	StrongSession bool
}

// Create creates a Workspace named in.Name for a Verified User, who becomes its Owner (ADR 0043),
// and answers its View for them. Names are free text and need not be unique. The Workspace, its
// Owner Membership and its `workspace.create` Audit entry are memberships'
// (memberships.Module.CreateWorkspaceIn); the use case refuses an Unverified User first
// (users.ErrEmailNotVerified), reads the Send cap the Workspace starts with from the default Send
// cap in the transaction that creates it (suspension.DefaultSendCap.StartingIn, ADR 0146) and
// answers the View. A User's first Workspace, created by the step
// that makes it Verified, is the Sign-up's (internal/domain/identity/signup).
func (u *UseCase) Create(ctx context.Context, in CreateInput) (View, error) {
	var (
		ws  *ent.Workspace
		usr *ent.User
	)
	err := u.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		var err error
		if usr, err = u.users.VerifiedIn(ctx, tx, in.UserID); err != nil {
			return err
		}
		sendCap, err := u.defaultSendCap.StartingIn(ctx, tx)
		if err != nil {
			return err
		}
		ws, err = u.memberships.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: usr, Name: in.Name, SendCap: sendCap})
		return err
	})
	if err != nil {
		return View{}, err
	}
	return u.memberView(ctx, usr, ws.ID, events.Actor{}, in.StrongSession)
}

// memberView is the View of the live Workspace workspaceID for its member usr, whose Membership
// the use case resolves as the scope middleware would (memberships.Module.Scope).
func (u *UseCase) memberView(ctx context.Context, usr *ent.User, workspaceID int64, actor events.Actor, strongSession bool) (View, error) {
	member, err := u.memberships.Scope(ctx, usr, workspaceID)
	if err != nil {
		return View{}, err
	}
	m := member.Membership
	return u.view(ctx, member.Scope, Caller{Membership: m, Actor: actor, StrongSession: strongSession}, m.Edges.Workspace)
}
