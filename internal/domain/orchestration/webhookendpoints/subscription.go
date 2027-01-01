package webhookendpoints

import (
	"context"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
)

// The rules of a delivery are the endpoint's (ADR 0107): which endpoints an event goes to, and
// whether a queued delivery still goes out and with which secret. The delivery job only sends.

// Subscriptions reads which endpoints receive an event, and keeps and queues the delivery of it to each,
// for the dispatcher of the events.
type Subscriptions struct {
	bus *events.Bus
	now func() time.Time
}

// NewSubscriptions builds the dispatcher's reader of endpoint subscriptions over the bus that queues
// the deliveries; now is the Instance clock, which dates the ones it keeps.
func NewSubscriptions(bus *events.Bus, now func() time.Time) *Subscriptions {
	return &Subscriptions{bus: bus, now: now}
}

// Subscribed returns the Workspace's enabled endpoints that receive the delivery. A filter that
// names no Event receives ordinary live Events. An operational event requires explicit selection. An
// endpoint that names the API token that made the change is not among them, whatever its filter (ADR 0420):
// the choice is made here, before a delivery is kept, so what it leaves out counts and waits nowhere.
func (*Subscriptions) Subscribed(ctx context.Context, s *scoped.Scoped, delivery events.WebhookDelivery) ([]*ent.WebhookEndpoint, error) {
	endpoints, err := hearing(s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtIsNil()), delivery.ChangeSource).All(ctx)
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
func (*Module) SubscribesToAttention(ctx context.Context, s *scoped.Scoped) (bool, error) {
	return s.WebhookEndpoint().Query().Where(AttentionSubscriber()).Exist(ctx)
}
