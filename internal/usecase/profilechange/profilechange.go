// Package profilechange changes a User's own profile and answers what their own answer needs
// afterwards: the change is users' and the roles in Organizations are organizations'.
package profilechange

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// UseCase changes profiles.
type UseCase struct {
	profile       *users.Profile
	organizations *organizations.Module
}

// New builds the use case.
func New(profile *users.Profile, orgs *organizations.Module) *UseCase {
	return &UseCase{profile: profile, organizations: orgs}
}

// Changed is the changed profile with the roles the User holds in Organizations.
type Changed struct {
	users.ProfileChanged

	Roles []*ent.OrganizationRole
}

// Change changes the profile of u (users.Profile.ChangeProfile) and reads their roles.
func (uc *UseCase) Change(ctx context.Context, u *ent.User, c users.ProfileChange) (Changed, error) {
	changed, err := uc.profile.ChangeProfile(ctx, u, c)
	if err != nil {
		return Changed{}, err
	}
	roles, err := uc.organizations.RolesOf(ctx, u.ID)
	if err != nil {
		return Changed{}, err
	}
	return Changed{ProfileChanged: changed, Roles: roles}, nil
}
