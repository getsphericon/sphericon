package eventsourceintake

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
)

// identify creates or fills the Contact its alias keys name (ADR 0236): the `userId` as the Subject
// ID, `traits.email` and `traits.phone`. It is a claim (ADR 0171) unless the Event source is declared
// server-only: a Contact that exists then gains no alias key and only the attributes and Custom
// fields it has no value of, while one it creates has everything and the Contact source
// `event_source`. Through a server-only Event source it is proven, as the external API's upsert is:
// it overwrites core attributes and fills alias keys, and hands over no Binding. As on the tracker, a trait of a Custom field the
// Workspace has not defined is dropped. The address passes the mail-domain check of the Contact
// intake (ADR 0117) as the batch upsert does, except that an address at a domain without mail is
// dropped and the Contact written without it: a platform drops a 4xx for good.
func (u *UseCase) identify(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	m := in.Message
	email, phone := traitText(m.Traits, "email"), traitText(m.Traits, "phone")
	if m.UserID == "" && email == nil && phone == nil {
		return Result{}, events.Reject("an identify needs a userId, an email or a phone")
	}
	core, traits := contacts.FromTraits(m.Traits)
	fields, err := u.contacts.KnownCustomFields(ctx, s, traits)
	if err != nil {
		return Result{}, err
	}
	asserted, err := u.contacts.WithReachableEmail(ctx, s, contacts.UpsertInput{
		SubjectID:    present(m.UserID),
		Email:        email,
		Phone:        phone,
		Core:         core,
		CustomFields: fields,
		Claimed:      !in.ServerOnly,
	})
	if err != nil {
		return Result{}, err
	}
	res, err := u.contacts.Upsert(ctx, s, contact.SourceEventSource, asserted)
	if err != nil {
		return Result{}, err
	}
	trackingintake.Attribute(trackingintake.At(ctx, 0), res.Contact.ID)
	return Result{Outcome: Stored}, nil
}

// traitText is the trait named key when it is a text, nil otherwise.
func traitText(traits map[string]any, key string) *string {
	text, _ := traits[key].(string)
	return present(text)
}
