package webhookendpoints

import (
	"context"
	"slices"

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

// Subscriptions reads which endpoints receive an event, for the dispatcher that queues their
// deliveries. It needs nothing but the scope it is given.
type Subscriptions struct{ registry *events.Registry }

// NewSubscriptions builds the reader of the endpoints' subscriptions.
func NewSubscriptions(registry *events.Registry) *Subscriptions {
	return &Subscriptions{registry: registry}
}

// Subscribed returns the Workspace's enabled endpoints that receive the event named eventName: an
// endpoint with no filter receives every customer-facing Event, and an event that is not Projected
// (an Audit entry, ADR 0022) only when its filter names it.
func (subs *Subscriptions) Subscribed(ctx context.Context, s *ent.Scoped, eventName string) ([]*ent.WebhookEndpoint, error) {
	endpoints, err := s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtIsNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(endpoints, func(e *ent.WebhookEndpoint) bool {
		return !receives(subs.registry, e.EventTypes, eventName)
	}), nil
}

// receives reports whether an endpoint with the given filter receives the event.
func receives(registry *events.Registry, filter []string, name string) bool {
	if len(filter) == 0 {
		return !registry.IsUnprojected(name)
	}
	return slices.Contains(filter, name)
}

// AttentionSubscriber selects enabled endpoints whose filter explicitly names an attention event.
func AttentionSubscriber() predicate.WebhookEndpoint {
	return webhookendpoint.And(webhookendpoint.DisabledAtIsNil(), func(s *sql.Selector) {
		s.Where(sql.Or(
			sqljson.ValueContains(webhookendpoint.FieldEventTypes, orchestrationevents.NameAttentionOpened),
			sqljson.ValueContains(webhookendpoint.FieldEventTypes, orchestrationevents.NameAttentionResolved),
		))
	})
}

// SubscribesToAttention reports whether this Workspace observes blocked items (ADR 0187).
func (*Module) SubscribesToAttention(ctx context.Context, s *ent.Scoped) (bool, error) {
	return s.WebhookEndpoint().Query().Where(AttentionSubscriber()).Exist(ctx)
}

// forgetUnsubscribed drops the previous observation in the transaction that ends a subscription.
// Even a gap entirely between observations must start the next subscription with a silent baseline.
func (m *Module) forgetUnsubscribed(ctx context.Context, l *ent.WorkspaceLocked) error {
	subscribed, err := m.SubscribesToAttention(ctx, l.Scope())
	if err != nil || subscribed {
		return err
	}
	if _, err := l.AttentionItem().Delete().Exec(ctx); err != nil {
		return err
	}
	_, err = l.AttentionBaseline().Delete().Exec(ctx)
	return err
}

// Delivery is where a queued delivery goes: the endpoint's URL and its opened signing secret.
type Delivery struct {
	URL, Secret string
}

// DeliveryTo is the Delivery of a queued delivery to e, and false when it no longer goes out: the
// endpoint was disabled since the delivery was queued.
func (m *Module) DeliveryTo(e *ent.WebhookEndpoint) (Delivery, bool, error) {
	if e.DisabledAt != nil {
		return Delivery{}, false, nil
	}
	secret, err := m.cipher.Decrypt(e.SecretEncrypted)
	if err != nil {
		return Delivery{}, false, err
	}
	return Delivery{URL: e.URL, Secret: string(secret)}, true, nil
}
