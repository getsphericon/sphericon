package eventrecording

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// SourceAdmission rechecks a live request in the transaction that records its Event.
type SourceAdmission func(context.Context, *ent.Scoped) error

// SourceDelivery pairs an Event source input with its transaction-time admission check.
type SourceDelivery struct {
	Input *ent.EventSourceInput
	Admit SourceAdmission
}

// RecordFromSource records a named Event from an Event source. A first Track for an
// unknown Subject ID claims a Contact in the same transaction as the Event and its
// receipt. A duplicate skips the Contact write.
func (m *Module) RecordFromSource(ctx context.Context, s *ent.Scoped, delivery SourceDelivery, in Input) error {
	if err := eventintake.CheckSourceMessageID(in.ClientEventID); err != nil {
		return err
	}
	in.Door = eventSourceDoor(delivery.Input)
	in = m.settled(in)
	if err := m.validate(in); err != nil {
		return err
	}

	claim, err := m.trackContactClaim(ctx, s, in)
	if err != nil {
		return err
	}
	return m.bus.WithinCollectionTx(ctx, s, func(ts *ent.Scoped) error {
		if err := delivery.Admit(ctx, ts); err != nil {
			return err
		}
		collected := m.collected(ts, in, in.Door.Namespace)
		collected.EventSourceInputID = delivery.Input.ID
		itemCtx := trackingintake.At(ctx, 0)
		return m.accept(itemCtx, ts, in, collected, func() error {
			if claim != nil {
				if _, err := m.contacts.UpsertIn(itemCtx, ts, contactsource.EventSource, *claim); err != nil {
					return err
				}
			}
			contactID, err := m.contacts.ResolveID(itemCtx, ts, contacts.AliasKeys{SubjectID: &in.SubjectID, Email: in.Email, Phone: in.Phone})
			if err != nil {
				return err
			}
			collected.ContactID = contactID
			trackingintake.Attribute(itemCtx, contactID)
			return nil
		})
	})
}

// trackContactClaim checks email reachability before the transaction. A Track
// leaves an existing Subject ID's Contact as it is (ADR 0236).
func (m *Module) trackContactClaim(ctx context.Context, s *ent.Scoped, in Input) (*contacts.UpsertInput, error) {
	known, err := m.contacts.Resolve(ctx, s, contacts.AliasKeys{SubjectID: &in.SubjectID})
	if err != nil || known != nil {
		return nil, err
	}
	claim, err := m.contacts.WithReachableEmail(ctx, s, contacts.UpsertInput{
		SubjectID: &in.SubjectID,
		Email:     in.Email,
		Claimed:   true,
	})
	return &claim, err
}

// AnonymousInput is one Event of an anonymousId an Event source forwarded (ADR 0236): the Event of a
// Visitor of that Event source, not of a Contact the caller names.
type AnonymousInput struct {
	VisitorID     string
	Action        string
	OccurredAt    time.Time // zero => publish time
	Properties    map[string]any
	ClientEventID string
}

// RecordAnonymous records a new Event and marks its Visitor seen in the same transaction as the
// receipt. The Event is anonymous until an Identify binds its Visitor to a Contact and stitches it
// (visitors.BindIn). An Event for an already bound Visitor records on its Contact.
func (m *Module) RecordAnonymous(ctx context.Context, s *ent.Scoped, delivery SourceDelivery, in AnonymousInput) error {
	if err := eventintake.CheckSourceMessageID(in.ClientEventID); err != nil {
		return err
	}
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	door := eventSourceDoor(delivery.Input)
	input := m.settled(Input{
		Action: in.Action, OccurredAt: in.OccurredAt, Properties: in.Properties, ClientEventID: in.ClientEventID, Door: door,
	})
	if err := m.validateEvent(input); err != nil {
		return err
	}
	return m.bus.WithinCollectionTx(ctx, s, func(ts *ent.Scoped) error {
		if err := delivery.Admit(ctx, ts); err != nil {
			return err
		}
		collected := m.collected(ts, input, door.Namespace)
		collected.EventSourceInputID = delivery.Input.ID
		itemCtx := trackingintake.At(ctx, 0)
		return m.accept(itemCtx, ts, input, collected, func() error {
			ref := visitors.Ref{EventSourceID: &delivery.Input.EventSourceID, VisitorID: visitorID}
			who, err := m.visitors.SeeIn(itemCtx, ts, ref)
			if err != nil {
				return err
			}
			platformSource, err := ts.EventSource().Get(itemCtx, delivery.Input.EventSourceID)
			if err != nil {
				return err
			}
			collected.VisitorID, collected.EventSourceID = visitorID, delivery.Input.EventSourceID
			collected.VisitorNamespace = visitornamespace.OfPlatform(platformSource.Platform)
			collected.ContactID, collected.SubjectID, collected.Email, collected.Phone = who.ContactID, who.SubjectID, who.Email, who.Phone
			trackingintake.Attribute(itemCtx, who.ContactID)
			return nil
		})
	})
}
