package signup

import (
	"context"
	"crypto/rand"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// OwnerCreation creates a Verified owner at the Instance operator's request.
type OwnerCreation struct {
	users      *users.Module
	passwords  *credentials.Hasher
	enrollment *Enrollment
}

// NewOwnerCreation builds the shell operation that creates an Owner.
func NewOwnerCreation(accounts *users.Module, passwords *credentials.Hasher, enrollment *Enrollment) *OwnerCreation {
	return &OwnerCreation{users: accounts, passwords: passwords, enrollment: enrollment}
}

// CreateOwner is the Instance operator's way to make an Owner from a shell (ADR 0042): a
// Verified User with a generated password and its first Workspace, named
// users.FirstWorkspaceName, exactly as SignUpVerified makes them. The password is returned once.
// The name and the address are checked by the rules of a User's (users.Module.CreateVerifiedIn), and a
// taken address is users.ErrEmailTaken.
func (m *OwnerCreation) CreateOwner(ctx context.Context, email, name string) (string, error) {
	address, err := validation.AccountEmail(fieldname.Email, email)
	if err != nil {
		return "", err
	}
	password := rand.Text()
	hash, err := m.passwords.Hash(password)
	if err != nil {
		return "", err
	}
	// The operator hands the User their password themself: no Sign-up was completed, so no welcome.
	_, _, err = m.enrollment.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.CreateVerifiedIn(ctx, tx, users.NewUser{Name: name, Email: address, PasswordHash: hash})
		return usr, nil, err
	})
	if err != nil {
		return "", err
	}
	return password, nil
}
