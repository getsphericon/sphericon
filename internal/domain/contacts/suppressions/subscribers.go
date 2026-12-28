package suppressions

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Subscribers applies semantic unreachable verdicts synchronously, with one owner of the write.
func Subscribers(bus *events.Bus) []events.Subscriber {
	return []events.Subscriber{emailSubscriber(bus), {
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.SmsDestinationUnreachable)
			return ok
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, env events.Envelope, ev events.DomainEvent) error {
			e, ok := ev.(*sendingevents.SmsDestinationUnreachable)
			if !ok {
				return nil
			}
			_, changed, err := add(ctx, bus, s, Entry{Origin: suppressionfact.OriginProvider, Channel: channels.SMS, Destination: e.Phone, ContactID: e.ContactID, Reason: suppressionfact.Bounce}, env.OccurredAt)
			if err != nil || !changed {
				return err
			}
			return bus.PublishIn(ctx, s, &contactevents.SmsSuppressionRecorded{WorkspaceID: s.WorkspaceID(), Phone: e.Phone, ObservedAt: env.OccurredAt})
		},
	}}
}

func emailSubscriber(bus *events.Bus) events.Subscriber {
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			e, ok := ev.(*sendingevents.MessageDelivery)
			return ok && (e.Action == systemevent.EmailBounced || e.Action == systemevent.EmailComplained)
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, env events.Envelope, ev events.DomainEvent) error {
			e, ok := ev.(*sendingevents.MessageDelivery)
			if !ok {
				return nil
			}
			return recordEmailSuppression(ctx, bus, s, env.OccurredAt, e)
		},
	}
}
