package passkeys_test

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// stub is a test's stub of a port that stays: the seam's second side, not checked.
type stub struct{}

func (stub) Prove(context.Context, *users.User) error { return nil }

var _ = passkeys.New(stub{})

var _ passkeys.Users = &users.Module{}
