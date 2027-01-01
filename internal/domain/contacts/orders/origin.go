package orders

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

const (
	propOrderSystem = "order_system"
	propOrderStore  = "order_store"
)

// acceptedOrigin resolves the order scope and checks whether the Workspace accepts this feed.
func acceptedOrigin(ctx context.Context, s *scoped.Scoped, ev *events.CollectedEvent) (key string, ignored bool, err error) {
	origin, err := originOf(ev.Properties)
	if err != nil {
		return "", false, eventintake.Reject(validation.TextOf(err))
	}
	if origin.System == "" {
		return "", false, nil
	}
	accepted, err := feedAccepted(ctx, s, origin, ev.OrderFeed)
	if err != nil || !accepted {
		return "", err == nil, err
	}
	return originKey(s.WorkspaceID(), origin), false, nil
}

// feedAccepted reports whether the Workspace takes new facts about origin from feed.
func feedAccepted(ctx context.Context, s *scoped.Scoped, origin orderorigin.Origin, feed orderorigin.Feed) (bool, error) {
	w, err := s.Workspace(ctx)
	if err != nil {
		return false, fmt.Errorf("read the Workspace's authoritative order feeds: %w", err)
	}
	for _, rule := range w.AuthoritativeOrderFeeds {
		if rule.Origin() == origin && rule.Feed != feed {
			return false, nil
		}
	}
	return true, nil
}

func originOf(props map[string]any) (orderorigin.Origin, error) {
	rawSystem, hasSystem := props[propOrderSystem]
	rawStore, hasStore := props[propOrderStore]
	if !hasSystem && !hasStore {
		return orderorigin.Origin{}, nil
	}
	system, _ := rawSystem.(string)
	store, _ := rawStore.(string)
	origin := orderorigin.Origin{System: system, Store: store}
	if err := origin.Validate(); err != nil {
		return orderorigin.Origin{}, refuse(i18n.ErrorsOrderOrigin, map[string]any{"Reason": i18n.Msg(i18n.ErrorsOrderOriginParts, nil)})
	}
	return origin, nil
}

func originKey(ws int64, origin orderorigin.Origin) string {
	if (origin == orderorigin.Origin{}) {
		return ""
	}
	return financialKey(ws, "origin", fmt.Sprintf("%q:%q", origin.System, origin.Store))
}

// eventIdentityKey is the financial identity of the Event with the client's or the bus's id.
func eventIdentityKey(ws int64, id string) string {
	return financialKey(ws, "event", id)
}

// cancellationKey is the financial identity of an order's cancellation: an order is cancelled once,
// whoever reports it.
func cancellationKey(ws int64, orderID, origin string) string {
	return financialKey(ws, "cancellation", orderKey(ws, orderID, origin))
}

func orderKey(ws int64, orderID, origin string) string {
	if origin == "" {
		return financialKey(ws, "order", orderID)
	}
	return financialKey(ws, "order:"+origin, orderID)
}
