// Package memberships owns the Membership of a User in a Workspace (ADR 0061, ADR 0102): the
// lookup that turns a /w/{id} into the Workspace's scope, the Roles and the Permissions they
// hold, the Owners of a Workspace with the one notice to them, the creation of a Workspace with
// its creator as Owner (CreateWorkspaceIn), the deleted Workspaces an Owner may restore,
// each with whether its Owner is the only one (Deleted, DescribeDeletion), and the
// changes of a Role, removal and Leaving under the Owner invariant. It sits low in identity, above workspaces, so
// every module can ask a Permission or tell the Owners something.
//
// The module takes a *scoped.Unscoped: a User's Memberships span Workspaces (the lookup before any
// scope exists, the list of a User's Workspaces, deleted ones included, the Owners of many
// Workspaces), and the
// notice to the Owners scopes to the Workspace it is given.
package memberships

import (
	"context"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Module reads and writes Memberships through the access across Workspaces.
type Module struct {
	unscoped   *scoped.Unscoped
	bus        *events.Bus
	workspaces *workspaces.Module
	now        func() time.Time
}

// New builds the module over the ent client; the bus opens the transactions of a Role change,
// a removal and Leaving, names the actor of a scope and publishes in the transaction of a client an
// operation is given (events.Bus.PublishIn), and now is the Instance clock a Second factor reminder
// is stamped by; ws writes the Workspace a creation with its Owner makes.
func New(unscoped *scoped.Unscoped, bus *events.Bus, ws *workspaces.Module, now func() time.Time) *Module {
	return &Module{unscoped: unscoped, bus: bus, workspaces: ws, now: now}
}

// MemberScope is a User's Membership of a Workspace and the scoped client of that Workspace,
// acting as the User.
type MemberScope struct {
	Scope      *scoped.Scoped
	Membership *ent.Membership
}

// Scope resolves the Workspace addressed by a /w/{id} path segment for the User u of a session
// (loaded by the session already) and returns its scoped client, acting as u, with u's Membership
// (its User, u, and its Workspace loaded, for the Role and the Two-factor requirement). It is the
// site's construction point of the scoped client: access is "does this User have a Membership on
// this Workspace?". workspaces.ErrNotFound means the Workspace id does not exist or the User is
// not a member.
func (ms *Module) Scope(ctx context.Context, u *ent.User, workspaceID int64) (MemberScope, error) {
	m, err := ms.unscoped.Membership.Query().
		Where(membership.UserID(u.ID), membership.WorkspaceID(workspaceID), access.Active(), membership.HasWorkspaceWith(workspaces.Live())).
		WithWorkspace().
		Only(ctx)
	if err != nil {
		return MemberScope{}, db.NotFoundAs(err, workspaces.ErrNotFound)
	}
	m.Edges.User = u
	actor := events.SessionActor(u.ID, u.Name)
	return MemberScope{Scope: ms.bus.Act(ms.unscoped.Scoped(m.WorkspaceID), actor), Membership: m}, nil
}

// Restorable is the User's Membership, its Workspace loaded, of the deleted Workspace workspaceID
// whose User's Role holds workspace:delete (its Owners, ADR 0061): the Membership a restore needs. Any other Workspace, live, of which the
// User is no member, whose User's Role does not hold the Permission, or already erased (the erase
// removes the Memberships), is workspaces.ErrNotFound: a deleted Workspace is not exposed to
// anyone else. Unlike Deleted, which lists the Workspaces a screen can still restore, it does not
// ask the deletion window: a Workspace past it is found, and its restore refused by the cycle
// (a conflict, not not-found).
func (ms *Module) Restorable(ctx context.Context, userID, workspaceID int64) (*ent.Membership, error) {
	m, err := ms.unscoped.Membership.Query().
		Where(membership.UserID(userID), HoldersOf(PermWorkspaceDelete),
			membership.WorkspaceID(workspaceID), membership.HasWorkspaceWith(workspaces.Deleted())).
		WithWorkspace().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, workspaces.ErrNotFound)
	}
	return m, nil
}

// DeletedWorkspace is a Workspace in its deletion window, and whether it has one Owner alone: no
// other Owner could restore it.
type DeletedWorkspace struct {
	Workspace *ent.Workspace
	OnlyOwner bool
}

// Deleted lists the Workspaces in their deletion window now whose User's Role holds
// workspace:delete (their Owners, ADR 0061), most recently deleted first, each with whether the
// User is its only Owner: the ones the screen offers to restore. Unlike Restorable it asks the
// window, so a Workspace past it is not listed.
func (ms *Module) Deleted(ctx context.Context, userID int64) ([]DeletedWorkspace, error) {
	held, err := ms.unscoped.Membership.Query().
		Where(membership.UserID(userID), HoldersOf(PermWorkspaceDelete),
			membership.HasWorkspaceWith(workspaces.InsideDeletionWindow(ms.now()))).
		WithWorkspace().
		Order(membership.ByWorkspaceField(workspace.FieldDiscardedAt, sql.OrderDesc()), ent.Desc(membership.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return ms.withSoleOwnership(ctx, lo.Map(held, func(m *ent.Membership, _ int) *ent.Workspace { return m.Edges.Workspace }))
}

// DescribeDeletion pairs a deleted Workspace with whether it has exactly one Owner.
func (ms *Module) DescribeDeletion(ctx context.Context, ws *ent.Workspace) (DeletedWorkspace, error) {
	deleted, err := ms.withSoleOwnership(ctx, []*ent.Workspace{ws})
	if err != nil {
		return DeletedWorkspace{}, err
	}
	return deleted[0], nil
}

// withSoleOwnership pairs each Workspace with whether it has exactly one Owner. Asked of the
// Workspaces a User owns, it names the ones that have no other Owner to restore them.
func (ms *Module) withSoleOwnership(ctx context.Context, ws []*ent.Workspace) ([]DeletedWorkspace, error) {
	if len(ws) == 0 {
		return []DeletedWorkspace{}, nil
	}
	owners, err := ms.ownersOf(lo.Map(ws, func(w *ent.Workspace, _ int) int64 { return w.ID })...).All(ctx)
	if err != nil {
		return nil, err
	}
	perWorkspace := lo.CountValuesBy(owners, func(o *ent.Membership) int64 { return o.WorkspaceID })
	return lo.Map(ws, func(w *ent.Workspace, _ int) DeletedWorkspace {
		return DeletedWorkspace{Workspace: w, OnlyOwner: perWorkspace[w.ID] == 1}
	}), nil
}

// ScopeOf is the scoped client of a loaded Membership's Workspace, acting as its User
// (the User edge, when loaded, names the actor) with no credential: the work the server does for
// the User, such as a Contact import's run. Scope is the User's own session.
func (ms *Module) ScopeOf(m *ent.Membership) *scoped.Scoped {
	actor := events.Actor{Kind: events.ActorUser, ID: strconv.FormatInt(m.UserID, 10)}
	if u := m.Edges.User; u != nil {
		actor.Name = u.Name
	}
	return ms.bus.Act(ms.unscoped.Scoped(m.WorkspaceID), actor)
}

// OfUser lists a User's Memberships with access, with their User and Workspace loaded, oldest
// Workspace first.
func (ms *Module) OfUser(ctx context.Context, userID int64) ([]*ent.Membership, error) {
	return ms.unscoped.Membership.Query().
		Where(membership.UserID(userID), access.Active(), membership.HasWorkspaceWith(workspaces.Live())).
		WithUser().
		WithWorkspace().
		Order(ent.Asc(membership.FieldWorkspaceID)).
		All(ctx)
}

// OfUserIn lists every Membership of the User on the transaction tx, a Workspace in its deletion
// window included, oldest Workspace first: the Workspaces a step about the User scopes to in turn.
func (ms *Module) OfUserIn(ctx context.Context, unscoped *scoped.Unscoped, userID int64) ([]*ent.Membership, error) {
	return unscoped.Membership.Query().
		Where(membership.UserID(userID)).
		Order(ent.Asc(membership.FieldWorkspaceID)).
		All(ctx)
}

// Members lists the Memberships of the Workspace s with their Users, oldest first, the Deactivated
// members after the ones with access (ADR 0318).
func (ms *Module) Members(ctx context.Context, s *scoped.Scoped) ([]*ent.Membership, error) {
	return s.Membership().Query().
		WithUser().
		Order(access.ActiveFirst(), ent.Asc(membership.FieldID)).
		All(ctx)
}

// Known is the ids among ids of the Memberships the Workspace s has: who of those a caller names
// (a Notify's recipients) is still a member with access.
func (ms *Module) Known(ctx context.Context, s *scoped.Scoped, ids []int64) ([]int64, error) {
	return s.Membership().Query().Where(membership.IDIn(ids...), access.Active()).IDs(ctx)
}

// ErrResetOwnSecondFactor refuses a caller resetting their own Second factor as a member's: they
// disable it in their account, which takes a password and a code.
// FieldMember and FieldWorkspace are what a refusal of the addressed member, or of the Workspace
// itself, is reported under: no request field holds either (the member is the path's id), so the
// app shows such a refusal's detail, not a field's error.
const (
	FieldMember    = "member"
	FieldWorkspace = "workspace"
)

var ErrResetOwnSecondFactor = validation.RefuseField(FieldMember, "memberships: cannot reset your own second factor", i18n.ErrorsSecondFactorResetSelf)

// ErrSecondFactorResetElsewhere refuses a Second factor reset of a member who also belongs to
// another Workspace where the caller may not reset it (ADR 0177): the factor is the User's, so the
// right to clear it is needed wherever it guards them. It names no Workspace; the caller learns only
// that the member belongs to others, whose Owners or a Staff member reset it.
var ErrSecondFactorResetElsewhere = validation.RefuseField(FieldMember, "memberships: the member belongs to other workspaces where the caller may not reset their second factor", i18n.ErrorsSecondFactorResetElsewhere)

// SecondFactorResetTargetInput is a Second factor reset of a member: the User who resets it and the
// Membership whose Second factor is reset.
type SecondFactorResetTargetInput struct {
	CallerID int64
	TargetID int64
}

// SecondFactorResetTarget loads the Membership in.TargetID of the Workspace s as the target of a
// Second factor reset by the User in.CallerID, by the rule of one Workspace (resetRight) over the
// Role they hold there as read now (RequireMemberIn), so s is the scope of the reset's transaction:
// second_factor:manage, and owners:manage for an Owner's, refused as Require refuses them; and nobody resets their own (ErrResetOwnSecondFactor). A target outside the
// Workspace is ErrMemberNotFound. The member's other Workspaces are SecondFactorResetElsewhereIn's.
func (ms *Module) SecondFactorResetTarget(ctx context.Context, s *scoped.Scoped, in SecondFactorResetTargetInput) (*ent.Membership, error) {
	callerRole, err := ms.RequireMemberIn(ctx, s, in.CallerID, PermSecondFactorManage)
	if err != nil {
		return nil, err
	}
	target, err := s.Membership().Get(ctx, in.TargetID)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrMemberNotFound)
	}
	if err := resetRight(callerRole, target); err != nil {
		return nil, err
	}
	if target.UserID == in.CallerID {
		return nil, ErrResetOwnSecondFactor
	}
	return target, nil
}

// SecondFactorResetElsewhereInput is a Second factor reset SecondFactorResetTarget allowed: the User
// who resets it and the target Membership it loaded in the Workspace the reset is made in.
type SecondFactorResetElsewhereInput struct {
	CallerID int64
	Target   *ent.Membership
}

// SecondFactorResetElsewhereIn is nil when the User in.CallerID may reset the Second factor of the
// User of in.Target in every other live Workspace that User holds a Membership in, read on the
// transaction tx of the reset (ADR 0177): there the caller holds a Membership whose Role passes the
// rule of one Workspace (resetRight). Otherwise ErrSecondFactorResetElsewhere, whichever Workspace
// refused.
func (ms *Module) SecondFactorResetElsewhereIn(ctx context.Context, unscoped *scoped.Unscoped, in SecondFactorResetElsewhereInput) error {
	held, err := unscoped.Membership.Query().
		Where(membership.UserID(in.Target.UserID), access.Active(), membership.HasWorkspaceWith(workspaces.Live())).
		All(ctx)
	if err != nil {
		return err
	}
	callers, err := ms.OfUserIn(ctx, unscoped, in.CallerID)
	if err != nil {
		return err
	}
	callerRoles := make(map[int64]memberrole.Role, len(callers))
	for _, m := range callers {
		if access.IsDeactivated(m) {
			continue
		}
		callerRoles[m.WorkspaceID] = m.Role
	}
	for _, m := range held {
		if m.WorkspaceID == in.Target.WorkspaceID {
			continue
		}
		role, member := callerRoles[m.WorkspaceID]
		if !member || resetRight(role, m) != nil {
			return ErrSecondFactorResetElsewhere
		}
	}
	return nil
}

// resetRight is nil when a caller holding role in a Workspace may reset the Second factor of its
// member target there: second_factor:manage, and owners:manage for an Owner's. Otherwise the
// refusal of the Permission the role lacks.
func resetRight(role memberrole.Role, target *ent.Membership) error {
	if err := Require(role, PermSecondFactorManage); err != nil {
		return err
	}
	if IsOwner(target.Role) {
		return Require(role, PermOwnersManage)
	}
	return nil
}
