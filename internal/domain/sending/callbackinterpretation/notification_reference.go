package callbackinterpretation

import (
	"bytes"
	"context"
	"errors"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

const (
	notificationKey      = "reference:"
	orderNotificationKey = "reference:paid:"
	unresolvedPosition   = -2
)

var errUnresolvedNotification = errors.New("notification needs an account read")

func isNotification(key string) bool { return strings.HasPrefix(key, notificationKey) }

// resolveBusinessDelivery runs the provider read outside the Workspace lock. The winning read
// stores its whole ordered result before any operation is attempted. Later retries continue from
// those exact facts even if the provider object has since changed.
func (m *OrderHooks) resolveBusinessDelivery(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	event, err := pendingBusinessDelivery(ctx, s, id)
	if err != nil || event == nil {
		return false, err
	}
	delivery, pending := notificationDelivery(event.NormalizedDelivery)
	if !pending {
		// Another worker may have resolved it. processOperation checks the current bytes under the lock.
		return true, nil
	}
	row, err := m.connections.BusinessEventConnection(ctx, s, event.ConnectionID)
	if err != nil || row.Paused {
		return false, err
	}
	// Read with the Connection's own credentials, which may be refreshed while obtaining access.
	reply, err := m.connections.ResolveNotification(ctx, s, event.ConnectionID, delivery.GetNotificationReference())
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
	var operations []storeorderprocessing.Operation
	if reason != "" {
		operations = []storeorderprocessing.Operation{{Kind: storeorderprocessing.Other, Outcome: storeorderprocessing.OperationIgnored, Reason: &reason}}
	} else {
		if len(items) == 0 || len(items) > providerexec.MaxEventSourceOperations {
			return false, errUnresolvedNotification
		}
		operations, err = notificationOperations(items, event.DeliveryKey)
		if err != nil {
			return false, err
		}
		body, err = proto.Marshal(&v1.BusinessEvents{DeliveryId: delivery.GetDeliveryId(), Operations: items})
		if err != nil || len(body) > inboundfacts.MaxBodyBytes {
			return false, errUnresolvedNotification
		}
	}
	ready := false
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		current, err := pendingBusinessDelivery(ctx, ts, id)
		if err != nil || current == nil {
			return err
		}
		row, err := m.connections.BusinessEventConnection(ctx, ts, current.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return m.moveOrderEvent(ctx, ts, id, current.ProcessingState, storeorderprocessing.Invalid)
		}
		if err != nil || row.Paused {
			return err
		}
		ready = true
		if !bytes.Equal(current.NormalizedDelivery, event.NormalizedDelivery) {
			return nil
		}
		update := ts.StoreOrderEvent().UpdateOneID(id).SetOperations(operations)
		if body != nil {
			if customers := orderCustomerDigests(ts.WorkspaceID(), items); len(customers) != 0 {
				update.SetCustomerEmailHashes(customers)
			}
			return update.SetNormalizedDelivery(body).Exec(ctx)
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		ready = false
		return m.moveOrderEvent(ctx, ts, id, current.ProcessingState, storeorderprocessing.Ignored)
	})
	return ready, err
}

func notificationOperations(items []*v1.EventSourceResult, key string) ([]storeorderprocessing.Operation, error) {
	operations := businessOperations(items, strings.HasPrefix(key, orderNotificationKey))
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

func notificationDelivery(body []byte) (*v1.BusinessEvents, bool) {
	var delivery v1.BusinessEvents
	if err := proto.Unmarshal(body, &delivery); err != nil {
		return nil, false
	}
	return &delivery, delivery.GetNotificationReference() != nil
}
