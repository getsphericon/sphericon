package orders

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/money"
)

// Check validates the shape of a financial Event during Collect's batch preflight. Its identity
// is checked again under the Orders lock, where a conflict refuses the individual transaction.
func (m *Module) Check(ctx context.Context, s *ent.Scoped, ev *events.CollectedEvent) error {
	if !IsOrderAction(ev.Action) {
		return nil
	}
	_, err := inspect(ctx, s, ev)
	return err
}

type financialInput struct {
	keys        []string
	eventKey    string
	fingerprint string
	currency    string
	occurred    string
	seen        map[string]bool
	conflict    bool
}

func inspect(ctx context.Context, s *ent.Scoped, ev *events.CollectedEvent) (financialInput, error) {
	var input financialInput
	p, err := Parse(ev.Action, ev.Properties, nil)
	if err != nil {
		return input, events.Reject(err.Error())
	}
	ws := s.WorkspaceID()
	orderKey := financialKey(ws, "order", p.OrderID)
	refundKey := p.refundKey(ws)
	if ev.Action == ActionCompleted {
		input.keys = append(input.keys, orderKey)
	} else if refundKey != "" {
		input.keys = append(input.keys, refundKey)
	}
	if ev.DedupID != "" {
		input.eventKey = financialKey(ws, "event", ev.DedupID)
		input.keys = append(input.keys, input.eventKey)
	}
	known, err := s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKeyIn(input.keys...)).All(ctx)
	if err != nil {
		return input, fmt.Errorf("look up financial identities: %w", err)
	}
	var fallback string
	if ev.Action != ActionCompleted {
		fallback, err = currencyOfOrder(ctx, s, p.OrderID, orderKey)
		if err != nil {
			return input, err
		}
	}
	if len(known) == 0 && fallback != "" && p.Currency != "" && p.Currency != fallback {
		return input, events.Reject(refuse("%s: currency %s differs from the Order's currency %s", ev.Action, p.Currency, fallback).Error())
	}
	input.currency = cmp.Or(p.Currency, fallback)
	// A new adjustment must fit the accepted currency. An early adjustment retains its
	// fingerprint even if its precision later proves unusable.
	if len(known) == 0 && p.Deferred && fallback != "" && p.Decimal != "" {
		if _, err := money.Minor(ev.Properties[propTotal], fallback); err != nil {
			return input, events.Reject(refuse("%s: total %s", ev.Action, err).Error())
		}
	}
	input.fingerprint = financialKey(ws, "input", fmt.Sprintf("%q:%q:%q:%q", ev.Action, orderKey, p.Decimal, refundKey))
	if !ev.OccurredAt.IsZero() {
		input.occurred = ev.OccurredAt.UTC().Format(time.RFC3339Nano)
	}
	input.seen = make(map[string]bool, len(known))
	for _, binding := range known {
		if binding.Fingerprint != input.fingerprint || cmp.Or(binding.Currency, fallback) != input.currency ||
			(input.occurred != "" && input.occurred != binding.OccurrenceTime) {
			input.conflict = true
		}
		input.occurred = binding.OccurrenceTime
		input.seen[binding.IdentityKey] = true
	}
	return input, nil
}

// An accepted completion supplies the currency even before its Order has been projected.
func currencyOfOrder(ctx context.Context, s *ent.Scoped, orderID, orderKey string) (string, error) {
	binding, err := s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKey(orderKey)).Only(ctx)
	switch {
	case err == nil:
		return binding.Currency, nil
	case !ent.IsNotFound(err):
		return "", fmt.Errorf("read the accepted completion of order %q: %w", orderID, err)
	}
	found, err := s.Order().Query().Where(order.OrderID(orderID)).Select(order.FieldCurrency).Strings(ctx)
	if err != nil {
		return "", fmt.Errorf("read the currency of order %q: %w", orderID, err)
	}
	if len(found) == 0 {
		return "", nil
	}
	return found[0], nil
}
