package contacts

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
)

// WithReachableEmail is in with its email dropped when the address is new to the Workspace and its
// domain cannot receive mail (ADR 0117), so a door that takes what a platform sends creates the
// Contact without an address it could never write to, where the batch upsert refuses the row. An
// address a Contact already holds, and one the check cannot judge, stays. The domain is read through
// the module's resolver, so call it before the transaction that writes the Contact.
func (m *Module) WithReachableEmail(ctx context.Context, s *ent.Scoped, in UpsertInput) (UpsertInput, error) {
	in = in.normalized()
	if in.Email == nil {
		return in, nil
	}
	mail := addresscheck.Domains(ctx, m.mail, []string{addresscheck.Domain(*in.Email)})
	err := admitAddress(ctx, s, in.Email, mail)
	if errors.Is(err, ErrEmailDomainNoMail) {
		in.Email = nil
		return in, nil
	}
	return in, err
}
