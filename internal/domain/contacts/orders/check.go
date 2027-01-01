package orders

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// disagreement is how an Event disagrees with an accepted financial identity, which conflictReason
// words. Of two, the greater one is named: an Event of another fact (conflictFact) differs in its
// time or its lines as a matter of course; other lines are named before another time, which no new
// Order Updated corrects; and another currency before another fact, whose correction would be
// refused in that currency too.
type disagreement int

const (
	noConflict disagreement = iota
	conflictTime
	conflictLines
	// conflictFact is another action, order, amount or refund: the fingerprint holds them together.
	conflictFact
	conflictCurrency
)

type financialInput struct {
	keys               []string
	eventKey           string
	fingerprint        string
	claimedLinesDigest string // the digest of the lines the Event claims, empty when it claims none
	boundLinesDigest   string // the digest a new binding keeps: the accepted fact's own when there is one
	currency           string
	occurred           string
	seen               map[string]bool
	ignored            bool
	// conflict is how the Event disagrees with the accepted financial identities, noConflict when it
	// agrees.
	conflict disagreement
}

func inspect(ctx context.Context, s *scoped.Scoped, ev *events.CollectedEvent) (financialInput, error) {
	var input financialInput
	p, err := Parse(ev.Action, ev.Properties, nil)
	if err != nil {
		return input, eventintake.Reject(validation.TextOf(err))
	}
	ws := s.WorkspaceID()
	originID, ignored, err := acceptedOrigin(ctx, s, ev)
	if err != nil || ignored {
		input.ignored = ignored
		return input, err
	}
	orderKey := orderKey(ws, p.OrderID, originID)
	refundKey := p.refundKey(ws, originID)
	var cancellation string
	switch {
	case ev.Action == ActionCompleted:
		input.keys = append(input.keys, orderKey)
	case ev.Action == ActionCancelled:
		cancellation = cancellationKey(ws, p.OrderID, originID)
		input.keys = append(input.keys, cancellation)
	case refundKey != "":
		input.keys = append(input.keys, refundKey)
	}
	if ev.DedupID != "" {
		input.eventKey = eventIdentityKey(ws, ev.DedupID)
		input.keys = append(input.keys, input.eventKey)
	}
	// The Order's own key is read with the Event's keys, in one query: it names the currency a
	// refund or an adjustment is held to. A refund's keys do not include it, so it is told apart below.
	bindings, err := s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKeyIn(append([]string{orderKey}, input.keys...)...)).All(ctx)
	if err != nil {
		return input, fmt.Errorf("look up financial identities: %w", err)
	}
	known := lo.Filter(bindings, func(b *ent.OrderFactIdentity, _ int) bool { return slices.Contains(input.keys, b.IdentityKey) })
	var fallback string
	if ev.Action != ActionCompleted {
		fallback, err = currencyOfOrder(ctx, s, p.OrderID, originID, orderKey, bindings)
		if err != nil {
			return input, err
		}
	}
	if len(known) == 0 && fallback != "" && p.Currency != "" && p.Currency != fallback {
		return input, eventintake.Reject(i18n.Msg(i18n.ErrorsOrderCurrencyDiffers, map[string]any{argAction: ev.Action, "Currency": p.Currency, "OrderCurrency": fallback}))
	}
	input.currency = cmp.Or(p.Currency, fallback)
	// A new adjustment must fit the accepted currency. An early adjustment retains its
	// fingerprint even if its precision later proves unusable.
	if len(known) == 0 && p.Deferred && fallback != "" && p.Decimal != "" {
		if _, err := money.Parse(ev.Properties[propTotal], fallback); err != nil {
			return input, eventintake.Reject(i18n.Msg(i18n.ErrorsOrderTotal, map[string]any{argAction: ev.Action, "Reason": i18n.TextOf(err)}))
		}
	}
	input.fingerprint = financialKey(ws, "input", fmt.Sprintf("%q:%q:%q:%q", ev.Action, orderKey, p.Decimal, refundKey))
	if !ev.OccurredAt.IsZero() {
		input.occurred = ev.OccurredAt.UTC().Format(time.RFC3339Nano)
	}
	input.claimedLinesDigest, err = linesDigest(p.Lines)
	if err != nil {
		return input, err
	}
	input.boundLinesDigest = input.claimedLinesDigest
	input.seen = make(map[string]bool, len(known))
	for _, binding := range known {
		// The first time known of a cancellation stands: a further one is a repeat whatever it says.
		if binding.IdentityKey == cancellation {
			input.seen[binding.IdentityKey] = true
			continue
		}
		input.compare(binding, fallback)
	}
	return input, nil
}

// compare reads an accepted identity of the Event: whether the Event agrees with it, and the time and
// the lines it was accepted with, which stand.
func (input *financialInput) compare(binding *ent.OrderFactIdentity, fallback string) {
	input.conflict = max(input.conflict, input.differs(binding, fallback))
	input.occurred = binding.OccurrenceTime
	input.boundLinesDigest = binding.LinesDigest
	input.seen[binding.IdentityKey] = true
}

func (input *financialInput) differs(binding *ent.OrderFactIdentity, fallback string) disagreement {
	otherCurrency := cmp.Or(binding.Currency, fallback) != input.currency
	switch {
	// Named before another fact only when the Event is in a currency: one that names none and whose
	// Order is unknown is told what else differs.
	case otherCurrency && input.currency != "":
		return conflictCurrency
	case binding.Fingerprint != input.fingerprint:
		return conflictFact
	// An Event that claims no lines, or an identity that holds none, agrees with any.
	case input.claimedLinesDigest != "" && binding.LinesDigest != "" && input.claimedLinesDigest != binding.LinesDigest:
		return conflictLines
	case input.occurred != "" && input.occurred != binding.OccurrenceTime:
		return conflictTime
	case otherCurrency:
		return conflictCurrency
	default:
		return noConflict
	}
}

// An accepted completion supplies the currency even before its Order has been projected: its
// binding is among those already read, and only without one is the Order itself read.
func currencyOfOrder(ctx context.Context, s *scoped.Scoped, orderID, originID, orderKey string, bindings []*ent.OrderFactIdentity) (string, error) {
	if binding, ok := lo.Find(bindings, func(b *ent.OrderFactIdentity) bool { return b.IdentityKey == orderKey }); ok {
		return binding.Currency, nil
	}
	found, err := s.Order().Query().Where(order.OriginKey(originID), order.OrderID(orderID)).Select(order.FieldCurrency).Strings(ctx)
	if err != nil {
		return "", fmt.Errorf("read the currency of order %q: %w", orderID, err)
	}
	if len(found) == 0 {
		return "", nil
	}
	return found[0], nil
}
