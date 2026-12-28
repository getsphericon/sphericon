package invitations

import (
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitedaddress"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/invitationsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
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
	Email         emailaddress.Address
	WorkspaceID   int64
	WorkspaceName string
	Reason        SkipReason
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
func (m *Module) InviteFromOrganization(ctx context.Context, c organizations.Caller, in OrganizationInviteInput) (OrganizationInvited, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return OrganizationInvited{}, err
	}
	emails, err := normalizeEmails(in.Emails)
	if err != nil {
		return OrganizationInvited{}, err
	}
	places := lo.UniqBy(in.Workspaces, func(p Place) int64 { return p.WorkspaceID })
	if err := validation.Items(fieldname.Workspaces, len(places), invitationsbounds.InvitationWorkspacesMinItems, invitationsbounds.InvitationWorkspacesMaxItems); err != nil {
		return OrganizationInvited{}, err
	}
	ids := lo.Map(places, func(p Place, _ int) int64 { return p.WorkspaceID })
	var out OrganizationInvited
	err = m.withinLocks(ctx, ids, func(tx events.InTx) error {
		u, err := m.ownerIn(ctx, tx, c)
		if err != nil {
			return err
		}
		found, err := m.organizations.WorkspacesIn(ctx, tx, organizations.WorkspacesInInput{OrganizationID: c.OrganizationID, IDs: ids})
		if err != nil {
			return err
		}
		if slices.ContainsFunc(found, suspension.AdmitsNobody) {
			return ErrWorkspaceAdmitsNobody
		}
		byID := lo.KeyBy(found, func(w *ent.Workspace) int64 { return w.ID })
		members, err := u.Membership.Query().
			Where(membership.WorkspaceIDIn(ids...), membership.HasUserWith(user.EmailIn(emails...))).
			WithUser().
			All(ctx)
		if err != nil {
			return err
		}
		type pair struct {
			email emailaddress.Address
			ws    int64
		}
		skip := lo.SliceToMap(members, func(mem *ent.Membership) (pair, SkipReason) {
			return pair{mem.Edges.User.Email, mem.WorkspaceID}, skipReasonOf(mem)
		})
		invitable := map[emailaddress.Address][]Place{}
		for _, email := range emails {
			for _, p := range places {
				if reason, ok := skip[pair{email, p.WorkspaceID}]; ok {
					out.Skipped = append(out.Skipped, OrganizationSkipped{Email: email, WorkspaceID: p.WorkspaceID, WorkspaceName: byID[p.WorkspaceID].Name, Reason: reason})
					continue
				}
				invitable[email] = append(invitable[email], p)
			}
		}
		if err := m.countIn(ctx, tx, c.OrganizationID, len(invitable)); err != nil {
			return err
		}
		issuance := issuance{module: m, actor: c.Actor, source: invitationsource.Organization, organizationID: c.OrganizationID, invitedBy: c.UserID}
		for _, email := range emails {
			if len(invitable[email]) == 0 {
				continue
			}
			issued, err := issuance.issue(ctx, tx, email, invitable[email])
			if err != nil {
				return err
			}
			out.Issued = append(out.Issued, issued)
		}
		return nil
	})
	if err != nil {
		return OrganizationInvited{}, err
	}
	return out, nil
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
	_, seen, err := m.ofOrganization(ctx, m.unscoped, c.OrganizationID, id, false)
	if err != nil {
		return Issued{}, err
	}
	var out Issued
	err = m.withinLocks(ctx, workspaceIDs(PlacesOf(seen)), func(tx events.InTx) error {
		u, err := m.ownerIn(ctx, tx, c)
		if err != nil {
			return err
		}
		found, inv, err := m.ofOrganization(ctx, u, c.OrganizationID, id, false)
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
	return m.withinLocks(ctx, nil, func(tx events.InTx) error {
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

// EndOfOrganizationOwnerIn ends the pending Invitations the lost owner made from the Organization, on the
// transaction tx, and records `invitation.revoke` in each Workspace with the system as the actor:
// they work while their author is an Organization Owner (ADR 0411). The change that takes the role
// away calls it in its transaction. An acceptance and the lookup of a link read the role too.
func (m *Module) EndOfOrganizationOwnerIn(ctx context.Context, tx events.InTx, lost organizations.Ownership) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	invs, err := u.Invitation.Query().
		Where(invitation.OrganizationID(lost.OrganizationID), invitation.InvitedBy(lost.UserID),
			invitation.SourceEQ(invitationsource.Organization), invitation.AcceptedAtIsNil()).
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

// withinLocks runs write in a transaction that holds the lock of each Workspace of ids.
func (m *Module) withinLocks(ctx context.Context, ids []int64, write func(tx events.InTx) error) error {
	scopes := lo.Map(ids, func(id int64, _ int) *ent.Scoped { return m.unscoped.Scoped(id) })
	return m.bus.WithinWorkspaceLocksTx(ctx, scopes, write)
}

// ownerIn is the access across Workspaces on tx for a caller who is still an Organization Owner,
// whose role it holds against a removal until the transaction ends.
func (m *Module) ownerIn(ctx context.Context, tx events.InTx, c organizations.Caller) (*ent.Unscoped, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return u, m.organizations.RequireOwnerIn(ctx, tx, c)
}

// ofOrganization is the pending Invitation id of the Organization with its Places, its row locked
// when lock is set, and the Organization's Workspaces that are not erased.
func (m *Module) ofOrganization(ctx context.Context, u *ent.Unscoped, organizationID, id int64, lock bool) (map[int64]*ent.Workspace, *ent.Invitation, error) {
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
