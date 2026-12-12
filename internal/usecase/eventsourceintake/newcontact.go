package eventsourceintake

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
)

// ensureContact creates the Contact of a userId the Workspace does not know (ADR 0236), so that an
// Event that arrives before its identify is not lost. It is a claim (ADR 0171), made as an identify
// makes it: the userId is the Subject ID, `context.traits.email` the email when the mail-domain
// check accepts it, the Contact source `event_source`. A Contact that exists is left as it is, and
// the upsert, which locks the Contact its keys name, is what makes two calls of one new userId one
// Contact: a call that loses the race finds the Contact and fills nothing the winner set.
func (u *UseCase) ensureContact(ctx context.Context, s *ent.Scoped, m segmentspec.Message) error {
	known, err := u.contacts.Resolve(ctx, s, contacts.AliasKeys{SubjectID: &m.UserID})
	if err != nil || known != nil {
		return err
	}
	claim, err := u.contacts.WithReachableEmail(ctx, s, contacts.UpsertInput{
		SubjectID: &m.UserID,
		Email:     lo.EmptyableToPtr(m.Email),
		Claimed:   true,
	})
	if err != nil {
		return err
	}
	_, err = u.contacts.Upsert(ctx, s, contact.SourceEventSource, claim)
	return err
}
