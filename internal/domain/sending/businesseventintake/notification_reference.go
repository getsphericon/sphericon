package businesseventintake

import (
	"bytes"
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

var errUnresolvedNotification = errors.New("notification needs an account read")

// resolveBusinessDelivery runs the provider read outside the Workspace lock. The winning read
// stores its whole ordered result before any operation is attempted. Later retries continue from
// those exact facts even if the provider object has since changed.
func (m *Module) resolveBusinessDelivery(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	event, err := m.deliveries.Pending(ctx, s, id)
	if err != nil || event == nil {
		return false, err
	}
	reference, pending := notificationReference(event.NormalizedDelivery)
	if !pending {
		// Another worker may have resolved it. processOperation checks the current bytes under the lock.
		return true, nil
	}
	row, err := m.connections.BusinessEventConnection(ctx, s, event.ConnectionID)
	if err != nil || row.Paused {
		return false, err
	}
	if err := m.deliveries.OpenReference(event, reference); err != nil {
		return false, err
	}
	// Read with the Connection's own credentials, which may be refreshed while obtaining access.
	reply, err := m.connections.ResolveNotification(ctx, s, event.ConnectionID, reference)
	if err != nil {
		return false, err
	}
	var reason string
	switch reply.GetIgnored() {
	case v1.NotificationIgnoreReason_NOTIFICATION_IGNORE_REASON_UNSPECIFIED:
	case v1.NotificationIgnoreReason_NOTIFICATION_IGNORE_REASON_NOT_FOUND:
		reason = "not_found"
	case v1.NotificationIgnoreReason_NOTIFICATION_IGNORE_REASON_ACCESS_DENIED:
		reason = "access_denied"
	}
	items := reply.GetOperations().GetItems()
	var body []byte
	var operations []businesseventprocessing.Operation
	if reason != "" {
		operations = []businesseventprocessing.Operation{{Kind: businesseventprocessing.Other, Outcome: businesseventprocessing.OperationIgnored, Reason: &reason}}
	} else {
		if len(items) == 0 || len(items) > providerexec.MaxEventSourceOperations {
			return false, errUnresolvedNotification
		}
		operations, err = notificationOperations(items, event.DeliveryKey)
		if err != nil {
			return false, err
		}
		body, err = proto.Marshal(&v1.BusinessEvents{DeliveryId: reference.GetDeliveryId(), Operations: items})
		if err != nil || len(body) > inboundfacts.MaxBodyBytes {
			return false, errUnresolvedNotification
		}
	}
	ready := false
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		current, err := m.deliveries.HoldPendingIn(ctx, ts, id)
		if err != nil || current == nil {
			return err
		}
		row, err := m.connections.BusinessEventConnection(ctx, ts, current.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return m.deliveries.SettleIn(ctx, ts, current, businesseventprocessing.Invalid)
		}
		if err != nil || row.Paused {
			return err
		}
		ready = true
		if !bytes.Equal(current.NormalizedDelivery, event.NormalizedDelivery) {
			return nil
		}
		resolution := businesseventdeliveries.Resolution{Body: body, Named: items, Operations: operations}
		if err := m.deliveries.SaveResolutionIn(ctx, ts, current, resolution); err != nil || body != nil {
			return err
		}
		ready = false
		return m.deliveries.SettleIn(ctx, ts, current, businesseventprocessing.Ignored)
	})
	return ready, err
}

func notificationOperations(items []*v1.EventSourceResult, key string) ([]businesseventprocessing.Operation, error) {
	operations := businessOperations(items, businesseventdeliveries.ResolvesOrders(key))
	for position, item := range items {
		asOf := item.GetPropertiesAsOf()
		if item.GetOperation() == nil ||
			((item.GetTrack() != nil || item.GetIdentify() != nil) && item.GetOccurredAt().CheckValid() != nil) ||
			(asOf != nil && asOf.CheckValid() != nil) {
			return nil, errUnresolvedNotification
		}
		if asOf != nil {
			operations[position].PropertiesAsOf = new(asOf.AsTime())
		}
	}
	return operations, nil
}

// notificationReference is the reference a kept delivery still waits to read, one per delivery.
func notificationReference(body []byte) (*v1.NotificationReference, bool) {
	var delivery v1.BusinessEvents
	if err := proto.Unmarshal(body, &delivery); err != nil || len(delivery.GetNotificationReferences()) == 0 {
		return nil, false
	}
	return delivery.GetNotificationReferences()[0], true
}
