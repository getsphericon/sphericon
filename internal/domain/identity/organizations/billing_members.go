package organizations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The Billing member role (ADR 0411): a row of the Organization's roles that opens its Billing page
// and nothing else. Every change of it is one entry of the Organization audit log.

var (
	// ErrOwnerHasBilling refuses making an Organization Owner a Billing member: their role includes
	// what that one does, and a User has one role in an Organization.
	ErrOwnerHasBilling = validation.Conflict("organizations: an Organization Owner opens Billing already", i18n.ErrorsOrganizationOwnerHasBilling)
	// ErrNotBillingMember is a removal of the role from a User who does not have it.
	ErrNotBillingMember = validation.NotFound("organizations: the person is not a Billing member", i18n.ErrorsOrganizationNotBillingMember)
)

// BillingMember is a User whose Billing member role in an Organization changes, their name as the
// Organization audit log keeps it, and who changes it.
type BillingMember struct {
	OrganizationID int64
	UserID         int64
	Name           string
	Actor          events.Actor
}

// RefuseBillingOfOwnerIn is ErrOwnerHasBilling when the User is an Organization Owner, read on the
// transaction tx.
func (m *Module) RefuseBillingOfOwnerIn(ctx context.Context, tx events.InTx, in RoleInInput) error {
	held, err := m.RoleIn(ctx, tx, in)
	if err != nil {
		return err
	}
	if held != nil && held.Role == orgrole.Owner {
		return ErrOwnerHasBilling
	}
	return nil
}

// GiveBillingMemberIn gives the role on the transaction tx and records it. A User who has a role in
// the Organization already, either of the two, keeps it and nothing is recorded.
func (m *Module) GiveBillingMemberIn(ctx context.Context, tx events.InTx, in BillingMember) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	err = u.OrganizationRole.Create().
		SetOrganizationID(in.OrganizationID).
		SetUserID(in.UserID).
		SetRole(orgrole.BillingMember).
		OnConflictColumns(entorganizationrole.FieldUserID, entorganizationrole.FieldOrganizationID).
		DoNothing().
		Exec(ctx)
	inserted, err := db.Inserted(err)
	if err != nil || !inserted {
		return err
	}
	return m.audit.RecordIn(ctx, u, organizationaudit.RecordInput{
		OrganizationID: in.OrganizationID, Actor: in.Actor,
		Entry: organizationaudit.BillingMemberAdd(organizationaudit.Person{ID: in.UserID, Name: in.Name}),
	})
}

// EndBillingMemberIn takes the role from the User on the transaction tx and records it, and reports
// whether they had it. It never takes the role of an Organization Owner.
func (m *Module) EndBillingMemberIn(ctx context.Context, tx events.InTx, in BillingMember) (bool, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return false, err
	}
	n, err := u.OrganizationRole.Delete().
		Where(
			entorganizationrole.OrganizationID(in.OrganizationID),
			entorganizationrole.UserID(in.UserID),
			entorganizationrole.RoleEQ(orgrole.BillingMember),
		).
		Exec(ctx)
	if err != nil || n == 0 {
		return false, err
	}
	return true, m.audit.RecordIn(ctx, u, organizationaudit.RecordInput{
		OrganizationID: in.OrganizationID, Actor: in.Actor,
		Entry: organizationaudit.BillingMemberRemove(organizationaudit.Person{ID: in.UserID, Name: in.Name}),
	})
}

// LeaveBillingIn ends the Billing member roles of the User who is deleting themself, in the
// transaction tx of the deletion, and records each.
func (m *Module) LeaveBillingIn(ctx context.Context, tx *ent.Client, leaving *ent.User) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	held, err := u.OrganizationRole.Query().
		Where(entorganizationrole.UserID(leaving.ID), entorganizationrole.RoleEQ(orgrole.BillingMember)).
		Order(ent.Asc(entorganizationrole.FieldOrganizationID)).
		All(ctx)
	if err != nil {
		return err
	}
	for _, r := range held {
		if _, err := m.EndBillingMemberIn(ctx, tx, BillingMember{
			OrganizationID: r.OrganizationID, UserID: leaving.ID, Name: leaving.Name,
			Actor: events.SessionActor(leaving.ID, leaving.Name),
		}); err != nil {
			return err
		}
	}
	return nil
}

// RemoveBillingMember takes the role from the User userID in the caller's Organization, for an
// Organization Owner: ErrNotBillingMember for who does not have it.
func (m *Module) RemoveBillingMember(ctx context.Context, c Caller, userID int64) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		if err := m.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
			return err
		}
		held, err := m.RoleIn(ctx, tx, RoleInInput{OrganizationID: c.OrganizationID, UserID: userID})
		if err != nil {
			return fmt.Errorf("read the role of user %d: %w", userID, err)
		}
		if held == nil {
			return ErrNotBillingMember
		}
		ended, err := m.EndBillingMemberIn(ctx, tx, BillingMember{
			OrganizationID: c.OrganizationID, UserID: userID, Name: held.Edges.User.Name, Actor: c.Actor,
		})
		if err == nil && !ended {
			return ErrNotBillingMember
		}
		return err
	})
}
