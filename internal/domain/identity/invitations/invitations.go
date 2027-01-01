// Package invitations owns the Invitation of an address to one or more Workspaces of an Organization
// with a Role in each (ADR 0102, ADR 0411): issuing and reissuing it with its one-time link token,
// revoking it whole or withdrawing one Workspace from it, the list of a Workspace's pending ones and
// the lookup of a pending one by its token. Accepting an Invitation makes or completes a User, so
// it is internal/domain/identity/users', which marks the Invitation accepted here.
//
// The module takes the raw client, for an Invitation is not Workspace-owned: the token is the only
// handle of a lookup, so no Workspace is known up front (ADR 0017), and one may admit to several.
// The rows that say which (InvitationWorkspace) are written through each Workspace's scope. A
// change of which Workspaces an Invitation admits to locks its row first. Whoever takes several
// locks takes them in one order: the Workspaces' by ascending id, the Organization's daily limit,
// the Invitations' rows by ascending id.
package invitations

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitationworkspace"
	"github.com/getsphericon/sphericon/ent/invitedaddress"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/invitationsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("invitations_pending_workspace_email",
		"the release before this one writes ON CONFLICT on it (ADR 0368); this one never writes its columns"),
	db.Fault("invitationworkspace_workspace_id_invitation_id",
		"a row is added only to an Invitation locked and read to have none for the Workspace"),
	db.Fault("invitation_token_hash", "a token is 32 random bytes"),
)

// InviteTokenTTL is how long an invitation link stays valid.
const InviteTokenTTL = 7 * 24 * time.Hour

var (
	// ErrInvitationNotFound means no pending Invitation of that id is in the Workspace.
	ErrInvitationNotFound = validation.NotFound("invitations: invitation not found", i18n.ErrorsInvitationNotFound)
	// ErrInvitationLinkNotFound means an Invitation link's token names no pending, unexpired
	// Invitation.
	ErrInvitationLinkNotFound = validation.NotFound("invitations: invitation not found or expired", i18n.ErrorsInvitationLinkNotFound)
	// ErrAlreadyMember means the invited address already has a Membership in the Workspace.
	ErrAlreadyMember = validation.Conflict("invitations: invited email is already a member", i18n.ErrorsAlreadyMember)
	// ErrInvitationLimit means the request would pass the addresses the Workspace's Organization may
	// invite in 24 hours (SPHERICON_INVITATIONS_PER_ORGANIZATION_PER_DAY); its message says how many
	// remain.
	ErrInvitationLimit = validation.Conflict("invitations: the daily number of invitations is reached", i18n.ErrorsInvitationLimit)
	// ErrDeactivatedMember means the invited address belongs to a Deactivated member of the
	// Workspace: only a Reactivation brings them back (ADR 0318).
	ErrDeactivatedMember = validation.Conflict("invitations: invited email is a deactivated member", i18n.ErrorsDeactivatedMember)
	// ErrSentByOrganization refuses a Workspace's team the renewal of an Invitation made from the
	// Organization: its link admits to every Workspace it names (ADR 0411).
	ErrSentByOrganization = validation.Conflict("invitations: the invitation was sent by the Organization", i18n.ErrorsInvitationSentByOrganization)
	// ErrWorkspaceAdmitsNobody refuses inviting into a Workspace that takes no new member: it is
	// suspended or in its deletion window.
	ErrWorkspaceAdmitsNobody = validation.Conflict("invitations: the workspace takes no new members", i18n.ErrorsInvitationWorkspaceFrozen)
)

// Module reads and writes Invitations.
type Module struct {
	unscoped      *scoped.Unscoped
	bus           *events.Bus
	members       *memberships.Module
	organizations *organizations.Module
	keys          *idempotencykeys.Module
	audit         *organizationaudit.Log
	now           func() time.Time
	// perDay is how many addresses the Workspaces of an Organization may invite in 24 hours.
	perDay int
}

// Modules are what the Invitations are made through: members reads the inviter's right,
// Organizations places a Workspace in its Organization and Keys keeps what a request with an
// Idempotency-Key invited.
type Modules struct {
	Members       *memberships.Module
	Organizations *organizations.Module
	Keys          *idempotencykeys.Module
}

// New builds the module over the ent client; the bus opens the transactions of an issue and a
// revocation, which record their Audit entries. now is the Instance clock a link expires by, and
// perDay the number of addresses the Workspaces of an Organization may invite in 24 hours.
func New(unscoped *scoped.Unscoped, bus *events.Bus, mods Modules, now func() time.Time, perDay int) *Module {
	return &Module{unscoped: unscoped, bus: bus, members: mods.Members, organizations: mods.Organizations, keys: mods.Keys, audit: organizationaudit.New(), now: now, perDay: perDay}
}

// AcceptableOver refuses with ErrDeactivatedMember an acceptance over the Membership existing, when
// that is a Deactivated one: an Invitation sent before the Deactivation does not undo it (ADR 0318).
// A nil existing is no Membership and is accepted.
func (m *Module) AcceptableOver(existing *ent.Membership) error {
	if access.IsDeactivated(existing) {
		return ErrDeactivatedMember
	}
	return nil
}

// WorkspaceInvitation is a pending Invitation as one Workspace sees it: with the Role it gives there
// and nothing of the other Workspaces it admits to (ADR 0411).
type WorkspaceInvitation struct {
	Invitation *ent.Invitation
	Role       memberrole.Invited
}

// PendingInvitations lists the unaccepted Invitations that admit to the Workspace s, with their
// inviters, oldest first.
func (m *Module) PendingInvitations(ctx context.Context, s *scoped.Scoped) ([]WorkspaceInvitation, error) {
	rows, err := m.unscoped.Invitation.Query().
		Where(invitation.AcceptedAtIsNil(), AdmitsTo(s.WorkspaceID())).
		WithPlaces(func(q *ent.InvitationWorkspaceQuery) {
			q.Where(invitationworkspace.WorkspaceID(s.WorkspaceID()))
		}).
		WithInviter().
		Order(ent.Asc(invitation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(rows, func(inv *ent.Invitation, _ int) (WorkspaceInvitation, bool) {
		places := PlacesOf(inv)
		if len(places) == 0 {
			return WorkspaceInvitation{}, false
		}
		return WorkspaceInvitation{Invitation: inv, Role: places[0].Role}, true
	}), nil
}

// PendingInvitation looks up a pending, unexpired Invitation by its raw token, with the Workspaces
// it admits to by now as its Places, each with its Workspace. The token is the authorization, so no
// Workspace is known up front. ErrInvitationLinkNotFound when there is none, when none of its
// Workspaces admits anybody (suspended, or in its deletion window), and for one made from the
// Organization by who is no longer an Organization Owner. The module that accepts the Invitation
// (users.InvitedAccounts.AcceptInvitationLink) looks it up here too.
func (m *Module) PendingInvitation(ctx context.Context, token string) (*ent.Invitation, error) {
	return m.standing(ctx, m.unscoped, invitation.TokenHash(credentials.HashSecret(token)))
}

// StandingByID is PendingInvitation for the Invitation with id, found already, read through u (the
// Unscoped of the transaction a step of its own runs in). ErrInvitationLinkNotFound when it is no
// longer pending or admits nobody.
func (m *Module) StandingByID(ctx context.Context, u *scoped.Unscoped, id int64) (*ent.Invitation, error) {
	return m.standing(ctx, u, invitation.ID(id))
}

func (m *Module) standing(ctx context.Context, u *scoped.Unscoped, which predicate.Invitation) (*ent.Invitation, error) {
	inv, err := u.Invitation.Query().
		Where(which, PendingAt(m.now())).
		WithPlaces().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrInvitationLinkNotFound)
	}
	return inv, m.admitting(ctx, u, inv)
}

// Admitting is the pending Invitation id as PendingInvitation answers it, for the mail that names
// its Workspaces and Roles.
func (m *Module) Admitting(ctx context.Context, id int64) (*ent.Invitation, error) {
	inv, err := m.unscoped.Invitation.Query().
		Where(invitation.ID(id), invitation.AcceptedAtIsNil()).
		WithPlaces().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrInvitationLinkNotFound)
	}
	return inv, m.admitting(ctx, m.unscoped, inv)
}

// LockPendingIn reads the Invitation inv again, on the transaction of the acceptance, and locks its
// row, with the Workspaces it admits to as read now. ErrInvitationLinkNotFound when the link inv was
// read by has ended since: revoked, expired, accepted, reissued with a new token, or admitting to no
// Workspace any more.
func (m *Module) LockPendingIn(ctx context.Context, tx events.InTx, inv *ent.Invitation) (*ent.Invitation, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	locked, err := u.Invitation.Query().
		Where(invitation.ID(inv.ID), invitation.TokenHash(inv.TokenHash), PendingAt(m.now())).
		WithPlaces().
		ForUpdate().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrInvitationLinkNotFound)
	}
	return locked, m.admitting(ctx, u, locked)
}

// admitting replaces the Places of inv by those whose Workspace takes a member now, each with its
// Workspace, in the order of their Workspaces. One to be a Billing member has none and gets its
// Organization loaded.
func (m *Module) admitting(ctx context.Context, u *scoped.Unscoped, inv *ent.Invitation) error {
	works, err := m.authorStands(ctx, u, inv)
	if err != nil {
		return err
	}
	if !works {
		return ErrInvitationLinkNotFound
	}
	if inv.OrganizationRole != nil {
		org, err := u.Organization.Get(ctx, lo.FromPtr(inv.OrganizationID))
		inv.Edges.Organization = org
		return err
	}
	places := PlacesOf(inv)
	found, err := u.Workspace.Query().Where(workspace.IDIn(workspaceIDs(places)...)).All(ctx)
	if err != nil {
		return err
	}
	byID := lo.KeyBy(found, func(w *ent.Workspace) int64 { return w.ID })
	inv.Edges.Places = lo.Filter(places, func(p *ent.InvitationWorkspace, _ int) bool {
		p.Edges.Workspace = byID[p.WorkspaceID]
		return p.Edges.Workspace != nil && !suspension.AdmitsNobody(p.Edges.Workspace)
	})
	slices.SortFunc(inv.Edges.Places, func(x, y *ent.InvitationWorkspace) int { return cmp.Compare(x.WorkspaceID, y.WorkspaceID) })
	if len(inv.Edges.Places) == 0 {
		return ErrInvitationLinkNotFound
	}
	return nil
}

// authorStands reports whether the right inv was made by still stands, where no change of it ends
// the Invitation by itself: the Organization role for one made from the Organization, the token for
// one made with a token. One made on a Workspace's team is ended by the change (EndOfInviterIn).
func (m *Module) authorStands(ctx context.Context, u *scoped.Unscoped, inv *ent.Invitation) (bool, error) {
	switch inv.Source {
	case invitationsource.Workspace:
		return true, nil
	case invitationsource.Organization:
		return u.OrganizationRole.Query().
			Where(
				entorganizationrole.OrganizationID(lo.FromPtr(inv.OrganizationID)),
				entorganizationrole.UserID(lo.FromPtr(inv.InvitedBy)),
				entorganizationrole.RoleEQ(orgrole.Owner),
			).
			Exist(ctx)
	case invitationsource.Token:
		return u.OrganizationToken.Query().
			Where(
				organizationtoken.ID(lo.FromPtr(inv.OrganizationTokenID)),
				organizationtoken.RevokedAtIsNil(),
				// An agent connection lives past the expiry of its access token.
				organizationtoken.Or(organizationtoken.OauthClientIDNotNil(), organizationtoken.ExpiresAtIsNil(), organizationtoken.ExpiresAtGTE(m.now())),
			).
			Exist(ctx)
	}
	return false, fmt.Errorf("invitation %d: unknown source %q", inv.ID, inv.Source)
}

// PendingAt is the one definition of an Invitation still pending at now: not accepted and not
// expired.
func PendingAt(now time.Time) predicate.Invitation {
	return invitation.And(invitation.AcceptedAtIsNil(), invitation.ExpiresAtGT(now))
}

// MarkAcceptedIn marks the Invitation id accepted, on the transaction of the acceptance that made
// its Memberships and locked it (LockPendingIn), at the module's now, and clears its address: an
// accepted Invitation is only the latch, and the address would outlive a User who deletes themself
// (ADR 0050).
func (m *Module) MarkAcceptedIn(ctx context.Context, tx events.InTx, id int64) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	at := m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := u.Invitation.Update().
			Where(invitation.ID(id), invitation.AcceptedAtIsNil(), PendingAt(at)).
			SetAcceptedAt(at).
			ClearEmail().
			Save(ctx)
		return n == 1, err
	})
}

// InviteInput is a batch of new (or reissued) Invitations: the addresses as typed and the one Role
// they all get. The token, its hash and the expiry are the Invite operation's to decide, not the
// caller's.
type InviteInput struct {
	Emails    []string
	Role      memberrole.Invited
	InvitedBy int64
}

// Issued is an Invitation created or reissued, and the raw one-time token of its link. Role is the
// Role it gives in the Workspace that invited; it is empty for one made from the Organization.
type Issued struct {
	Invitation *ent.Invitation
	Role       memberrole.Invited
	Token      string
}

// SkipReason is why an address of a batch was not invited. It is a value that grows with the
// reasons an Owner or Admin needs to be told.
type SkipReason string

const (
	// SkipAlreadyMember is an address that already has a Membership in the Workspace.
	SkipAlreadyMember SkipReason = "already_member"
	// SkipDeactivatedMember is an address of a Deactivated member: reactivate them instead.
	SkipDeactivatedMember SkipReason = "deactivated_member"
)

// Skipped is an address of a batch that was not invited, in its normalized form, and why.
type Skipped struct {
	Email  emailaddress.Address
	Reason SkipReason
}

// Invited is what a batch came to: the Invitations created or renewed, in the order the addresses
// were typed, and the addresses skipped.
type Invited struct {
	Issued  []Issued
	Skipped []Skipped
}

// Invite creates an Invitation into the Workspace s for each address, or reissues its pending one
// (token, expiry, role), and records `invitation.create` for each in the same transaction. It
// generates each one-time token, stores only its hash, sets the expiry InviteTokenTTL ahead and
// returns it with the raw token for the caller's link; the token itself is never logged. It
// publishes identityevents.InvitationCreated for each in the same transaction, which mails the
// invitee their link (ADR 0105). A pending Invitation of the address that admits to other
// Workspaces too keeps those and loses this one, so that the link given here admits here alone.
//
// Every address is checked first: one that is not a single plain address (validation.AccountEmail)
// refuses the whole batch on `emails[i]`, the index it was typed at. Addresses equal after
// normalization count once. An address that already has a Membership is skipped, not refused. A
// batch that would pass the Organization's daily number of invited addresses (ErrInvitationLimit) is
// refused whole: nothing is invited. An address of a Deactivated member is skipped too, for only a
// Reactivation brings them back (ADR 0318).
// An accepted Invitation stays accepted: inviting its address again creates a new row.
// The inviter's right to invite is read again under the Workspace's lock (requireInviterIn), and a
// Workspace that admits nobody is ErrWorkspaceAdmitsNobody.
func (m *Module) Invite(ctx context.Context, s *scoped.Scoped, actor events.Actor, in InviteInput) (Invited, error) {
	emails, err := normalizeEmails(in.Emails)
	if err != nil {
		return Invited{}, err
	}
	if err := m.placed(ctx, s); err != nil {
		return Invited{}, err
	}
	var out Invited
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if err := m.requireInviterIn(ctx, ts, in.InvitedBy); err != nil {
			return err
		}
		members, err := ts.Membership().Query().
			Where(membership.HasUserWith(user.EmailIn(emails...))).
			WithUser().
			All(ctx)
		if err != nil {
			return err
		}
		skipReasons := make(map[emailaddress.Address]SkipReason, len(members))
		for _, mem := range members {
			skipReasons[mem.Edges.User.Email] = skipReasonOf(mem)
		}
		var invitable []emailaddress.Address
		for _, email := range emails {
			if reason, skip := skipReasons[email]; skip {
				out.Skipped = append(out.Skipped, Skipped{Email: email, Reason: reason})
				continue
			}
			invitable = append(invitable, email)
		}
		organizationID, err := m.organizationIn(ctx, ts)
		if err != nil {
			return err
		}
		if err := m.countIn(ctx, ts, organizationID, len(invitable)); err != nil {
			return err
		}
		u, err := m.bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		if err := lockPendingOf(ctx, u, invitable, []int64{ts.WorkspaceID()}); err != nil {
			return err
		}
		issuance := issuance{module: m, actor: actor, source: invitationsource.Workspace, organizationID: organizationID, invitedBy: in.InvitedBy}
		for _, email := range invitable {
			issued, err := issuance.issue(ctx, ts, email, []Place{{WorkspaceID: ts.WorkspaceID(), Role: in.Role}})
			if err != nil {
				return err
			}
			issued.Role = in.Role
			out.Issued = append(out.Issued, issued)
		}
		return nil
	})
	if err != nil {
		return Invited{}, err
	}
	return out, nil
}

// skipReasonOf is why the holder of the Membership mem is not invited to its Workspace.
func skipReasonOf(mem *ent.Membership) SkipReason {
	if access.IsDeactivated(mem) {
		return SkipDeactivatedMember
	}
	return SkipAlreadyMember
}

// ResendInput is the pending Invitation to renew and the User who renews it.
type ResendInput struct {
	ID        int64
	InvitedBy int64
}

// Resend renews the pending Invitation id of the scoped Workspace as an invite of its address
// does: a fresh link that ends the old one, a fresh expiry and the same Role, recorded as
// `invitation.create` and mailed. It becomes the Invitation of whoever resends it, who holds the new
// link (ADR 0354). It counts against the Organization's daily number of invited addresses
// (ErrInvitationLimit). ErrInvitationNotFound when the Invitation is not pending in the Workspace,
// and ErrSentByOrganization for one made from the Organization (ADR 0411). It asks of whoever
// resends what Invite asks.
func (m *Module) Resend(ctx context.Context, s *scoped.Scoped, actor events.Actor, in ResendInput) (Issued, error) {
	var out Issued
	if err := m.placed(ctx, s); err != nil {
		return Issued{}, err
	}
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if err := m.requireInviterIn(ctx, ts, in.InvitedBy); err != nil {
			return err
		}
		u, err := m.bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		inv, err := u.Invitation.Query().
			Where(invitation.ID(in.ID), invitation.AcceptedAtIsNil(), AdmitsTo(ts.WorkspaceID())).
			WithPlaces().
			Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrInvitationNotFound)
		}
		if inv.Source != invitationsource.Workspace {
			return ErrSentByOrganization
		}
		organizationID, err := m.organizationIn(ctx, ts)
		if err != nil {
			return err
		}
		if err := m.countIn(ctx, ts, organizationID, 1); err != nil {
			return err
		}
		places := toPlaces(PlacesOf(inv))
		issuance := issuance{module: m, actor: actor, source: invitationsource.Workspace, organizationID: organizationID, invitedBy: in.InvitedBy, renews: inv.ID}
		out, err = issuance.issue(ctx, ts, lo.FromPtr(inv.Email), places)
		if err != nil {
			return err
		}
		out.Role = places[0].Role
		return nil
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// requireInviterIn refuses an invite, on the transaction ts is bound to, by a member who may no
// longer invite (ADR 0354), and one into a Workspace that admits nobody.
func (m *Module) requireInviterIn(ctx context.Context, ts *scoped.Scoped, userID int64) error {
	if err := m.members.HoldManagerIn(ctx, ts, userID); err != nil {
		return err
	}
	if _, err := m.members.RequireMemberIn(ctx, ts, userID, memberships.PermMembersManage); err != nil {
		return err
	}
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return err
	}
	if suspension.AdmitsNobody(ws) {
		return ErrWorkspaceAdmitsNobody
	}
	return nil
}

// normalizeEmails puts each address in its account email case, refusing the first that is none on
// `emails[i]`, and drops the repeats of an address already seen.
func normalizeEmails(raw []string) ([]emailaddress.Address, error) {
	if err := validation.Items(fieldname.Emails, len(raw), invitationsbounds.InvitationEmailsMinItems, invitationsbounds.InvitationEmailsMaxItems); err != nil {
		return nil, err
	}
	emails := make([]emailaddress.Address, 0, len(raw))
	for i, r := range raw {
		email, err := validation.AccountEmail(fieldpath.Index(fieldname.Emails, i), r)
		if err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return lo.Uniq(emails), nil
}

// placed puts the Workspace of s in an Organization when it is in none yet (ADR 0368), for the daily
// limit is counted over it. It runs before the transaction of the issue, in one of its own.
func (m *Module) placed(ctx context.Context, s *scoped.Scoped) error {
	ws, err := s.Workspace(ctx)
	if err != nil || ws.OrganizationID != nil {
		return err
	}
	return m.organizations.Place(ctx, ws.ID)
}

// organizationIn is the Organization of the Workspace ts is bound to, which placed has given it.
func (m *Module) organizationIn(ctx context.Context, ts *scoped.Scoped) (int64, error) {
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return 0, err
	}
	if ws.OrganizationID == nil {
		return 0, fmt.Errorf("workspace %d is in no Organization", ws.ID)
	}
	return *ws.OrganizationID, nil
}

// countIn counts n more addresses as invited by the Organization in the transaction tx,
// or refuses them all when it has fewer left today. An address counts once for one email, however
// many Workspaces it names (ADR 0411). Every issue counts for the 24 hours after it was
// made, a renewal and a Resend included, and whatever became of its Invitation and of the Workspace
// it was made in: the count is the Organization's InvitedAddress rows, which name neither. A row is
// a fact, so none is deleted by age (rule 9.3, ADR 0215): the count reads the last 24 hours by the
// (organization, created_at) index, and a check deletes nothing. The Organization's lock, taken here
// and held to the end of the transaction, makes the count and the rows one step for all of its
// Workspaces.
func (m *Module) countIn(ctx context.Context, tx events.InTx, organizationID int64, n int) error {
	if err := m.requireLeftIn(ctx, tx, organizationID, n); err != nil {
		return err
	}
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	now := m.now()
	for range n {
		if err := u.InvitedAddress.Create().SetOrganizationID(organizationID).SetCreatedAt(now).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// requireLeftIn refuses n more addresses when the Organization has fewer left today, under its lock,
// held until tx ends. It counts nothing.
func (m *Module) requireLeftIn(ctx context.Context, tx events.InTx, organizationID int64, n int) error {
	if err := m.bus.LockIn(ctx, tx, postgres.OrganizationInvitationsKey(organizationID)); err != nil {
		return err
	}
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	used, err := u.InvitedAddress.Query().
		Where(invitedaddress.OrganizationID(organizationID), invitedaddress.CreatedAtGT(m.now().Add(-24*time.Hour))).
		Count(ctx)
	if err != nil {
		return err
	}
	remaining := max(m.perDay-used, 0)
	if n > remaining {
		return ErrInvitationLimit.Args(map[string]any{"Limit": m.perDay, "Remaining": remaining})
	}
	return nil
}

// issuance carries the terms shared by the invitations issued in one request: who makes them,
// from where, and the pending Invitation a Resend renews (0 for an invite).
type issuance struct {
	module         *Module
	actor          events.Actor
	source         invitationsource.Source
	organizationID int64
	invitedBy      int64
	renews         int64
	// tokenID is the Organization token that invites, 0 for a person, and until its expiry, which
	// the Invitation never outlives.
	tokenID int64
	until   *time.Time
	// mailedAs is the User an agent connection acts for, whom the mail names as the inviter. The
	// Invitation is the connection's: it has no author of its own and works while the connection does.
	mailedAs int64
	// role is the role in the Organization a new Invitation gives, nil for one to Workspaces.
	role *orgrole.Role
}

// pendingOf is the pending Invitations of email that admit to one of the Workspaces ids, with
// their Places: those an Invitation of the address into these Workspaces renews or withdraws.
func pendingOf(u *scoped.Unscoped, email emailaddress.Address, ids []int64) *ent.InvitationQuery {
	return u.Invitation.Query().
		Where(invitation.Email(email), invitation.AcceptedAtIsNil(), AdmitsTo(ids...)).
		WithPlaces().
		Order(ent.Asc(invitation.FieldID))
}

// lockPendingOf locks the pending Invitations a batch to emails into the Workspaces ids renews or
// withdraws, by ascending id, before the first of them is issued: the batch goes in the order the
// addresses were typed, and whoever ends several of these Invitations locks them by their ids.
func lockPendingOf(ctx context.Context, u *scoped.Unscoped, emails []emailaddress.Address, ids []int64) error {
	_, err := u.Invitation.Query().
		Where(invitation.EmailIn(emails...), invitation.AcceptedAtIsNil(), AdmitsTo(ids...)).
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		IDs(ctx)
	return err
}

// issue writes the Invitation of one address into places, on the transaction tx, which holds the
// lock of each of their Workspaces: the pending one that admits to none but these renewed (a fresh
// link, the new Roles), or a new one. Any other pending one of the address loses these Workspaces,
// so that the address has one pending offer of each. It records the Audit entry of each Workspace
// and publishes the one event that mails it.
func (i issuance) issue(ctx context.Context, tx events.InTx, email emailaddress.Address, places []Place) (Issued, error) {
	m := i.module
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return Issued{}, err
	}
	ids := lo.Map(places, func(p Place, _ int) int64 { return p.WorkspaceID })
	held, err := pendingOf(u, email, ids).ForUpdate().All(ctx)
	if err != nil {
		return Issued{}, err
	}
	var renewed *ent.Invitation
	for _, inv := range held {
		within := lo.Every(ids, workspaceIDs(PlacesOf(inv)))
		if renewed == nil && within && (i.renews == 0 || i.renews == inv.ID) {
			renewed = inv
			continue
		}
		if err := m.withdrawIn(ctx, tx, i.actor, inv, ids...); err != nil {
			return Issued{}, err
		}
	}
	if i.renews != 0 && renewed == nil {
		return Issued{}, ErrInvitationNotFound
	}

	// The raw token travels in the invite link and is never stored.
	token := credentials.GenerateTokenSecret()
	inv, err := i.write(ctx, u, renewed, email, credentials.HashSecret(token))
	if err != nil {
		return Issued{}, err
	}
	rows := map[int64]*ent.InvitationWorkspace{}
	if renewed != nil {
		rows = lo.KeyBy(renewed.Edges.Places, func(p *ent.InvitationWorkspace) int64 { return p.WorkspaceID })
	}
	for _, p := range places {
		if err := writePlace(ctx, u.Scoped(p.WorkspaceID), inv.ID, rows[p.WorkspaceID], p.Role); err != nil {
			return Issued{}, err
		}
		if err := i.module.bus.RecordAuditIn(ctx, tx, &events.AuditEntry{
			WorkspaceID: p.WorkspaceID,
			Actor:       i.actor,
			Action:      auditaction.InvitationCreate,
			TargetType:  invitation.Label,
			TargetID:    strconv.FormatInt(inv.ID, 10),
			Diff:        map[string]any{invitationworkspace.FieldRole: events.Became(string(p.Role))},
		}); err != nil {
			return Issued{}, err
		}
	}
	// One email, naming every Workspace; the event is of the first of them.
	if err := i.module.bus.PublishIn(ctx, tx, &identityevents.InvitationCreated{
		WorkspaceID: slices.Min(ids), InvitationID: inv.ID, Email: email.String(), Token: token, InvitedBy: cmp.Or(i.mailedAs, i.invitedBy),
	}); err != nil {
		return Issued{}, err
	}
	return Issued{Invitation: inv, Token: token}, nil
}

// write makes the Invitation row of the issue, or renews renewed.
func (i issuance) write(ctx context.Context, u *scoped.Unscoped, renewed *ent.Invitation, email emailaddress.Address, tokenHash string) (*ent.Invitation, error) {
	expires := i.module.now().Add(InviteTokenTTL)
	if i.until != nil && i.until.Before(expires) {
		expires = *i.until
	}
	// A token with no User invites as nobody, and a person with no token.
	var invitedBy, tokenID *int64
	if i.invitedBy != 0 {
		invitedBy = &i.invitedBy
	}
	if i.tokenID != 0 {
		tokenID = &i.tokenID
	}
	if renewed == nil {
		return u.Invitation.Create().
			SetOrganizationID(i.organizationID).SetSource(i.source).
			SetNillableOrganizationRole(i.role).
			SetEmail(email).SetTokenHash(tokenHash).SetExpiresAt(expires).
			SetNillableInvitedBy(invitedBy).SetNillableOrganizationTokenID(tokenID).
			Save(ctx)
	}
	update := u.Invitation.UpdateOneID(renewed.ID).
		SetOrganizationID(i.organizationID).SetSource(i.source).
		SetTokenHash(tokenHash).SetExpiresAt(expires).
		ClearInvitedBy().ClearOrganizationTokenID()
	optional.Set(invitedBy, update.SetInvitedBy)
	optional.Set(tokenID, update.SetOrganizationTokenID)
	clearPreviousReleaseColumns(update)
	return update.Save(ctx)
}

// writePlace gives role in the Workspace of s to the Invitation id, on the row it has there when it
// has one.
func writePlace(ctx context.Context, s *scoped.Scoped, id int64, row *ent.InvitationWorkspace, role memberrole.Invited) error {
	if row != nil && row.ID != 0 {
		return s.InvitationWorkspace().UpdateOneID(row.ID).SetRole(role).Exec(ctx)
	}
	return s.InvitationWorkspace().Create().SetInvitationID(id).SetRole(role).Exec(ctx)
}

// RevokeInvitation withdraws the scoped Workspace from a pending Invitation and records
// `invitation.revoke`; with no Workspace left the Invitation ends (ADR 0411).
// ErrInvitationNotFound when the Invitation does not admit to the Workspace.
func (m *Module) RevokeInvitation(ctx context.Context, s *scoped.Scoped, actor events.Actor, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		n, err := m.endAllIn(ctx, ts, actor, invitation.ID(id))
		if err == nil && n == 0 {
			return ErrInvitationNotFound
		}
		return err
	})
}

// EndOfInviterIn withdraws the Workspace from the pending Invitations userID sent from its team,
// and answers how many there were, on
// the transaction ts is bound to (ADR 0354): a member who may no longer invite admits no one by a
// link they still hold. It records `invitation.revoke` for each with the system as the actor. The
// change that takes the right away (the teammembers and userdeletion use cases) calls it in the same
// transaction. One made from the Organization works while its author owns that (ADR 0411).
func (m *Module) EndOfInviterIn(ctx context.Context, ts *scoped.Scoped, userID int64) (int, error) {
	return m.endAllIn(ctx, ts, events.Actor{Kind: events.ActorSystem}, sentFromTeamBy(userID))
}

// sentFromTeamBy is the Invitations userID sent from a Workspace's team.
func sentFromTeamBy(userID int64) predicate.Invitation {
	return invitation.And(invitation.InvitedBy(userID), invitation.SourceEQ(invitationsource.Workspace))
}

// HasSentIn reports whether EndOfInviterIn would end an Invitation now. It locks nothing.
func (m *Module) HasSentIn(ctx context.Context, ts *scoped.Scoped, userID int64) (bool, error) {
	return m.pendingIn(ctx, ts, sentFromTeamBy(userID))
}

// HasReceivedIn reports whether EndToIn would end an Invitation now. It locks nothing.
func (m *Module) HasReceivedIn(ctx context.Context, ts *scoped.Scoped, email emailaddress.Address) (bool, error) {
	return m.pendingIn(ctx, ts, invitation.Email(email))
}

// pendingIn reports whether endAllIn would find a pending Invitation which matches.
func (m *Module) pendingIn(ctx context.Context, ts *scoped.Scoped, which predicate.Invitation) (bool, error) {
	u, err := m.bus.UnscopedIn(ts)
	if err != nil {
		return false, err
	}
	return u.Invitation.Query().
		Where(which, invitation.AcceptedAtIsNil(), AdmitsTo(ts.WorkspaceID())).
		Exist(ctx)
}

// EndToIn withdraws the Workspace from the pending Invitations to email, on the transaction ts is
// bound to (ADR 0354): the Role they give was decided before the change that lowers or takes away
// the Membership of the User who holds the address. It answers how many there were. It records `invitation.revoke` with the system
// as the actor. The teammembers use case calls it in the transaction of that change.
func (m *Module) EndToIn(ctx context.Context, ts *scoped.Scoped, email emailaddress.Address) (int, error) {
	return m.endAllIn(ctx, ts, events.Actor{Kind: events.ActorSystem}, invitation.Email(email))
}

// endAllIn withdraws the Workspace of ts from the pending Invitations which match, and answers how
// many there were. One accepted or revoked meanwhile has ended already.
func (m *Module) endAllIn(ctx context.Context, ts *scoped.Scoped, actor events.Actor, which ...predicate.Invitation) (int, error) {
	u, err := m.bus.UnscopedIn(ts)
	if err != nil {
		return 0, err
	}
	invs, err := u.Invitation.Query().
		Where(append(which, invitation.AcceptedAtIsNil(), AdmitsTo(ts.WorkspaceID()))...).
		WithPlaces().
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		All(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, inv := range invs {
		if !slices.Contains(workspaceIDs(PlacesOf(inv)), ts.WorkspaceID()) {
			continue
		}
		if err := m.withdrawIn(ctx, ts, actor, inv, ts.WorkspaceID()); err != nil {
			return 0, err
		}
		n++
	}
	return n, nil
}

// withdrawIn takes the Workspaces of ids out of the pending Invitation inv, locked and loaded with
// all its Places, and records `invitation.revoke` by actor in each it admitted to. An Invitation
// with no Workspace left is deleted. One to be a Billing member names none: withdrawn by whatever
// ends it whole, it is deleted and recorded in the Organization audit log.
func (m *Module) withdrawIn(ctx context.Context, tx events.InTx, actor events.Actor, inv *ent.Invitation, ids ...int64) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	if inv.OrganizationRole != nil {
		if err := m.audit.RecordIn(ctx, u, organizationaudit.RecordInput{
			OrganizationID: lo.FromPtr(inv.OrganizationID), Actor: actor, Entry: organizationaudit.BillingMemberInviteRevoke(inv.ID),
		}); err != nil {
			return err
		}
	}
	left := 0
	for _, p := range PlacesOf(inv) {
		if !slices.Contains(ids, p.WorkspaceID) {
			left++
			continue
		}
		// The row of the previous release has no InvitationWorkspace: it goes with the Invitation.
		if p.ID != 0 {
			if err := u.Scoped(p.WorkspaceID).InvitationWorkspace().DeleteOneID(p.ID).Exec(ctx); err != nil {
				return err
			}
		}
		if err := m.bus.RecordAuditIn(ctx, tx, &events.AuditEntry{
			WorkspaceID: p.WorkspaceID,
			Actor:       actor,
			Action:      auditaction.InvitationRevoke,
			TargetType:  invitation.Label,
			TargetID:    strconv.FormatInt(inv.ID, 10),
		}); err != nil {
			return err
		}
	}
	if left > 0 {
		return nil
	}
	return u.Invitation.DeleteOneID(inv.ID).Exec(ctx)
}
