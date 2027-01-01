package contactmerge

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings/bindingsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations/confirmationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders/ordersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions/suppressionsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes/unsubscribesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors/visitorsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/whatsappkeys/whatsappkeysunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts/broadcastsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies/notifiesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints/webhookendpointsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults/workspaceresultsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries/businesseventdeliveriesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers/connectionsubscribersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts/trackingattemptsunchecked"
)

type move func(context.Context, *scoped.Scoped, int64, int64) error

// Each owner moves its references before the Contact is removed. Firings come last:
// changing their owner also moves the Enrollments they started (ADR 0250).
func history(bus *events.Bus, owners Owners, now func() time.Time) []move {
	return []move{
		visitorsunchecked.New().MergeIn,
		bindingsunchecked.New().MergeIn,
		ordersunchecked.New().MergeIn,
		confirmationsunchecked.New().MergeIn,
		unsubscribesunchecked.New().MergeIn,
		suppressionsunchecked.New().MergeIn,
		whatsappkeysunchecked.New().MergeIn,
		connectionsubscribersunchecked.New().MergeIn,
		outboundmessagesunchecked.New(owners.Messages, now).MergeIn,
		businesseventdeliveriesunchecked.New(owners.Deliveries).MergeIn,
		workspaceresultsunchecked.New().MergeIn,
		notifiesunchecked.New().MergeIn,
		webhookendpointsunchecked.New().MergeIn,
		trackingattemptsunchecked.New().MergeIn,
		eventsunchecked.New(bus.Registry()).MergeIn,
		owners.Sources.MergeIn,
		broadcastsunchecked.New().MergeIn,
		rulesunchecked.New().MergeIn,
	}
}
