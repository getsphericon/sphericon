package orders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/orderfact"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// financialKey keeps a customer-supplied identifier out of financial history. Quoting each
// variable-length component distinguishes every scope even when the shop uses delimiters in IDs.
func financialKey(workspaceID int64, namespace, id string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%q:%q", workspaceID, namespace, id))
	return hex.EncodeToString(sum[:])
}

func (p Parsed) refundKey(workspaceID int64, origin string) string {
	if p.RefundID == "" {
		return ""
	}
	if origin == "" {
		return financialKey(workspaceID, "refund:"+p.OrderID, p.RefundID)
	}
	return financialKey(workspaceID, "scoped-refund:"+orderKey(workspaceID, p.OrderID, origin), p.RefundID)
}

// A purchase correction replaces the purchase amount. Each refund remains in force and a
// cancellation closes the Order, whatever later purchase corrections say.
type balance struct {
	purchase  decimal.Decimal
	refunded  decimal.Decimal
	cancelled bool
}

func (b *balance) apply(kind orderfactkind.Kind, amount *decimal.Decimal) {
	switch kind {
	case orderfactkind.Completed, orderfactkind.Updated:
		b.purchase = lo.FromPtr(amount)
	case orderfactkind.Refunded:
		b.refunded = b.refunded.Add(lo.FromPtr(amount))
	case orderfactkind.Cancelled:
		b.cancelled = true
	}
}

func (b *balance) net() decimal.Decimal {
	if b.cancelled {
		return decimal.Zero
	}
	return decimal.Max(b.purchase.Sub(b.refunded), decimal.Zero)
}

// sourceTime splits an instant without rounding across a Report day or losing the order of
// two shop facts in the same PostgreSQL microsecond.
func sourceTime(at time.Time) (micro time.Time, nanos int16) {
	return at.Truncate(time.Microsecond), int16(at.Nanosecond() % int(time.Microsecond))
}

// restatement gathers the facts one transaction retains for an Order, so the Order is restated
// once, from the earliest of them, however many it drains (ADR 0064).
type restatement struct {
	ord *ent.Order
	// since is the time of the earliest fact retained, when retained says one was.
	since    time.Time
	retained bool
	// lines is whether a retained fact sent products (restate's newLines).
	lines bool
}

// retain inserts one fact of the Order. A redelivery, under any of its Event, completion and
// refund identities, inserts nothing and widens nothing.
func (r *restatement) retain(ctx context.Context, s *ent.Scoped, kind orderfactkind.Kind, p Parsed, eventKey string, at time.Time) error {
	micro, nanos := sourceTime(at)
	create := s.OrderFact().Create().SetOrderKey(orderKeyOf(s, r.ord)).SetKind(kind).
		SetCurrency(r.ord.Currency).SetEventKey(eventKey).SetOccurredAt(micro).SetSubmicroNanos(nanos)
	if p.Decimal != "" {
		create.SetTotal(p.Total.Decimal())
	}
	if p.RefundID != "" {
		create.SetRefundKey(p.RefundID)
	}
	if p.Lines != nil {
		create.SetLines(p.Lines)
	}
	inserted, err := db.Inserted(create.OnConflictColumns().DoNothing().Exec(ctx))
	if err != nil {
		return fmt.Errorf("retain the %s fact of order %q: %w", kind, r.ord.OrderID, err)
	}
	if !inserted {
		return nil
	}
	if !r.retained || micro.Before(r.since) {
		r.since = micro
	}
	r.retained = true
	r.lines = r.lines || p.Lines != nil
	return nil
}

// run restates the Order from the earliest fact retained, once; it does nothing when none was.
func (r *restatement) run(ctx context.Context, s *ent.Scoped) error {
	if !r.retained {
		return nil
	}
	return restate(ctx, s, r.ord, r.since, r.lines)
}

func orderKeyOf(s *ent.Scoped, ord *ent.Order) string {
	return orderKey(s.WorkspaceID(), ord.OrderID, ord.OriginKey)
}

// restate runs inside the worker's Order transaction. Only movements at or after the new
// fact can change. Earlier facts still supply the balance at the start of that interval.
//
// The Order's lines are those of the last fact in that order that sent products (ADR 0162), so an
// older Update that arrives later leaves the newer lines. Only a fact that sent them can change
// the result (newLines); a refund, a cancellation and a fact without products leave them.
func restate(ctx context.Context, s *ent.Scoped, ord *ent.Order, since time.Time, newLines bool) error {
	facts, err := s.OrderFact().Query().Where(orderfact.OrderKey(orderKeyOf(s, ord))).
		Order(ent.Asc(orderfact.FieldOccurredAt, orderfact.FieldSubmicroNanos, orderfact.FieldEventKey)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the financial history of order %q: %w", ord.OrderID, err)
	}
	var opening decimal.Decimal
	for _, fact := range facts {
		if fact.Kind == orderfactkind.Completed {
			opening = lo.FromPtr(fact.Total)
			break
		}
	}
	if _, err := s.OrderMovement().Delete().Where(ordermovement.OrderID(ord.ID), ordermovement.OccurredAtGTE(since)).Exec(ctx); err != nil {
		return fmt.Errorf("clear movements to restate for order %q: %w", ord.OrderID, err)
	}
	// Completion makes the purchase available even to adjustments dated before it. Those
	// adjustments move on their own days; the opening amount moves on the completion day.
	b := balance{purchase: opening}
	var movements []*ent.OrderMovementScopedCreate
	for _, fact := range facts {
		before := b.net()
		b.apply(fact.Kind, fact.Total)
		if fact.OccurredAt.Before(since) {
			continue
		}
		delta := b.net().Sub(before)
		if fact.Kind == orderfactkind.Completed {
			delta = delta.Add(opening)
		}
		movements = append(movements, newMovement(s, ord).SetKind(fact.Kind).
			SetChange(delta).SetOccurredAt(fact.OccurredAt))
	}
	if newLines {
		if err := restateLines(ctx, s, ord, facts); err != nil {
			return err
		}
	}
	// Bound each insert's parameters when an old fact restates a long Order history.
	for batch := range slices.Chunk(movements, 1000) {
		if err := s.OrderMovement().CreateBulk(batch...).Exec(ctx); err != nil {
			return fmt.Errorf("restate movements of order %q: %w", ord.OrderID, err)
		}
	}
	return nil
}

// restateLines gives the Order the lines of the last of facts, in source order, that sent products.
func restateLines(ctx context.Context, s *ent.Scoped, ord *ent.Order, facts []*ent.OrderFact) error {
	for _, fact := range slices.Backward(facts) {
		if fact.Lines == nil {
			continue
		}
		// Read again as text: the lines the fact was read with hold each price as a float64.
		var documents []db.Document
		err := s.OrderFact().Query().Where(orderfact.ID(fact.ID)).Modify(db.SelectDocument(orderfact.FieldLines)).Scan(ctx, &documents)
		if err != nil {
			return fmt.Errorf("read the lines of order %q: %w", ord.OrderID, err)
		}
		lines, err := db.ExactDocuments[[]Line](documents)
		if err != nil {
			return fmt.Errorf("read the lines of order %q: %w", ord.OrderID, err)
		}
		if err := s.Order().UpdateOneID(ord.ID).SetLines(lines[fact.ID]).Exec(ctx); err != nil {
			return fmt.Errorf("keep the lines of order %q: %w", ord.OrderID, err)
		}
		return nil
	}
	return nil
}
