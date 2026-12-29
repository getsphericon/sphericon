package organizations

import (
	"context"
	"fmt"
	"slices"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

var (
	// ErrLastOwner refuses the loss of the role to the only Organization Owner.
	ErrLastOwner = validation.Conflict("organizations: the last Organization Owner keeps the role", i18n.ErrorsOrganizationLastOwner)
	// ErrPersonNotFound is a User who is no active member of a live Workspace of the Organization:
	// one of another Organization and one who does not exist are not told apart.
	ErrPersonNotFound = validation.NotFound("organizations: person not found in the Organization's Workspaces", i18n.ErrorsOrganizationPersonNotFound)
	// ErrNotAnOwner is a removal of the role from a User who does not have it.
	ErrNotAnOwner = validation.NotFound("organizations: the person is not an Organization Owner", i18n.ErrorsOrganizationNotAnOwner)
	// ErrAlreadyOwner refuses a handover to someone who has the role.
	ErrAlreadyOwner = validation.Conflict("organizations: the person is an Organization Owner already", i18n.ErrorsOrganizationAlreadyOwner)
	// ErrOwnsNoWorkspace refuses a handover to a member who is Owner of none of its Workspaces.
	ErrOwnsNoWorkspace = validation.Conflict("organizations: the person owns none of the Organization's Workspaces", i18n.ErrorsOrganizationHandOverNeedsOwner)
)

// LockOwnersIn takes, until tx ends, the lock of the Organization Owners of each of the
// Organizations ids, in ascending order. Every change of who they are takes it, and so does what
// depends on who they are (User deletion). It is taken after the locks of Workspaces and before the
// rows of Memberships (postgres.OrganizationOwnersKey).
func (m *Module) LockOwnersIn(ctx context.Context, tx events.InTx, ids ...int64) error {
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if err := m.bus.LockIn(ctx, tx, postgres.OrganizationOwnersKey(id)); err != nil {
			return fmt.Errorf("lock the Owners of organization %d: %w", id, err)
		}
	}
	return nil
}

// Appoint makes the User userID an Organization Owner of the caller's Organization: an active
// member of a live Workspace of it (ErrPersonNotFound). One who is one already changes nothing.
func (m *Module) Appoint(ctx context.Context, c Caller, userID int64) error {
	return m.changeOwners(ctx, c, userID, func(tx *ent.Client, target *ent.User) error {
		held, err := roleIn(ctx, tx, c.OrganizationID, userID)
		if err != nil || held == orgrole.Owner {
			return err
		}
		if err := m.requireMemberIn(ctx, tx, c.OrganizationID, userID); err != nil {
			return err
		}
		if err := grantOwnerIn(ctx, tx, c.OrganizationID, userID, held); err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor, Entry: organizationaudit.OwnerAppoint(ownerEntry(target)),
		})
	})
}

// OwnerEnded runs, in the transaction of the change, after a User lost their Organization Owner
// role: what stands only as long as the role is built above this module, so the caller ends it.
type OwnerEnded func(tx events.InTx, lost Ownership) error

// RemoveWithInput is whose role is taken, and what ends what lasted only as long as it.
type RemoveWithInput struct {
	UserID int64
	Ended  OwnerEnded
}

// HandOverWithInput is who gets the caller's role, and what ends what lasted only as long as the
// caller's.
type HandOverWithInput struct {
	UserID int64
	Ended  OwnerEnded
}

// RemoveWith takes the role from the Organization Owner userID, who may be the caller:
// ErrNotAnOwner for who has it not, ErrLastOwner for the only one. No Membership changes.
func (m *Module) RemoveWith(ctx context.Context, c Caller, in RemoveWithInput) error {
	userID, ended := in.UserID, in.Ended
	return m.changeOwners(ctx, c, userID, func(tx *ent.Client, target *ent.User) error {
		held, err := roleIn(ctx, tx, c.OrganizationID, userID)
		if err != nil {
			return err
		}
		if held != orgrole.Owner {
			return ErrNotAnOwner
		}
		if err := m.endOwnerIn(ctx, tx, c.OrganizationID, userID); err != nil {
			return err
		}
		if err := ended(tx, Ownership{OrganizationID: c.OrganizationID, UserID: userID}); err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor, Entry: organizationaudit.OwnerRemove(ownerEntry(target)),
		})
	})
}

// HandOverWith moves the caller's role to the User userID, an Owner of a live Workspace of the
// Organization who is told by email: ErrPersonNotFound for who is in none of its Workspaces,
// ErrOwnsNoWorkspace for who owns none, ErrAlreadyOwner for who has the role.
func (m *Module) HandOverWith(ctx context.Context, c Caller, in HandOverWithInput) error {
	userID, ended := in.UserID, in.Ended
	return m.changeOwners(ctx, c, userID, func(tx *ent.Client, target *ent.User) error {
		held, err := roleIn(ctx, tx, c.OrganizationID, userID)
		if err != nil {
			return err
		}
		if held == orgrole.Owner {
			return ErrAlreadyOwner
		}
		if err := m.requireMemberIn(ctx, tx, c.OrganizationID, userID); err != nil {
			return err
		}
		owns, err := m.memberIn(ctx, tx, c.OrganizationID, userID, memberships.OwnerRole())
		if err != nil {
			return err
		}
		if !owns {
			return ErrOwnsNoWorkspace
		}
		from, err := tx.User.Get(ctx, c.UserID)
		if err != nil {
			return err
		}
		if err := grantOwnerIn(ctx, tx, c.OrganizationID, userID, held); err != nil {
			return err
		}
		if err := m.endOwnerIn(ctx, tx, c.OrganizationID, c.UserID); err != nil {
			return err
		}
		if err := ended(tx, Ownership{OrganizationID: c.OrganizationID, UserID: c.UserID}); err != nil {
			return err
		}
		if err := m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor,
			Entry: organizationaudit.HandOver(ownerEntry(from), ownerEntry(target)),
		}); err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, tx, &identityevents.OrganizationHandedOver{
			OrganizationID: c.OrganizationID, UserID: userID, From: from.Name,
		})
	})
}

// changeOwners runs change in one transaction, on the User userID whose role it is about, under
// the lock of the caller's Organization, after the caller is read as its Organization Owner again:
// two who act on each other at once do not both succeed. The User's row is held first, so a User
// deletion, which holds it too and then takes the same lock, is waited for and then seen.
func (m *Module) changeOwners(ctx context.Context, c Caller, userID int64, change func(tx *ent.Client, target *ent.User) error) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		target, err := tx.User.Query().Where(user.ID(userID)).
			ForShare(func(o *sql.LockOptions) { o.Strength = sql.LockKeyShare }).
			Only(ctx)
		if ent.IsNotFound(err) {
			return ErrPersonNotFound
		}
		if err != nil {
			return err
		}
		if err := m.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
			return err
		}
		return change(tx, target)
	})
}

// requireMemberIn refuses with ErrPersonNotFound a User who is no active member of a live
// Workspace of the Organization.
func (m *Module) requireMemberIn(ctx context.Context, tx *ent.Client, organizationID, userID int64) error {
	member, err := m.memberIn(ctx, tx, organizationID, userID)
	if err == nil && !member {
		return ErrPersonNotFound
	}
	return err
}

// memberIn reports whether the User has an active Membership that matches in a live Workspace of
// the Organization.
func (m *Module) memberIn(ctx context.Context, tx *ent.Client, organizationID, userID int64, matching ...predicate.Membership) (bool, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return false, err
	}
	return u.Membership.Query().
		Where(append(matching,
			membership.UserID(userID),
			membership.DeactivatedAtIsNil(),
			membership.HasWorkspaceWith(workspace.OrganizationID(organizationID), workspace.DiscardedAtIsNil()),
		)...).
		Exist(ctx)
}

// roleIn is the role of the User in the Organization, "" for none.
func roleIn(ctx context.Context, tx *ent.Client, organizationID, userID int64) (orgrole.Role, error) {
	held, err := tx.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(organizationID), entorganizationrole.UserID(userID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return held.Role, nil
}

// grantOwnerIn makes the User an Organization Owner, who held the role held, "" for none: a
// Billing member's role becomes that one, which includes theirs.
func grantOwnerIn(ctx context.Context, tx *ent.Client, organizationID, userID int64, held orgrole.Role) error {
	if held == "" {
		return tx.OrganizationRole.Create().
			SetOrganizationID(organizationID).SetUserID(userID).SetRole(orgrole.Owner).
			Exec(ctx)
	}
	return tx.OrganizationRole.Update().
		Where(entorganizationrole.OrganizationID(organizationID), entorganizationrole.UserID(userID)).
		SetRole(orgrole.Owner).
		Exec(ctx)
}

// Ownership is one User's Organization Owner role in one Organization.
type Ownership struct {
	OrganizationID int64
	UserID         int64
}

// endOwnerIn takes the Organization Owner role from the User, under the lock of LockOwnersIn:
// ErrLastOwner when nobody else has it. Every way of losing it but the deletion of the Organization
// ends here, and its caller then ends what lasts only as long as the role (OwnerEnded, LeaveIn).
func (m *Module) endOwnerIn(ctx context.Context, tx *ent.Client, organizationID, userID int64) error {
	others, err := otherOwnersIn(ctx, tx, organizationID, userID)
	if err != nil {
		return err
	}
	if !others {
		return ErrLastOwner
	}
	_, err = tx.OrganizationRole.Delete().
		Where(entorganizationrole.OrganizationID(organizationID), entorganizationrole.UserID(userID)).
		Exec(ctx)
	return err
}

// otherOwnersIn reports whether someone besides the User is an Organization Owner.
func otherOwnersIn(ctx context.Context, tx *ent.Client, organizationID, userID int64) (bool, error) {
	return tx.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(organizationID), entorganizationrole.UserIDNEQ(userID),
			entorganizationrole.RoleEQ(orgrole.Owner)).
		Exist(ctx)
}

// ownedIn is the Organizations the User is an Organization Owner of, in ascending id order.
func ownedIn(ctx context.Context, tx *ent.Client, userID int64) ([]*ent.Organization, error) {
	return tx.Organization.Query().
		Where(organization.HasRolesWith(entorganizationrole.UserID(userID), entorganizationrole.RoleEQ(orgrole.Owner))).
		Order(ent.Asc(organization.FieldID)).
		All(ctx)
}

// SoleOwnedIn locks the Organizations the User owns (LockOwnersIn), for the User deletion of tx,
// which holds the User's row, and answers those where nobody else is an Organization Owner.
func (m *Module) SoleOwnedIn(ctx context.Context, tx *ent.Client, userID int64) ([]*ent.Organization, error) {
	owned, err := ownedIn(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	if err := m.LockOwnersIn(ctx, tx, lo.Map(owned, organizationID)...); err != nil {
		return nil, err
	}
	// Read again under the locks: another Owner may have left meanwhile.
	owned, err = ownedIn(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	var sole []*ent.Organization
	for _, o := range owned {
		others, err := otherOwnersIn(ctx, tx, o.ID, userID)
		if err != nil {
			return nil, err
		}
		if !others {
			sole = append(sole, o)
		}
	}
	return sole, nil
}

// LeaveIn ends the Organization Owner roles of the User who is deleting themself, under the locks
// SoleOwnedIn took in tx, records each in the Organization audit log and answers them, for the
// caller to end what lasted as long as they did.
func (m *Module) LeaveIn(ctx context.Context, tx *ent.Client, leaving *ent.User) ([]Ownership, error) {
	owned, err := ownedIn(ctx, tx, leaving.ID)
	if err != nil {
		return nil, err
	}
	var lost []Ownership
	for _, o := range owned {
		if err := m.endOwnerIn(ctx, tx, o.ID, leaving.ID); err != nil {
			return nil, err
		}
		lost = append(lost, Ownership{OrganizationID: o.ID, UserID: leaving.ID})
		if err := m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: o.ID, Actor: events.SessionActor(leaving.ID, leaving.Name),
			Entry: organizationaudit.OwnerRemove(ownerEntry(leaving)),
		}); err != nil {
			return nil, err
		}
	}
	return lost, nil
}

func organizationID(o *ent.Organization, _ int) int64 { return o.ID }

func ownerEntry(u *ent.User) organizationaudit.Person {
	return organizationaudit.Person{ID: u.ID, Name: u.Name}
}
