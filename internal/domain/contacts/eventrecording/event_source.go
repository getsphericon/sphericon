package eventrecording

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// SourceAdmission rechecks a live request in the transaction that records its Event.
type SourceAdmission func(context.Context, *scoped.Scoped) error

// SourceDelivery pairs an Event source input with its transaction-time admission check.
type SourceDelivery struct {
	Input *ent.EventSourceInput
	// Platform is the platform of Input's Event source.
	Platform string
	Admit    SourceAdmission
}

// RecordFromSource records a named Event from an Event source. A first Track for an
// unknown Subject ID claims a Contact in the same transaction as the Event and its
// receipt. A duplicate skips the Contact write.
func (m *Module) RecordFromSource(ctx context.Context, s *scoped.Scoped, delivery SourceDelivery, in Input) error {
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
	return m.recordDelivered(ctx, s, delivery, in, func(itemCtx context.Context, ts *scoped.Scoped, collected *events.CollectedEvent) error {
		if claim != nil {
			if _, err := m.contacts.UpsertIn(itemCtx, ts, createdvia.EventSource, *claim); err != nil {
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
}

// recordDelivered records in, an Event of delivery, in one transaction that rechecks the admission
// first. complete adds what is the Event's own once its identity is reserved. A new page may start a visit
// (visitors.StartVisitIn).
func (m *Module) recordDelivered(ctx context.Context, s *scoped.Scoped, delivery SourceDelivery, in Input,
	complete func(context.Context, *scoped.Scoped, *events.CollectedEvent) error,
) error {
	txCtx, cancel := batch.Commit(ctx)
	defer cancel()
	return m.bus.WithinScopedTx(txCtx, s, func(ts *scoped.Scoped) error {
		if err := delivery.Admit(ctx, ts); err != nil {
			return err
		}
		collected := m.collected(ts, in, in.Door.Namespace)
		collected.EventSourceInputID = delivery.Input.ID
		itemCtx := trackingintake.At(ctx, 0)
		_, err := m.accept(itemCtx, ts, in, collected, func() error {
			if err := complete(itemCtx, ts, collected); err != nil || in.Action != visitors.ActionPageView {
				return err
			}
			return m.visitors.StartVisitIn(causedBy(itemCtx, in), ts, collected)
		})
		return err
	})
}

// trackContactClaim checks email reachability before the transaction. A Track
// leaves an existing Subject ID's Contact as it is (ADR 0236).
func (m *Module) trackContactClaim(ctx context.Context, s *scoped.Scoped, in Input) (*contacts.UpsertInput, error) {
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
// A time ahead of ours is read as now (notAhead), so a Visitor has no Event later than it was last seen: the
// deletion of the Visitors nobody identified says by that up to when Events are missing (ADR 0215).
func (m *Module) RecordAnonymous(ctx context.Context, s *scoped.Scoped, delivery SourceDelivery, in AnonymousInput) error {
	if err := eventintake.CheckSourceMessageID(in.ClientEventID); err != nil {
		return err
	}
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	door := eventSourceDoor(delivery.Input)
	input := m.settled(Input{
		Action: in.Action, OccurredAt: m.notAhead(in.OccurredAt), Properties: in.Properties, ClientEventID: in.ClientEventID, Door: door,
	})
	if err := m.validateEvent(input); err != nil {
		return err
	}
	return m.recordDelivered(ctx, s, delivery, input, func(itemCtx context.Context, ts *scoped.Scoped, collected *events.CollectedEvent) error {
		ref := visitors.Ref{EventSourceID: &delivery.Input.EventSourceID, VisitorID: visitorID}
		who, err := m.visitors.SeeIn(itemCtx, ts, ref)
		if err != nil {
			return err
		}
		collected.VisitorID, collected.EventSourceID = visitorID, delivery.Input.EventSourceID
		collected.VisitorNamespace = visitornamespace.OfPlatform(delivery.Platform)
		collected.ContactID, collected.SubjectID, collected.Email, collected.Phone = who.ContactID, who.SubjectID, who.Email, who.Phone
		trackingintake.Attribute(itemCtx, who.ContactID)
		return nil
	})
}
