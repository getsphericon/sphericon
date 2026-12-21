package eventsourceintake

import "github.com/getsphericon/sphericon/internal/kernel/fieldname"

// payloadOf supplies only normalized diagnostic facts. The adapter owns the
// delivery format and its raw body never enters Live Events.
func payloadOf(m Message) map[string]any {
	return map[string]any{
		fieldname.Action:        m.Action,
		fieldname.SubjectID:     m.UserID,
		fieldname.VisitorID:     m.AnonymousID,
		fieldname.ClientEventID: m.MessageID,
		fieldname.Email:         m.Email,
		fieldname.Phone:         m.Phone,
	}
}
