package consentstamps

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Superseded records the observations Admit did not admit (ADR 0154): each joins the consent
// history of every Contact holding its Destination as contact.consent_superseded, the one place
// it has there. The holders are read here, for every observation alike: on email the Contact with
// the address, on sms the Contact with the number, on Telegram the Contacts of the user's own
// Bindings (a Visitor's Binding reaches no Contact, ADR 0171), each referenced to the end of the
// transaction so it cannot be erased under its Event.
type Superseded struct {
	bus   *events.Bus
	locks *contactlock.Module
	reads *bindings.Reads
}

// NewSuperseded builds the record of superseded observations over the bus its Events are
// published on.
func NewSuperseded(bus *events.Bus) *Superseded {
	return &Superseded{bus: bus, locks: contactlock.New(), reads: bindings.NewReads()}
}

// Publish records e, an observation of k's Destination that changed nothing, for each Contact
// holding the Destination, inside the bus transaction s is bound to; a Destination no Contact holds
// records nothing. e says how the observation went (Observation, Via, Provenance, IntegrationID,
// ObservedAt); Publish names the Workspace, the Contact, its email, the Channel and the
// Destination, and derives each Contact's dedup id from e's, so a redelivery records nothing twice
// (an observation with none, one recorded by hand, records it each time).
func (m *Superseded) Publish(ctx context.Context, s *scoped.Scoped, k Key, e contactevents.ConsentSuperseded) error {
	holders, err := m.holders(ctx, s, k.Channel, k.Destination)
	if err != nil {
		return fmt.Errorf("find the destination's contacts: %w", err)
	}
	for _, c := range holders {
		one := e
		one.WorkspaceID, one.ContactID, one.Email = s.WorkspaceID(), c.ID, lo.FromPtr(c.Email).String()
		one.On(k.Channel, k.Destination)
		if e.DedupID != "" {
			one.DedupID = fmt.Sprintf("%s/superseded/%d", e.DedupID, c.ID)
		}
		if err := m.bus.PublishIn(ctx, s, &one); err != nil {
			return err
		}
	}
	return nil
}

// holders are the Contacts holding destination on channel, referenced to the end of the
// transaction.
func (m *Superseded) holders(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) ([]*ent.Contact, error) {
	switch channel {
	case channels.Email, channels.SMS, channels.WhatsApp:
		c, err := m.locks.Holder(ctx, s, channel, destination)
		if err != nil || c == nil {
			return nil, err
		}
		return []*ent.Contact{c}, nil
	case channels.Telegram:
		ids, err := m.reads.TelegramUserContacts(ctx, s, destination)
		if err != nil {
			return nil, err
		}
		var out []*ent.Contact
		for _, id := range ids {
			c, err := m.locks.Reference(ctx, s, contact.ID(id))
			if ent.IsNotFound(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			out = append(out, c)
		}
		return out, nil
	}
	return nil, nil
}
