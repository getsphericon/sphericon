package invitations

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitedaddress"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/invitationsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The Invitations an Organization Owner makes from the Organization (ADR 0411), and what they do to
// any of its Invitations whole. The caller's Organization role is read again in each transaction.

// OrganizationInviteInput is a batch of Invitations from the Organization: the addresses as typed
// and the Workspaces they all admit to, with a Role in each.
type OrganizationInviteInput struct {
	Emails     []string
	Workspaces []Place
}

// OrganizationSkipped is a Workspace an address was not invited to, in the address's normalized
// form, and why.
type OrganizationSkipped struct {
	Email         emailaddress.Address `json:"email"`
	WorkspaceID   int64                `json:"workspaceId"`
	WorkspaceName string               `json:"workspaceName"`
	Reason        SkipReason           `json:"reason"`
}

// OrganizationInvited is what a batch from the Organization came to: one Invitation for each address
// invited somewhere, in the order they were typed, and what was skipped.
type OrganizationInvited struct {
	Issued  []Issued
	Skipped []OrganizationSkipped
}

// InviteFromOrganization invites each address into the Workspaces of in with one Invitation and one
// email, as Invite does for one Workspace. A Workspace the address is already a member of, or
// Deactivated in, is skipped and named, and the address is invited to the rest. An address counts
// once against the daily limit, and one with nothing left to be invited to not at all. A Workspace
// that is not of the caller's Organization is organizations.ErrWorkspaceNotFound, and one that is
// suspended or deleted ErrWorkspaceAdmitsNobody: nothing is invited then.
//
// A caller with a token (ADR 0412) invites by it: the Invitations work while it does. Under an
// Idempotency-Key the addresses are invited once (ADR 0245): an attempt that takes over one whose
// answer was lost answers what that one invited, with no link, and mails and counts nothing.
func (m *Module) InviteFromOrganization(ctx context.Context, c organizations.Caller, in OrganizationInviteInput) (OrganizationInvited, error) {
	batch, err := batchOf(c, in)
	if err != nil {
		return OrganizationInvited{}, err
	}
	key := operation.OrganizationFromContext(ctx)
	var out OrganizationInvited
	err = m.withinLocks(ctx, c, batch.ids, func(tx events.InTx) error {
		u, err := m.ownerIn(ctx, tx, c)
		if err != nil {
			return err
		}
		if key != 0 {
			made, err := m.keys.MadeInvitations(ctx, u, key)
			if err != nil {
				return err
			}
			if made != nil {
				out, err = invitedBefore(made)
				return err
			}
		}
		planned, err := m.planIn(ctx, tx, c, batch)
		if err != nil {
			return err
		}
		out.Skipped = planned.Skipped
		if err := m.countIn(ctx, tx, c.OrganizationID, len(planned.Invites)); err != nil {
			return err
		}
		if err := lockPendingOf(ctx, u, batch.emails, batch.ids); err != nil {
			return err
		}
		issuance, err := m.organizationIssuance(ctx, u, c)
		if err != nil {
			return err
		}
		for _, invite := range planned.Invites {
			issued, err := issuance.issue(ctx, tx, invite.Email, invite.Places)
			if err != nil {
				return err
			}
			out.Issued = append(out.Issued, issued)
		}
		if key == 0 {
			return nil
		}
		made, err := keptInvited(out)
		if err != nil {
			return err
		}
		return m.keys.KeepInvitations(ctx, u, key, made)
	})
	if err != nil {
		return OrganizationInvited{}, err
	}
	return out, nil
}

// PlannedInvite is an address and the Workspaces an Invitation of it would admit to.
type PlannedInvite struct {
	Email  emailaddress.Address
	Places []Place
}

// OrganizationPlan is what a batch from the Organization would come to: who is invited where, in the
// order the addresses were typed, what is skipped, and the Workspaces named.
type OrganizationPlan struct {
	Invites    []PlannedInvite
	Skipped    []OrganizationSkipped
	Workspaces []*ent.Workspace
	// Replaces is what the pending Invitations of the invited addresses lose to the new ones: their
	// links stop working.
	Replaces []ReplacedInvitation
}

// ReplacedInvitation is the Workspaces, with their Roles, that a pending Invitation of an address
// offers and the new one takes over.
type ReplacedInvitation struct {
	Email  emailaddress.Address
	Places []Place
}

// PreviewFromOrganization is what InviteFromOrganization would do now, under the same refusals, the
// daily limit included. It invites and counts nothing.
func (m *Module) PreviewFromOrganization(ctx context.Context, c organizations.Caller, in OrganizationInviteInput) (OrganizationPlan, error) {
	batch, err := batchOf(c, in)
	if err != nil {
		return OrganizationPlan{}, err
	}
	var out OrganizationPlan
	err = m.withinLocks(ctx, c, batch.ids, func(tx events.InTx) error {
		if _, err := m.ownerIn(ctx, tx, c); err != nil {
			return err
		}
		out, err = m.planIn(ctx, tx, c, batch)
		if err != nil {
			return err
		}
		return m.requireLeftIn(ctx, tx, c.OrganizationID, len(out.Invites))
	})
	if err != nil {
		return OrganizationPlan{}, err
	}
	return out, nil
}

// batch is a batch from the Organization with its addresses normalized and each Workspace named
// once.
type batch struct {
	emails []emailaddress.Address
	places []Place
	ids    []int64
}

// batchOf judges what a batch says by itself.
func batchOf(c organizations.Caller, in OrganizationInviteInput) (batch, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return batch{}, err
	}
	emails, err := normalizeEmails(in.Emails)
	if err != nil {
		return batch{}, err
	}
	places := lo.UniqBy(in.Workspaces, func(p Place) int64 { return p.WorkspaceID })
	if err := validation.Items(fieldname.Workspaces, len(places), invitationsbounds.InvitationWorkspacesMinItems, invitationsbounds.InvitationWorkspacesMaxItems); err != nil {
		return batch{}, err
	}
	return batch{emails: emails, places: places, ids: lo.Map(places, func(p Place, _ int) int64 { return p.WorkspaceID })}, nil
}

// planIn reads what b comes to, on the transaction tx, which holds the lock of each of its
// Workspaces.
func (m *Module) planIn(ctx context.Context, tx events.InTx, c organizations.Caller, b batch) (OrganizationPlan, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return OrganizationPlan{}, err
	}
	found, err := m.organizations.WorkspacesIn(ctx, tx, organizations.WorkspacesInInput{OrganizationID: c.OrganizationID, IDs: b.ids})
	if err != nil {
		return OrganizationPlan{}, err
	}
	if slices.ContainsFunc(found, suspension.AdmitsNobody) {
		return OrganizationPlan{}, ErrWorkspaceAdmitsNobody
	}
	byID := lo.KeyBy(found, func(w *ent.Workspace) int64 { return w.ID })
	members, err := u.Membership.Query().
		Where(membership.WorkspaceIDIn(b.ids...), membership.HasUserWith(user.EmailIn(b.emails...))).
		WithUser().
		All(ctx)
	if err != nil {
		return OrganizationPlan{}, err
	}
	type pair struct {
		email emailaddress.Address
		ws    int64
	}
	skip := lo.SliceToMap(members, func(mem *ent.Membership) (pair, SkipReason) {
		return pair{mem.Edges.User.Email, mem.WorkspaceID}, skipReasonOf(mem)
	})
	out := OrganizationPlan{Workspaces: found}
	for _, email := range b.emails {
		invite := PlannedInvite{Email: email}
		for _, p := range b.places {
			if reason, ok := skip[pair{email, p.WorkspaceID}]; ok {
				out.Skipped = append(out.Skipped, OrganizationSkipped{Email: email, WorkspaceID: p.WorkspaceID, WorkspaceName: byID[p.WorkspaceID].Name, Reason: reason})
				continue
			}
			invite.Places = append(invite.Places, p)
		}
		if len(invite.Places) == 0 {
			continue
		}
		out.Invites = append(out.Invites, invite)
		replaced, err := m.replacedBy(ctx, u, invite)
		if err != nil {
			return OrganizationPlan{}, err
		}
		out.Replaces = append(out.Replaces, replaced...)
	}
	return out, nil
}

// replacedBy is what issuing invite takes from the pending Invitations of its address whose links
// still work.
func (m *Module) replacedBy(ctx context.Context, u *scoped.Unscoped, invite PlannedInvite) ([]ReplacedInvitation, error) {
	ids := lo.Map(invite.Places, func(p Place, _ int) int64 { return p.WorkspaceID })
	held, err := pendingOf(u, invite.Email, ids).Where(invitation.ExpiresAtGT(m.now())).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(held, func(inv *ent.Invitation, _ int) ReplacedInvitation {
		places := lo.Filter(toPlaces(PlacesOf(inv)), func(p Place, _ int) bool { return slices.Contains(ids, p.WorkspaceID) })
		return ReplacedInvitation{Email: invite.Email, Places: places}
	}), nil
}

// organizationIssuance is how c invites from the Organization: a person by their role, a token by
// itself, for no longer than it lasts. An agent connection invites as a token does: its expiry is
// that of an access token, which a refresh moves, so it bounds nothing (ADR 0412).
func (m *Module) organizationIssuance(ctx context.Context, u *scoped.Unscoped, c organizations.Caller) (issuance, error) {
	out := issuance{module: m, actor: c.Actor, source: invitationsource.Organization, organizationID: c.OrganizationID, invitedBy: c.UserID}
	if c.TokenID == 0 {
		return out, nil
	}
	token, err := u.OrganizationToken.Get(ctx, c.TokenID)
	if err != nil {
		return issuance{}, err
	}
	out.source, out.tokenID = invitationsource.Token, c.TokenID
	if token.OauthClientID != nil {
		out.invitedBy, out.mailedAs = 0, c.UserID
		return out, nil
	}
	out.until = token.ExpiresAt
	return out, nil
}

// kept is what an Idempotency-Key keeps of a batch: what its answer says, and no link.
type kept struct {
	Issued  []keptInvitation      `json:"issued"`
	Skipped []OrganizationSkipped `json:"skipped"`
}

type keptInvitation struct {
	ID        int64                `json:"id"`
	Email     emailaddress.Address `json:"email"`
	ExpiresAt time.Time            `json:"expiresAt"`
}

func keptInvited(in OrganizationInvited) ([]byte, error) {
	return json.Marshal(kept{Skipped: in.Skipped, Issued: lo.Map(in.Issued, func(i Issued, _ int) keptInvitation {
		return keptInvitation{ID: i.Invitation.ID, Email: lo.FromPtr(i.Invitation.Email), ExpiresAt: i.Invitation.ExpiresAt}
	})})
}

func invitedBefore(made []byte) (OrganizationInvited, error) {
	var k kept
	if err := json.Unmarshal(made, &k); err != nil {
		return OrganizationInvited{}, err
	}
	return OrganizationInvited{Skipped: k.Skipped, Issued: lo.Map(k.Issued, func(i keptInvitation, _ int) Issued {
		return Issued{Invitation: &ent.Invitation{ID: i.ID, Email: &i.Email, ExpiresAt: i.ExpiresAt}}
	})}, nil
}

// ResendForOrganization renews the whole pending Invitation id of the caller's Organization, made on
// a team or from the Organization: a fresh link, mailed, that admits to every Workspace it named.
// It becomes an Invitation of the Organization, the caller's (ADR 0354). It counts against the daily
// limit. ErrWorkspaceAdmitsNobody when none of its Workspaces takes a member now. One to be a
// Billing member names none and is renewed as it is.
func (m *Module) ResendForOrganization(ctx context.Context, c organizations.Caller, id int64) (Issued, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return Issued{}, err
	}
	// Which Workspaces to lock is read first; the Invitation is read again under the locks.
	named, seen, err := m.ofOrganization(ctx, m.unscoped, c.OrganizationID, id, false)
	if err != nil {
		return Issued{}, err
	}
	// An erased Workspace among those it named takes no lock.
	ids := lo.Filter(workspaceIDs(PlacesOf(seen)), func(ws int64, _ int) bool { return named[ws] != nil })
	var out Issued
	err = m.withinLocks(ctx, c, ids, func(tx events.InTx) error {
		u, err := m.ownerIn(ctx, tx, c)
		if err != nil {
			return err
		}
		// The daily limit's key before the Invitation's row, the order of an invite.
		if err := m.bus.LockIn(ctx, tx, postgres.OrganizationInvitationsKey(c.OrganizationID)); err != nil {
			return err
		}
		// Its row is held: an acceptance in flight is waited for, then seen.
		found, inv, err := m.ofOrganization(ctx, u, c.OrganizationID, id, true)
		if err != nil {
			return err
		}
		issuance := issuance{module: m, actor: c.Actor, source: invitationsource.Organization, organizationID: c.OrganizationID, invitedBy: c.UserID, renews: inv.ID}
		if inv.OrganizationRole != nil {
			if err := m.countIn(ctx, tx, c.OrganizationID, 1); err != nil {
				return err
			}
			out, err = issuance.issueBilling(ctx, tx, lo.FromPtr(inv.Email), inv)
			return err
		}
		places := lo.Filter(toPlaces(PlacesOf(inv)), func(p Place, _ int) bool { return found[p.WorkspaceID] != nil })
		if !slices.ContainsFunc(places, func(p Place) bool { return !suspension.AdmitsNobody(found[p.WorkspaceID]) }) {
			return ErrWorkspaceAdmitsNobody
		}
		if err := m.countIn(ctx, tx, c.OrganizationID, 1); err != nil {
			return err
		}
		out, err = issuance.issue(ctx, tx, lo.FromPtr(inv.Email), places)
		return err
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// RevokeForOrganization ends the whole pending Invitation id of the caller's Organization, and
// records `invitation.revoke` in each Workspace it admitted to, or the end of one to be a Billing
// member in the Organization audit log.
func (m *Module) RevokeForOrganization(ctx context.Context, c organizations.Caller, id int64) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	return m.withinLocks(ctx, c, nil, func(tx events.InTx) error {
		u, err := m.ownerIn(ctx, tx, c)
		if err != nil {
			return err
		}
		_, inv, err := m.ofOrganization(ctx, u, c.OrganizationID, id, true)
		if err != nil {
			return err
		}
		return m.withdrawIn(ctx, tx, c.Actor, inv, workspaceIDs(PlacesOf(inv))...)
	})
}

// EndOfOrganizationOwnerInInput is the Organization Owner role that was lost, and the agent
// connections of its holder that ended with it.
type EndOfOrganizationOwnerInInput struct {
	Lost        organizations.Ownership
	Connections []int64
}

// EndOfOrganizationOwnerIn ends the pending Invitations the lost owner made from the Organization, and
// those sent by the agent connections of theirs that ended with the role, on the
// transaction tx, and records `invitation.revoke` in each Workspace with the system as the actor:
// they work while their author is an Organization Owner (ADR 0411). The change that takes the role
// away calls it in its transaction. An acceptance and the lookup of a link read the role too.
func (m *Module) EndOfOrganizationOwnerIn(ctx context.Context, tx events.InTx, in EndOfOrganizationOwnerInInput) error {
	return m.endWholeIn(ctx, tx, invitation.Or(
		invitation.And(invitation.OrganizationID(in.Lost.OrganizationID), invitation.InvitedBy(in.Lost.UserID),
			invitation.SourceEQ(invitationsource.Organization)),
		sentWithTokens(in.Connections),
	))
}

// sentWithTokens is the Invitations made with the Organization tokens or agent connections ids.
func sentWithTokens(ids []int64) predicate.Invitation {
	return invitation.And(invitation.OrganizationTokenIDIn(ids...), invitation.SourceEQ(invitationsource.Token))
}

// LockSentInInput is a User and the agent connections of theirs that sent Invitations.
type LockSentInInput struct {
	UserID      int64
	Connections []int64
}

// LockSentIn locks, on the transaction tx, every pending Invitation that the User or one of
// the agent connections sent, by ascending id. A User deletion calls it before it ends them one
// Organization and one Workspace after another, which is not the order of their ids.
func (m *Module) LockSentIn(ctx context.Context, tx events.InTx, in LockSentInInput) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = u.Invitation.Query().
		Where(invitation.AcceptedAtIsNil(), invitation.Or(invitation.InvitedBy(in.UserID), sentWithTokens(in.Connections))).
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		IDs(ctx)
	return err
}

// EndOfTokensIn is EndOfOrganizationOwnerIn for the pending Invitations made with the Organization
// tokens and agent connections tokenIDs, which work while they do (ADR 0412). Their revocation
// calls it.
func (m *Module) EndOfTokensIn(ctx context.Context, tx events.InTx, tokenIDs ...int64) error {
	if len(tokenIDs) == 0 {
		return nil
	}
	return m.endWholeIn(ctx, tx, sentWithTokens(tokenIDs))
}

// endWholeIn ends the pending Invitations which match, on the transaction tx, by the system.
func (m *Module) endWholeIn(ctx context.Context, tx events.InTx, which predicate.Invitation) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	invs, err := u.Invitation.Query().
		Where(which, invitation.AcceptedAtIsNil()).
		WithPlaces().
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		All(ctx)
	if err != nil {
		return err
	}
	for _, inv := range invs {
		if err := m.withdrawIn(ctx, tx, events.Actor{Kind: events.ActorSystem}, inv, workspaceIDs(PlacesOf(inv))...); err != nil {
			return err
		}
	}
	return nil
}

// LockOfPersonInInput is a person, by their address and their User, and the Organization and
// Workspaces whose Invitations are locked.
type LockOfPersonInInput struct {
	OrganizationID int64
	Email          emailaddress.Address
	UserID         int64
	WorkspaceIDs   []int64
}

// LockOfPersonIn locks, on the transaction tx, the pending Invitations into one of those
// Workspaces, or to be a Billing member of the Organization, that are to the person's address or were made by them, in the order of their
// ids. A change that takes a person's access away calls it before it reads their Memberships: an
// acceptance in flight holds its Invitation's row, so this waits for it and the Memberships it made
// are then seen, and one that comes later finds the Invitation ended.
func (m *Module) LockOfPersonIn(ctx context.Context, tx events.InTx, in LockOfPersonInInput) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = u.Invitation.Query().
		Where(
			invitation.AcceptedAtIsNil(),
			invitation.Or(AdmitsTo(in.WorkspaceIDs...), BillingOf(in.OrganizationID)),
			invitation.Or(invitation.Email(in.Email), invitation.InvitedBy(in.UserID)),
		).
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		IDs(ctx)
	return err
}

// withinLocks runs write in a transaction that holds the lock of each Workspace of ids, which are
// checked to be of c's Organization before any is locked (organizations.ErrWorkspaceNotFound).
func (m *Module) withinLocks(ctx context.Context, c organizations.Caller, ids []int64, write func(tx events.InTx) error) error {
	scopes, err := m.organizations.ScopesOf(ctx, c, ids)
	if err != nil {
		return err
	}
	return m.bus.WithinWorkspaceLocksTx(ctx, scopes, write)
}

// ownerIn is the access across Workspaces on tx for a caller who is still an Organization Owner,
// whose role it holds against a removal until the transaction ends. It holds the Organization
// against its deletion first (RequireOwnerIn), so before any Invitation's row.
func (m *Module) ownerIn(ctx context.Context, tx events.InTx, c organizations.Caller) (*scoped.Unscoped, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return u, m.organizations.RequireOwnerIn(ctx, tx, c)
}

// ofOrganization is the pending Invitation id of the Organization with its Places, its row locked
// when lock is set, and the Organization's Workspaces that are not erased.
func (m *Module) ofOrganization(ctx context.Context, u *scoped.Unscoped, organizationID, id int64, lock bool) (map[int64]*ent.Workspace, *ent.Invitation, error) {
	found, err := u.Workspace.Query().
		Where(workspace.OrganizationID(organizationID), workspace.ErasedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}
	byID := lo.KeyBy(found, func(w *ent.Workspace) int64 { return w.ID })
	query := u.Invitation.Query().
		Where(
			invitation.ID(id),
			invitation.AcceptedAtIsNil(),
			invitation.Or(invitation.OrganizationID(organizationID), invitation.And(invitation.OrganizationIDIsNil(), AdmitsTo(lo.Keys(byID)...))),
		).
		WithPlaces()
	if lock {
		query = query.ForUpdate()
	}
	inv, err := query.Only(ctx)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrInvitationNotFound)
	}
	return byID, inv, nil
}

// EndOfOrganizationIn removes, on tx, every pending Invitation of the Organization and its counted
// addresses, for the deletion of the Organization. An acceptance in flight holds its Invitation's
// row, so it is waited for.
func (m *Module) EndOfOrganizationIn(ctx context.Context, tx events.InTx, organizationID int64) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = u.Invitation.Delete().
		Where(invitation.OrganizationID(organizationID), invitation.AcceptedAtIsNil()).
		Exec(ctx)
	if err != nil {
		return err
	}
	_, err = u.InvitedAddress.Delete().Where(invitedaddress.OrganizationID(organizationID)).Exec(ctx)
	return err
}
