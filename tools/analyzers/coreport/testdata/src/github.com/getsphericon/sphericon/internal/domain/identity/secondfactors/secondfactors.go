package secondfactors

import "github.com/getsphericon/sphericon/internal/domain/identity/passkeys"

// Enrolled is a core type of another module in passkeys' sealed Event.
type Enrolled struct{ passkeys.Sealed }

func (Enrolled) Name() string { return "enrolled" }
