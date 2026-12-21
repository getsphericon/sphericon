package memberships

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("membership_user_id_workspace_id", "AddInvitedIn and AddByLinkIn write with ON CONFLICT DO NOTHING, CreateWorkspaceIn's Workspace is new, and AddByDomainIn runs only for a User the Join decision found without a Membership"),
)

// ErrCreatorUnverified refuses a Workspace whose creator's email is not proven yet (ADR 0030), so
// sign-up verification is not bypassed by creating Workspaces first.
var ErrCreatorUnverified = validation.Denied("memberships: the creator's email is not verified", i18n.ErrorsEmailVerificationRequired).Coded(validation.CodeEmailVerificationRequired)

// CreateWorkspaceInput is a Workspace to create with its Owner: its creator, its name and the Send
// cap it starts with, nil for none. The caller reads SendCap in the creating transaction from the
// default Send cap (suspension.DefaultSendCap.StartingIn, ADR 0067, ADR 0146), which sits above
// this module in identity.
type CreateWorkspaceInput struct {
	Creator *ent.User
	Name    string
	SendCap *int
}

// CreateWorkspaceIn creates a Workspace named in.Name in tx, the transaction of the bus it is bound
// to, with a fresh Workspace id and the Send cap in.SendCap, its creator as its Owner (source
// creator, ADR 0043), and records `workspace.create` in its Audit log, the creator its actor: a
// Workspace is reached through its Memberships, so it is never created without its Owner. The name
// and the Send cap are held to the Workspace's rules (workspaces.Module.CreateIn). An Unverified
// creator is ErrCreatorUnverified (ADR 0030) and nothing is written.
func (ms *Module) CreateWorkspaceIn(ctx context.Context, tx *ent.Client, in CreateWorkspaceInput) (*ent.Workspace, error) {
	creator := in.Creator
	if creator.EmailVerifiedAt == nil {
		return nil, ErrCreatorUnverified
	}
	ws, err := ms.workspaces.CreateIn(ctx, tx, in.Name, in.SendCap)
	if err != nil {
		return nil, err
	}
	err = tx.Scoped(ws.ID).Membership().Create().
		SetUserID(creator.ID).
		SetRole(memberrole.Owner).
		SetSource(membershipsource.Creator).
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	actor := events.SessionActor(creator.ID, creator.Name)
	if err := ms.bus.RecordAuditIn(ctx, tx, events.WorkspaceAudit(ws, actor, events.ActionWorkspaceCreate, nil)); err != nil {
		return nil, err
	}
	if err := ms.bus.PublishIn(ctx, tx, &identityevents.WorkspaceCreated{
		WorkspaceID: ws.ID, UserID: creator.ID, OccurredAt: ws.CreatedAt,
	}); err != nil {
		return nil, err
	}
	return ws, nil
}

// AddInvitedIn gives the User userID a Membership with role in the scoped Workspace, the source an
// accepted Invitation, inside the transaction ts is bound to. A Membership the User already holds
// is left as it is: nothing is written and the error is sql.ErrNoRows (DO NOTHING rather than a
// unique violation, which would abort the transaction).
func (ms *Module) AddInvitedIn(ctx context.Context, ts *ent.Scoped, userID int64, role memberrole.Role) error {
	return ts.Membership().Create().
		SetUserID(userID).
		SetRole(role).
		SetSource(membershipsource.Invitation).
		OnConflictColumns(membership.FieldUserID, membership.FieldWorkspaceID).
		DoNothing().
		Exec(ctx)
}

// AddByDomainIn makes the User userID a member of the scoped Workspace, the source its Join
// domain, inside the transaction ts is bound to.
func (ms *Module) AddByDomainIn(ctx context.Context, ts *ent.Scoped, userID int64) (*ent.Membership, error) {
	return ts.Membership().Create().
		SetUserID(userID).
		SetRole(memberrole.Member).
		SetSource(membershipsource.Domain).
		Save(ctx)
}

// LinkRole is the Role a Membership made by a Join link has.
const LinkRole = memberrole.Member

// AddByLinkIn makes the User userID a member of the scoped Workspace, with LinkRole and the source
// its Join link (ADR 0317), inside the transaction ts is bound to, and reports whether it inserted.
// A Membership a concurrent join of the same person made first is left as it is and nothing is
// written (DO NOTHING rather than a unique violation, which would abort the transaction): the
// caller returns the Workspace, as it does for a member it found.
func (ms *Module) AddByLinkIn(ctx context.Context, ts *ent.Scoped, userID int64) (bool, error) {
	err := ts.Membership().Create().
		SetUserID(userID).
		SetRole(LinkRole).
		SetSource(membershipsource.Link).
		OnConflictColumns(membership.FieldUserID, membership.FieldWorkspaceID).
		DoNothing().
		Exec(ctx)
	return db.Inserted(err)
}

// SetRoleIn sets the role of the Membership id in the scoped Workspace, inside the transaction ts
// is bound to; the caller records the change.
func (ms *Module) SetRoleIn(ctx context.Context, ts *ent.Scoped, id int64, role memberrole.Role) error {
	return ts.Membership().UpdateOneID(id).SetRole(role).Exec(ctx)
}
