package signup

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/organizationname"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrNamingNotDue refuses naming an Organization by a person who is not to name one
// (organizations.Module.NamingDue): on selfhosted, once the Instance's Organization exists.
var ErrNamingNotDue = validation.Conflict("signup: the person has no Organization to name", i18n.ErrorsOrganizationNamingNotDue)

// Naming is the step after the verification of a person who joined no Workspace: they name their
// Organization, and their first Workspace is made with it (ADR 0411).
type Naming struct {
	bus            *events.Bus
	users          *users.Module
	memberships    *memberships.Module
	organizations  *organizations.Module
	defaultSendCap *suspension.DefaultSendCap
}

// NamingModules are the modules a first Organization and Workspace are made through.
type NamingModules struct {
	Users          *users.Module
	Memberships    *memberships.Module
	Organizations  *organizations.Module
	DefaultSendCap *suspension.DefaultSendCap
}

// NewNaming builds the naming of a first Organization.
func NewNaming(bus *events.Bus, mods NamingModules) *Naming {
	return &Naming{bus: bus, users: mods.Users, memberships: mods.Memberships, organizations: mods.Organizations,
		defaultSendCap: mods.DefaultSendCap}
}

// NamingOffer is what the naming screen starts from: whether the person is to name an
// Organization, and the name its field is filled in with, empty for none.
type NamingOffer struct {
	Due  bool
	Name string
}

// Offer answers what usr is asked (organizations.Module.NamingDue), with the company of their
// address as the name (organizationname.FromAddress).
func (m *Naming) Offer(ctx context.Context, usr *ent.User) (NamingOffer, error) {
	due, err := m.organizations.NamingDue(ctx, usr.ID)
	if err != nil || !due {
		return NamingOffer{}, err
	}
	name, _ := organizationname.FromAddress(usr.Email)
	return NamingOffer{Due: true, Name: name}, nil
}

// Name makes the Organization named name and the first Workspace of the Verified User userID, who
// owns both, in one transaction: the Workspace is named by organizationname.FirstWorkspace and
// starts with the default Send cap. A repeat makes nothing and answers the Workspace the User made.
// A person who is not to name an Organization is ErrNamingNotDue.
func (m *Naming) Name(ctx context.Context, userID int64, name string) (*ent.Workspace, error) {
	var first *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		usr, err := m.users.VerifiedIn(ctx, tx, userID)
		if err != nil {
			return err
		}
		owner, err := m.organizations.LockHomeIn(ctx, tx, usr)
		if err != nil {
			return err
		}
		// Read under the lock: a request beside this one may have made it.
		if first, err = m.memberships.CreatedByIn(ctx, tx, userID); err != nil || first != nil {
			return err
		}
		due, err := m.organizations.NamingDueIn(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !due {
			return ErrNamingNotDue
		}
		home, err := m.organizations.FoundIn(ctx, tx, owner, name)
		if err != nil {
			return err
		}
		first, err = m.firstWorkspaceIn(ctx, tx, usr, home)
		return err
	})
	if err != nil {
		return nil, err
	}
	return first, nil
}

// firstWorkspaceIn makes the first Workspace of usr in the Organization home, in tx.
func (m *Naming) firstWorkspaceIn(ctx context.Context, tx *ent.Client, usr *ent.User, home *ent.Organization) (*ent.Workspace, error) {
	sendCap, err := m.defaultSendCap.StartingIn(ctx, tx)
	if err != nil {
		return nil, err
	}
	return m.memberships.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{
		Creator: usr, Name: organizationname.FirstWorkspace(home.Name, usr.Email), SendCap: sendCap, OrganizationID: home.ID,
	})
}
