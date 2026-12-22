package webhookendpoints

import (
	"context"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
)

// The rules of a delivery are the endpoint's (ADR 0107): which endpoints an event goes to, and
// whether a queued delivery still goes out and with which secret. The delivery job only sends.

// Subscriptions reads which endpoints receive an event, and keeps the delivery of it to each, for
// the dispatcher that queues their deliveries. It needs nothing but the scope it is given and the
// Instance clock.
type Subscriptions struct {
	now func() time.Time
}

// NewSubscriptions builds the dispatcher's reader of endpoint subscriptions; now is the Instance
// clock, which dates the deliveries it keeps.
func NewSubscriptions(now func() time.Time) *Subscriptions { return &Subscriptions{now: now} }

// Subscribed returns the Workspace's enabled endpoints that receive the delivery. A filter that
// names no Event receives ordinary live Events. An operational event requires explicit selection.
func (*Subscriptions) Subscribed(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery) ([]*ent.WebhookEndpoint, error) {
	endpoints, err := s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtIsNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(endpoints, func(e *ent.WebhookEndpoint) bool {
		return !receives(e.EventTypes, delivery)
	}), nil
}

// receives reports whether an endpoint with the given filter receives the event.
func receives(filter []string, delivery events.WebhookDelivery) bool {
	if len(filter) == 0 {
		return !delivery.Explicit
	}
	return slices.ContainsFunc(filter, func(value string) bool {
		selection := SelectionOf(value)
		return !selection.Unreadable() && selection.Action == delivery.Name &&
			(len(selection.Channels) == 0 || slices.Contains(selection.Channels, delivery.Channel))
	})
}

// attentionEvents are the events a filter names to subscribe to Needs attention (ADR 0187).
var attentionEvents = []string{orchestrationevents.NameAttentionOpened, orchestrationevents.NameAttentionResolved}

// AttentionSubscriber selects enabled endpoints whose filter explicitly names an attention event.
func AttentionSubscriber() predicate.WebhookEndpoint {
	return webhookendpoint.And(webhookendpoint.DisabledAtIsNil(), func(s *sql.Selector) {
		named := make([]*sql.Predicate, 0, len(attentionEvents))
		for _, name := range attentionEvents {
			named = append(named, sqljson.ValueContains(webhookendpoint.FieldEventTypes, name))
		}
		s.Where(sql.Or(named...))
	})
}

// SubscribesToAttention reports whether this Workspace observes blocked items (ADR 0187).
func (*Module) SubscribesToAttention(ctx context.Context, s *ent.Scoped) (bool, error) {
	return s.WebhookEndpoint().Query().Where(AttentionSubscriber()).Exist(ctx)
}

// Delivery is where a queued delivery goes: the endpoint's URL and its opened signing secret, with
// the previous one while a Key rotation's overlap runs.
type Delivery struct {
	URL, Secret, PreviousSecret string
}

// DeliveryTo is the Delivery of a queued delivery to e, and false when it no longer goes out: the
// endpoint was disabled since the delivery was queued.
func (m *Module) DeliveryTo(e *ent.WebhookEndpoint) (Delivery, bool, error) {
	if e.DisabledAt != nil {
		return Delivery{}, false, nil
	}
	secret, previous, err := m.secretsOf(e)
	if err != nil {
		return Delivery{}, false, err
	}
	return Delivery{URL: e.URL, Secret: secret, PreviousSecret: previous}, true, nil
}
