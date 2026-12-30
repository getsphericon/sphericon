package signup

import (
	"cmp"
	"context"
	"crypto/rand"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/organizationname"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrOrganizationExists refuses an Organization name given where the Instance's one Organization is
// named already (ADR 0411).
var ErrOrganizationExists = validation.Conflict("signup: the Instance's Organization exists already", i18n.ErrorsOrganizationExists)

// OwnerCreation creates a Verified owner at the Instance operator's request.
type OwnerCreation struct {
	users      *users.Module
	passwords  *credentials.Hasher
	enrollment *Enrollment
	naming     *Naming
}

// NewOwnerCreation builds the shell operation that creates an Owner.
func NewOwnerCreation(accounts *users.Module, passwords *credentials.Hasher, enrollment *Enrollment, naming *Naming) *OwnerCreation {
	return &OwnerCreation{users: accounts, passwords: passwords, enrollment: enrollment, naming: naming}
}

// CreateOwnerInput is the Owner to create; Organization is the name of their Organization, empty
// for the one the names' rule gives.
type CreateOwnerInput struct {
	Email        string
	Name         string
	Organization string
}

// CreatedOwner is what CreateOwner made: the password, returned once, and where the Owner is.
type CreatedOwner struct {
	Password     string
	Organization string
	Workspace    string
}

// CreateOwner is the Instance operator's way to make an Owner from a shell (ADR 0237): a Verified
// User with a generated password, their Organization and their first Workspace. The Organization is
// named in.Organization, else by the company of the address, else by the User; on selfhosted the
// Instance's Organization is joined once it exists, and a name given for it is
// ErrOrganizationExists. The Workspace is named by organizationname.FirstWorkspace. The User's name
// and address are checked by the rules of a User's (users.Module.CreateVerifiedIn), and a taken
// address is users.ErrEmailTaken.
func (m *OwnerCreation) CreateOwner(ctx context.Context, in CreateOwnerInput) (CreatedOwner, error) {
	address, err := validation.AccountEmail(fieldname.Email, in.Email)
	if err != nil {
		return CreatedOwner{}, err
	}
	created := CreatedOwner{Password: rand.Text()}
	hash, err := m.passwords.Hash(created.Password)
	if err != nil {
		return CreatedOwner{}, err
	}
	// The operator hands the User their password themself: no Sign-up was completed, so no welcome.
	_, _, err = m.enrollment.verified(ctx, func(tx *ent.Client) (*ent.User, *Joined, error) {
		usr, err := m.users.CreateVerifiedIn(ctx, tx, users.NewUser{Name: in.Name, Email: address, PasswordHash: hash})
		if err != nil {
			return nil, nil, err
		}
		home, err := m.homeIn(ctx, tx, usr, in.Organization)
		if err != nil {
			return nil, nil, err
		}
		first, err := m.naming.firstWorkspaceIn(ctx, tx, usr, home)
		if err != nil {
			return nil, nil, err
		}
		created.Organization, created.Workspace = home.Name, first.Name
		return usr, nil, nil
	})
	if err != nil {
		return CreatedOwner{}, err
	}
	return created, nil
}

// homeIn is the Organization usr's first Workspace goes to, given the name the operator typed.
func (m *OwnerCreation) homeIn(ctx context.Context, tx *ent.Client, usr *ent.User, given string) (*ent.Organization, error) {
	owner, err := m.naming.organizations.LockHomeIn(ctx, tx, usr)
	if err != nil {
		return nil, err
	}
	existing, err := m.naming.organizations.InstanceOrganizationIn(ctx, tx)
	switch {
	case err != nil:
		return nil, err
	case existing != nil && given != "":
		return nil, ErrOrganizationExists
	case existing != nil:
		return existing, nil
	}
	company, _ := organizationname.FromAddress(usr.Email)
	return m.naming.organizations.FoundIn(ctx, tx, owner, cmp.Or(given, company, usr.Name))
}
