package contacts

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
)

// EmailAdmission is whether the domain of one address accepts mail (ADR 0117), read through the
// module's resolver before the transaction that writes the Contact, so that transaction never
// waits on DNS. AdmitEmailIn applies it inside that transaction.
type EmailAdmission struct {
	email *string
	mail  map[string]addresscheck.Verdict
}

// EmailAdmission reads whether the domain of email accepts mail. An empty email reads nothing and
// is admitted.
func (m *Module) EmailAdmission(ctx context.Context, email string) EmailAdmission {
	domain := addresscheck.Domain(email)
	if domain == "" {
		return EmailAdmission{}
	}
	mail := addresscheck.Domains(ctx, m.mail, []string{domain})
	return EmailAdmission{email: &email, mail: mail}
}

// AdmitEmailIn refuses with ErrEmailDomainNoMail an address new to the Workspace whose domain
// cannot receive mail. An address a Contact already holds, and one whose domain the check cannot
// judge, is admitted, as at the batch intake.
func (*Module) AdmitEmailIn(ctx context.Context, s *ent.Scoped, a EmailAdmission) error {
	return admitAddress(ctx, s, a.email, a.mail)
}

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
	admission := m.EmailAdmission(ctx, *in.Email)
	err := m.AdmitEmailIn(ctx, s, admission)
	if errors.Is(err, ErrEmailDomainNoMail) {
		in.Email = nil
		return in, nil
	}
	return in, err
}
