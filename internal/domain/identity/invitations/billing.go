package invitations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The Invitation to be a Billing member (ADR 0411): one of the Organization that names the role and
// no Workspace. It is resent, revoked and counted as the Organization's others are, and each change
// of it is recorded in the Organization audit log.

// BillingOf is the Invitations to be a Billing member of the Organization.
func BillingOf(organizationID int64) predicate.Invitation {
	return invitation.And(invitation.OrganizationID(organizationID), invitation.OrganizationRoleEQ(orgrole.BillingMember))
}

// InviteBillingMember makes the holder of the address typed a Billing member of the caller's
// Organization. A User among its people (a Membership in one of its Workspaces not yet erased, or a
// role in it) gets the role at once, and the answer is nil: a pending Invitation to it is ended.
// Anybody else is mailed an Invitation, or their pending one renewed, which counts against the
// daily number of invited addresses (ErrInvitationLimit). One who is a Billing member already
// changes nothing; an Organization Owner is organizations.ErrOwnerHasBilling.
func (m *Module) InviteBillingMember(ctx context.Context, c organizations.Caller, typed string) (*Issued, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return nil, err
	}
	email, err := validation.AccountEmail(fieldname.Email, typed)
	if err != nil {
		return nil, err
	}
	var out *Issued
	err = m.bus.WithinUnscopedTx(ctx, func(u *scoped.Unscoped) error {
		if err := m.organizations.HoldActorIn(ctx, u, c); err != nil {
			return err
		}
		// An appointment of the person waits, so the role read here is the one that stands.
		if err := m.organizations.LockOwnersIn(ctx, u, c.OrganizationID); err != nil {
			return err
		}
		if err := m.organizations.RequireOwnerIn(ctx, u, c); err != nil {
			return err
		}
		// Held from before the person is read, so that two invites of one address make one.
		if err := m.bus.LockIn(ctx, u, postgres.OrganizationInvitationsKey(c.OrganizationID)); err != nil {
			return err
		}
		person, err := u.User.Query().
			Where(user.Email(email), user.Or(
				user.HasOrganizationRolesWith(entorganizationrole.OrganizationID(c.OrganizationID)),
				user.HasMembershipsWith(membership.HasWorkspaceWith(workspace.OrganizationID(c.OrganizationID), workspace.ErasedAtIsNil())),
			)).
			Only(ctx)
		switch {
		case ent.IsNotFound(err):
			out, err = m.inviteBillingIn(ctx, u, c, email)
			return err
		case err != nil:
			return err
		}
		if err := m.organizations.RefuseBillingOfOwnerIn(ctx, u, organizations.RoleInInput{OrganizationID: c.OrganizationID, UserID: person.ID}); err != nil {
			return err
		}
		if _, err := m.EndBillingInvitationsIn(ctx, u, EndBillingInput{OrganizationID: c.OrganizationID, Email: email, Actor: c.Actor}); err != nil {
			return err
		}
		return m.organizations.GiveBillingMemberIn(ctx, u, organizations.BillingMember{
			OrganizationID: c.OrganizationID, UserID: person.ID, Name: person.Name, Actor: c.Actor,
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// inviteBillingIn mails email an Invitation to be a Billing member, on the transaction of u, which
// holds the Organization's lock of invited addresses.
func (m *Module) inviteBillingIn(ctx context.Context, u *scoped.Unscoped, c organizations.Caller, email emailaddress.Address) (*Issued, error) {
	pending, err := u.Invitation.Query().
		Where(invitation.Email(email), invitation.AcceptedAtIsNil(), BillingOf(c.OrganizationID)).
		ForUpdate().
		All(ctx)
	if err != nil {
		return nil, err
	}
	if err := m.countIn(ctx, u, c.OrganizationID, 1); err != nil {
		return nil, err
	}
	issuance := issuance{
		module: m, actor: c.Actor, source: invitationsource.Organization, organizationID: c.OrganizationID,
		invitedBy: c.UserID, role: new(orgrole.BillingMember),
	}
	var renewed *ent.Invitation
	if len(pending) > 0 {
		renewed = pending[0]
	}
	out, err := issuance.issueBilling(ctx, u, email, renewed)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// issueBilling writes the Invitation of email to be a Billing member, or renews renewed with a fresh
// link, records it and publishes the event that mails it.
func (i issuance) issueBilling(ctx context.Context, tx events.InTx, email emailaddress.Address, renewed *ent.Invitation) (Issued, error) {
	u, err := i.module.bus.UnscopedIn(tx)
	if err != nil {
		return Issued{}, err
	}
	// The raw token travels in the invite link and is never stored.
	token := credentials.GenerateTokenSecret()
	inv, err := i.write(ctx, u, renewed, email, credentials.HashSecret(token))
	if err != nil {
		return Issued{}, err
	}
	if err := i.module.audit.RecordIn(ctx, u, organizationaudit.RecordInput{
		OrganizationID: i.organizationID, Actor: i.actor, Entry: organizationaudit.BillingMemberInvite(inv.ID),
	}); err != nil {
		return Issued{}, err
	}
	if err := i.module.bus.PublishIn(ctx, tx, &identityevents.BillingInvitationCreated{
		InvitationID: inv.ID, Email: email.String(), Token: token, InvitedBy: i.invitedBy,
	}); err != nil {
		return Issued{}, err
	}
	return Issued{Invitation: inv, Token: token}, nil
}

// EndBillingInput is the address whose Invitation to be a Billing member of the Organization ends,
// and who ends it.
type EndBillingInput struct {
	OrganizationID int64
	Email          emailaddress.Address
	Actor          events.Actor
}

// HasBillingInvitationInInput is an address and the Organization it may be invited to as a Billing
// member.
type HasBillingInvitationInInput struct {
	OrganizationID int64
	Email          emailaddress.Address
}

// HasBillingInvitationIn reports whether EndBillingInvitationsIn would end an Invitation of the
// address now. It locks nothing.
func (m *Module) HasBillingInvitationIn(ctx context.Context, tx events.InTx, in HasBillingInvitationInInput) (bool, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return false, err
	}
	return u.Invitation.Query().
		Where(invitation.Email(in.Email), invitation.AcceptedAtIsNil(), BillingOf(in.OrganizationID)).
		Exist(ctx)
}

// EndBillingInvitationsIn ends, on the transaction tx, the pending Invitations of the address to be
// a Billing member of the Organization, records each in its audit log and answers how many there
// were.
func (m *Module) EndBillingInvitationsIn(ctx context.Context, tx events.InTx, in EndBillingInput) (int, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return 0, err
	}
	invs, err := u.Invitation.Query().
		Where(invitation.Email(in.Email), invitation.AcceptedAtIsNil(), BillingOf(in.OrganizationID)).
		Order(ent.Asc(invitation.FieldID)).
		ForUpdate().
		All(ctx)
	if err != nil {
		return 0, err
	}
	for _, inv := range invs {
		if err := m.withdrawIn(ctx, tx, in.Actor, inv); err != nil {
			return 0, err
		}
	}
	return len(invs), nil
}

// LockBillingIn takes, on the transaction tx, the lock an acceptance of an Invitation to be a
// Billing member writes the role under (organizations.Module.LockOwnersIn). It is taken before the
// Invitation's row, the order of the invite that ends it.
func (m *Module) LockBillingIn(ctx context.Context, tx events.InTx, inv *ent.Invitation) error {
	return m.organizations.LockOwnersIn(ctx, tx, lo.FromPtr(inv.OrganizationID))
}

// AcceptBillingInput is an Invitation to be a Billing member and the User who accepted it.
type AcceptBillingInput struct {
	Invitation *ent.Invitation
	User       *ent.User
}

// AcceptBillingIn gives the User who accepted an Invitation to be a Billing member the role, on the
// transaction of the acceptance.
func (m *Module) AcceptBillingIn(ctx context.Context, tx events.InTx, in AcceptBillingInput) error {
	inv, u := in.Invitation, in.User
	return m.organizations.GiveBillingMemberIn(ctx, tx, organizations.BillingMember{
		OrganizationID: lo.FromPtr(inv.OrganizationID), UserID: u.ID, Name: u.Name, Actor: events.SessionActor(u.ID, u.Name),
	})
}
