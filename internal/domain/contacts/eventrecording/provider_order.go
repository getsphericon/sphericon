package eventrecording

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// ProviderOrder is one report of a paid order of a directly connected store, as it stands now.
type ProviderOrder struct {
	Origin     orderorigin.Origin
	Order      *v1.Order
	Historical bool
	LiveSince  *time.Time
	Delivery   BusinessEvent
	// OfAnyone takes a past order of someone the Workspace does not know too, without a Contact, and creates
	// none for a new one: the Event the order was told with decided who becomes a Contact.
	OfAnyone bool
}

// RecordProviderOrderIn compares a report with what is known of the order and records what is new as
// the order Events of the external API (ADR 0386): its completion, a change of the purchase, each
// refund and the cancellation, once each. Its record is not Taken when nothing of the order is: a past
// order of someone the Workspace does not know. A report refused leaves nothing behind. One that
// disagrees with an accepted fact returns orders.ErrConflictingFact beside what it added all the same.
func (m *Module) RecordProviderOrderIn(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder) (BusinessRecord, error) {
	var none BusinessRecord
	report, err := readReport(fact.Order)
	if err != nil {
		return none, err
	}
	// Hold the order intake lock before reading what is known of the order and before referencing a
	// Contact, as the other order intake paths do.
	if err := m.orders.LockIntake(ctx, ts); err != nil {
		return none, err
	}
	accepts, err := m.orders.AcceptsFeed(ctx, ts, fact.Origin, orderorigin.Direct)
	if err != nil || !accepts {
		return BusinessRecord{Taken: err == nil}, err
	}
	var record BusinessRecord
	var conflict error
	err = ts.Savepoint(ctx, func() error {
		record, conflict, err = m.recordReport(ctx, ts, fact, report)
		return err
	})
	if err != nil {
		return none, err
	}
	return record, conflict
}

// orderReport is a report with its values read.
type orderReport struct {
	purchase                           orders.Purchase
	occurredAt, updatedAt, cancelledAt time.Time
	refundedAt                         []time.Time
}

func readReport(order *v1.Order) (orderReport, error) {
	var failed error
	at := func(value string, invalid i18n.ID) time.Time {
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			failed = eventintake.Reject(i18n.Msg(invalid, nil))
		}
		return parsed
	}
	report := orderReport{
		purchase:   orders.Purchase{Currency: order.GetCurrency(), Total: order.GetTotal()},
		occurredAt: at(order.GetOccurredAt(), i18n.ErrorsOrderTimeOccurrence), updatedAt: at(order.GetUpdatedAt(), i18n.ErrorsOrderTimeUpdate),
	}
	if order.GetCancelledAt() != "" {
		report.cancelledAt = at(order.GetCancelledAt(), i18n.ErrorsOrderTimeCancellation)
	}
	for _, refund := range order.GetRefunds() {
		// Without an id a refund could not be told from the same one reported again.
		if refund.GetExternalId() == "" {
			failed = eventintake.Reject(i18n.Msg(i18n.ErrorsOrderRefundWithoutId, nil))
		}
		report.refundedAt = append(report.refundedAt, at(refund.GetOccurredAt(), i18n.ErrorsOrderTimeRefund))
	}
	for _, line := range order.GetLines() {
		report.purchase.Lines = append(report.purchase.Lines, map[string]string{
			string(conditiontree.LineKeyProductID): line.GetProductId(), string(conditiontree.LineKeyVariant): line.GetVariantId(),
			string(conditiontree.LineKeyName): line.GetName(), string(conditiontree.LineKeySku): line.GetSku(),
			string(conditiontree.LineKeyQuantity): line.GetQuantity(), string(conditiontree.LineKeyPrice): line.GetUnitPrice(),
		})
	}
	return report, failed
}

func (m *Module) recordReport(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder, report orderReport) (record BusinessRecord, conflict, err error) {
	var none BusinessRecord
	id := fact.Order.GetExternalId()
	known, err := m.orders.Reported(ctx, ts, fact.Origin, id)
	if err != nil {
		return none, nil, err
	}
	// pastOrder is a first report of an order whose completion is history. A service that keeps no time
	// of a refund or a cancellation gives updatedAt, which would make one of long ago look new.
	var pastOrder bool
	if !known.Known() {
		accepted, err := known.Completion(ctx)
		if err != nil {
			return none, nil, err
		}
		// The currency of an Order is fixed at its completion (ADR 0064).
		if accepted != nil && accepted.Currency != report.purchase.Currency {
			return BusinessRecord{Taken: true}, errOrderCurrency(), nil
		}
		completion, err := m.recordCompletion(ctx, ts, fact, report, accepted != nil)
		switch {
		case errors.Is(err, orders.ErrConflictingFact):
			// Another reporter's completion stands. What this report adds to it is taken all the same.
			conflict = err
		case err != nil || !completion.taken:
			return none, nil, err
		}
		pastOrder = completion.backfill
		record.LeftOut = completion.leftOut
		first := orders.KeepInput{UpdatedAt: report.updatedAt, CompletedAt: completion.at}
		if conflict != nil && accepted != nil {
			first.CompletedAt, first.Disputed = accepted.At, true
		}
		err = known.Keep(ctx, report.purchase, first)
		if err != nil {
			return none, nil, err
		}
	} else {
		if report.purchase.Currency != known.Currency() {
			return BusinessRecord{Taken: true}, errOrderCurrency(), nil
		}
		record.corrected, err = m.recordCorrection(ctx, ts, fact, report, known)
		if err != nil {
			return none, nil, err
		}
	}
	err = m.recordRefunds(ctx, ts, fact, report, known, pastOrder)
	if err != nil {
		return none, nil, err
	}
	if !report.cancelledAt.IsZero() {
		cancelled, err := known.Cancelled(ctx)
		if err != nil {
			return none, nil, err
		}
		if !cancelled {
			err = m.recordFollowUp(ctx, ts, fact, orderFact{
				action: orders.ActionCancelled, at: report.cancelledAt, clientID: orderEventID("cancelled", id),
				past: pastOrder && report.cancelledAt.Equal(report.updatedAt),
			})
			if err != nil {
				return none, nil, err
			}
		}
	}
	record.Taken = true
	return record, conflict, nil
}

// recordCorrection records what a later report changes of the purchase known, and reports whether it does.
func (m *Module) recordCorrection(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder, report orderReport, known *orders.ReportedOrder) (bool, error) {
	correction, err := known.Correct(ctx, report.purchase, report.updatedAt)
	if err != nil || correction == nil {
		return false, err
	}
	err = m.recordFollowUp(ctx, ts, fact, orderFact{
		action: orders.ActionUpdated, at: correction.At,
		clientID:   orderEventID("updated", fact.Order.GetExternalId(), correction.At.Format(time.RFC3339Nano)),
		properties: map[string]any{"total": json.Number(correction.Purchase.Total), "products": correction.Purchase.Products()},
	})
	return err == nil, err
}

// recordRefunds records the refunds of a report not known yet. pastOrder says it is the first report of
// an order whose completion is history.
func (m *Module) recordRefunds(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder, report orderReport, known *orders.ReportedOrder, pastOrder bool) error {
	for i, refund := range fact.Order.GetRefunds() {
		refunded, err := known.Refunded(ctx, refund.GetExternalId())
		if err != nil {
			return err
		}
		if refunded {
			continue
		}
		err = m.recordFollowUp(ctx, ts, fact, orderFact{
			action: orders.ActionRefunded, at: report.refundedAt[i], clientID: orderEventID("refunded", fact.Order.GetExternalId(), refund.GetExternalId()),
			past:       pastOrder && report.refundedAt[i].Equal(report.updatedAt),
			properties: map[string]any{"total": json.Number(refund.GetTotal()), "refund_id": refund.GetExternalId()},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// errOrderCurrency is a report in another currency than its Order: a Conflict that adds nothing.
func errOrderCurrency() error {
	return errors.Join(eventintake.Reject(i18n.Msg(i18n.ErrorsOrderCurrencyChanged, nil)), orders.ErrConflictingFact)
}

// orderEventID is the client event id of a fact an order's reports add, unique in its store.
func orderEventID(what, orderID string, parts ...string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q:%q", orderID, parts))
	return what + ":" + hex.EncodeToString(sum[:])
}

// orderFact is one fact of a report as the order Event that states it.
type orderFact struct {
	action   string
	at       time.Time
	clientID string
	// past marks a fact as history whatever its time says.
	past       bool
	properties map[string]any
}

// notAhead is at, or now when it is ahead of our clock: what happened did, and only the clock that dated it
// is wrong.
func (m *Module) notAhead(at time.Time) time.Time {
	if now := m.live.Now(); at.After(now) {
		return now
	}
	return at
}

// orderInput is the order Event of a fact, with the properties every one of them has beside its own.
// What a read of the past brings is a Backfill, which starts nothing (ADR 0044). A time ahead of ours,
// by the store's clock, is read as now.
func (m *Module) orderInput(fact ProviderOrder, stated orderFact) Input {
	properties := map[string]any{
		"order_system": fact.Origin.System, "order_store": fact.Origin.Store, "order_id": fact.Order.GetExternalId(),
		"currency": fact.Order.GetCurrency(),
	}
	maps.Copy(properties, stated.properties)
	at := m.notAhead(stated.at)
	return m.settled(Input{
		Action: stated.action, OccurredAt: at, ClientEventID: stated.clientID,
		Backfill:   fact.Historical || stated.past || (fact.LiveSince != nil && at.Before(*fact.LiveSince)),
		Door:       &Door{Namespace: fmt.Sprintf("orders:%q:%q", fact.Origin.System, fact.Origin.Store), LateAsBackfill: true, ReceivedAt: fact.Delivery.ReceivedAt},
		Properties: properties,
	})
}

func orderPerson(fact ProviderOrder) contacts.AliasKeys {
	return contacts.AliasKeys{
		SubjectID: lo.EmptyableToPtr(fact.Delivery.Operation.GetUserId()),
		Email:     lo.EmptyableToPtr(cmp.Or(fact.Order.GetEmail(), fact.Delivery.Operation.GetEmail())),
		Phone:     lo.EmptyableToPtr(fact.Delivery.Operation.GetPhone()),
	}
}

// recordedCompletion is what became of the completion of a report: whether the order is taken, and
// whether as history and of what time.
type recordedCompletion struct {
	taken, backfill bool
	at              time.Time
	// leftOut names what the Contact the completion created was written without.
	leftOut []businesseventprocessing.LeftOut
}

// recordCompletion records the completion of an order not reported before. accepted says another
// reporter's completion of it is accepted: the report is then of an order the Workspace holds, and
// taken also when its person is unknown, without creating one.
func (m *Module) recordCompletion(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder, report orderReport, accepted bool) (recordedCompletion, error) {
	in := m.orderInput(fact, orderFact{
		action: orders.ActionCompleted, at: report.occurredAt, clientID: fact.Order.GetExternalId(),
		properties: map[string]any{"total": json.Number(fact.Order.GetTotal()), "products": report.purchase.Products()},
	})
	done := recordedCompletion{taken: true, backfill: in.Backfill, at: in.OccurredAt}
	if err := m.validateEvent(in); err != nil {
		return done, err
	}
	collected := m.collected(ts, in, in.Door.namespace())
	collected.OrderFeed = orderorigin.Direct
	keys := orderPerson(fact)
	var err error
	collected.ContactID, err = m.businessContactReference(ctx, ts, keys, fact.Delivery)
	if err != nil {
		return done, err
	}
	if collected.ContactID == 0 {
		// Erasure strips the customer from a durable delivery. Its financial fact still applies.
		if accepted || fact.OfAnyone || (!namesBusinessPerson(keys) && fact.Delivery.Operation != nil) {
			_, err := m.accept(ctx, ts, in, collected, nil)
			return done, err
		}
		if in.Backfill || !namesBusinessPerson(keys) {
			done.taken = false
			return done, nil
		}
	}
	record, err := m.acceptBusinessClaim(ctx, ts, in, collected, keys, nil)
	done.leftOut = record.LeftOut
	return done, err
}

// recordFollowUp records a later fact of an accepted order. It is of the Contact the report names, if
// the Workspace holds them, and never creates one: the order was taken already, and a person erased
// since stays erased.
func (m *Module) recordFollowUp(ctx context.Context, ts *scoped.Scoped, fact ProviderOrder, stated orderFact) error {
	in := m.orderInput(fact, stated)
	if err := m.validateEvent(in); err != nil {
		return err
	}
	collected := m.collected(ts, in, in.Door.namespace())
	collected.OrderFeed = orderorigin.Direct
	var err error
	collected.ContactID, err = m.businessContactReference(ctx, ts, orderPerson(fact), fact.Delivery)
	if err != nil {
		return err
	}
	_, err = m.accept(ctx, ts, in, collected, nil)
	return err
}
