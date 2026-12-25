package contacts

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
)

// EmailAdmission is whether the domain of one address accepts mail (ADR 0117), read through the
// module's resolver before the transaction that writes the Contact, so that transaction never
// waits on DNS.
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

// TakesNoMail reports whether DNS says the address's domain cannot receive mail, whether or not a
// Contact holds the address: the answer for a caller who is not to learn which addresses the
// Workspace has. A domain the check cannot judge takes mail.
func (a EmailAdmission) TakesNoMail() bool {
	return a.email != nil && a.mail[addresscheck.Domain(*a.email)] == addresscheck.NoMail
}

// WithReachableEmail is in with its email dropped when the address is new to the Workspace and its
// domain cannot receive mail (ADR 0117), so a door that takes what a platform sends creates the
// Contact without an address it could never write to, where the batch upsert refuses the row. An
// address a Contact already holds, and one the check cannot judge, stays. The domain is read through
// the module's resolver, so call it before the transaction that writes the Contact.
func (m *Module) WithReachableEmail(ctx context.Context, s *ent.Scoped, in UpsertInput) (UpsertInput, error) {
	out, err := m.WithReachableEmails(ctx, s, []UpsertInput{in})
	if err != nil {
		return in, err
	}
	return out[0], nil
}

// WithReachableEmails is WithReachableEmail for each of rows: their domains are read together,
// within the time of one lookup.
func (m *Module) WithReachableEmails(ctx context.Context, s *ent.Scoped, rows []UpsertInput) ([]UpsertInput, error) {
	out := lo.Map(rows, func(in UpsertInput, _ int) UpsertInput { return in.normalized() })
	mail := addresscheck.Domains(ctx, m.mail, lo.Uniq(lo.FilterMap(out, func(in UpsertInput, _ int) (string, bool) {
		domain := addresscheck.Domain(lo.FromPtr(in.Email))
		return domain, domain != ""
	})))
	for i := range out {
		err := admitAddress(ctx, s, out[i].Email, mail)
		if errors.Is(err, ErrEmailDomainNoMail) {
			out[i].Email = nil
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
