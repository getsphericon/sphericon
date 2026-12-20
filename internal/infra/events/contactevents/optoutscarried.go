package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// CarriedByAddressChange is how the Unsubscribes a Contact's destination held came to the one that
// replaced it (OptOutsCarried.Via, and the Unsubscribe's own `via`, ADR 0265).
const CarriedByAddressChange = "address_change"

// CarriedSource is a Sending source whose Unsubscribe was carried: its kind and, for an Automation's,
// the Automation, for a Topic's, the Topic.
type CarriedSource struct {
	Kind         sendingsource.Kind `json:"kind"`
	AutomationID int64              `json:"automationId,omitempty"`
	TopicID      int64              `json:"topicId,omitempty"`
}

// OptOutsCarried is the Unsubscribes of a Contact's old email or phone recorded for the new one
// (contact.opt_outs_carried, ADR 0265): one Event per Channel per change, naming the new
// destination and the Sending sources carried, never the old destination. It is not an unsubscribe:
// the person stopped nothing today, so it is no `<channel>.unsubscribed`, counts in no unsubscribe
// figure and starts no Automation. The Contact's consent history reads the Unsubscribes themselves.
// Channel is the Channel's name; Email or Phone is the new destination of an email or an SMS change.
type OptOutsCarried struct {
	WorkspaceID int64           `json:"workspaceId"`
	ContactID   int64           `json:"contactId"`
	Channel     string          `json:"channel"`
	Email       string          `json:"email,omitempty"`
	Phone       string          `json:"phone,omitempty"`
	Sources     []CarriedSource `json:"sources"`
	Via         string          `json:"via"`
	ObservedAt  time.Time       `json:"observedAt"`
}

// On names the Channel and the new destination there: an address as Email, a number as Phone.
func (e *OptOutsCarried) On(channel channels.Channel, destination string) *OptOutsCarried {
	e.Channel = string(channel)
	switch channel {
	case channels.Email:
		e.Email = destination
	case channels.SMS:
		e.Phone = destination
	case channels.Telegram:
		// A Telegram destination is never replaced by a write to a Contact.
	}
	return e
}

func (*OptOutsCarried) EventName() string  { return systemevent.ContactOptOutsCarried }
func (*OptOutsCarried) EventVersion() int  { return 1 }
func (e *OptOutsCarried) Workspace() int64 { return e.WorkspaceID }
func (e *OptOutsCarried) EventID() string  { return "" }
func (e *OptOutsCarried) Project() events.Projection {
	sources := make([]any, len(e.Sources))
	for i, src := range e.Sources {
		item := map[string]any{"kind": string(src.Kind)}
		events.SetNonZero(item, "automationId", src.AutomationID)
		events.SetNonZero(item, events.TopicIDProperty, src.TopicID)
		sources[i] = item
	}
	return events.Projection{
		Subject: e.Email, Action: systemevent.ContactOptOutsCarried, Email: e.Email, Phone: e.Phone, ContactID: e.ContactID,
		OccurredAt: e.ObservedAt, Properties: map[string]any{"channel": e.Channel, events.ViaProperty: e.Via, "sources": sources},
	}
}
