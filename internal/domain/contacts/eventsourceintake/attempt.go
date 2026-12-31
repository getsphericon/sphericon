package eventsourceintake

import (
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
)

// payloadOf supplies only normalized diagnostic facts. The adapter owns the
// delivery format and its raw body never enters Live Events. Of the traits it holds only those of
// core attributes and emailVerified that are no value of theirs, which the attempt's reason quotes
// cut short.
func payloadOf(m Message) map[string]any {
	payload := map[string]any{
		fieldname.Action:        m.Action,
		fieldname.SubjectID:     m.UserID,
		fieldname.VisitorID:     m.AnonymousID,
		fieldname.ClientEventID: m.MessageID,
		fieldname.Email:         m.Email,
		fieldname.Phone:         m.Phone,
	}
	_, _, dropped := contacts.FromTraits(m.Traits)
	if _, notBoolean := contacts.EmailVerifiedTrait(m.Traits); notBoolean != nil {
		dropped = append(dropped, *notBoolean)
	}
	if len(dropped) > 0 {
		traits := make(map[string]any, len(dropped))
		for _, trait := range dropped {
			traits[trait.Name] = trait.Value
		}
		payload[fieldname.Traits] = traits
	}
	return payload
}
