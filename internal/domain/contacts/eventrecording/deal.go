package eventrecording

import (
	"context"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// DealOrders says that the won deals of a CRM's account are Orders (ADR 0426).
type DealOrders struct {
	Origin orderorigin.Origin
	// Since is when the Connection was told so. What became of a deal before it makes and cancels no Order,
	// whenever it is reported: a read of a CRM's whole history tells it again.
	Since time.Time
}

// dealOf is what the Event says of a deal that is to be told to the Orders, nil when it says nothing or
// won deals are no Orders.
func (d *DealOrders) dealOf(event *v1.EventSourceResult) *v1.EventSourceTrack {
	if track := event.GetTrack(); d != nil && track.GetDeal() != nil {
		return track
	}
	return nil
}

// LockDealsIn takes the Workspace's Orders lock when an item tells of a deal that may be an Order. A
// transaction that records several items takes it before the first: an item writes its Contact, and the
// other order intake paths lock the Orders before one.
func (m *Module) LockDealsIn(ctx context.Context, ts *scoped.Scoped, items []SyncedEvent) error {
	if !slices.ContainsFunc(items, func(item SyncedEvent) bool { return item.Deals.dealOf(item.Track) != nil }) {
		return nil
	}
	return m.orders.LockIntake(ctx, ts)
}

// recordDeal makes or cancels the Orders of the deal that the Event of fact tells of, under the Orders
// lock its caller holds and after the Event, which finds or creates its person. One refused creates nobody:
// the Order is then of the Contact the Workspace knows, or of nobody. It reports
// whether an Order was made or cancelled. An Order in another currency stays as it is, with
// orders.ErrConflictingFact beside what was recorded.
func (m *Module) recordDeal(ctx context.Context, ts *scoped.Scoped, deals *DealOrders, fact ProviderOrder) (changed bool, err error) {
	track := deals.dealOf(fact.Delivery.Operation)
	if track == nil {
		return false, nil
	}
	fact.Origin, fact.OfAnyone = deals.Origin, true
	accepts, err := m.orders.AcceptsFeed(ctx, ts, fact.Origin, orderorigin.Direct)
	if err != nil || !accepts {
		return false, err
	}
	var conflict error
	err = ts.Savepoint(ctx, func() error {
		if won := track.GetDealWon(); won != nil {
			changed, conflict, err = m.recordWon(ctx, ts, deals, fact, won)
		} else {
			changed, err = m.recordLeft(ctx, ts, deals, fact, track.GetDealLeftWon())
		}
		return err
	})
	if err != nil {
		return false, err
	}
	return changed, conflict
}

func (m *Module) recordWon(ctx context.Context, ts *scoped.Scoped, deals *DealOrders, fact ProviderOrder, won *v1.DealWon) (changed bool, conflict, err error) {
	if won.GetWonAt().CheckValid() != nil {
		return false, nil, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
	}
	deal, wonAt := orders.NewDeal(ts, deals.Origin, won.GetExternalId()), won.GetWonAt().AsTime()
	if wonAt.Before(deals.Since) {
		return false, nil, nil
	}
	// A later winning says that the deal had left Won before it, also when no leaving came.
	changed, err = m.cancelWinnings(ctx, ts, deal, fact, turn{at: wonAt})
	if err != nil {
		return false, nil, err
	}
	priced := orders.TakesAmount(won.GetAmount(), won.GetCurrency())
	if err := deal.KeepWon(ctx, wonAt, priced); err != nil || !priced {
		return changed, nil, err
	}
	fact.Order = &v1.Order{ExternalId: deal.OrderID(wonAt), Currency: won.GetCurrency(), Total: won.GetAmount()}
	known, err := m.orders.Reported(ctx, ts, fact.Origin, fact.Order.GetExternalId())
	if err != nil {
		return false, nil, err
	}
	if known.Known() {
		if won.GetCurrency() != known.Currency() {
			return changed, errOrderCurrency(), nil
		}
		cancelled, err := known.Cancelled(ctx)
		if err != nil || cancelled {
			return changed, nil, err
		}
	}
	ended, err := deal.EndOf(ctx, wonAt)
	if err != nil {
		return false, nil, err
	}
	report, conflict, err := m.recordReport(ctx, ts, fact, orderReport{
		purchase:   orders.Purchase{Currency: won.GetCurrency(), Total: won.GetAmount()},
		occurredAt: wonAt, updatedAt: statedAt(fact.Delivery), cancelledAt: ended,
	})
	return changed || !known.Known() || report.corrected, conflict, err
}

// statedAt is as of when a report of a deal says what it says: the CRM tells no time of a change of the
// amount, so a report that came later is taken as newer.
func statedAt(delivery BusinessEvent) time.Time {
	if asOf := delivery.Operation.GetPropertiesAsOf(); asOf != nil && asOf.CheckValid() == nil {
		return asOf.AsTime()
	}
	return delivery.ReceivedAt
}

func (m *Module) recordLeft(ctx context.Context, ts *scoped.Scoped, deals *DealOrders, fact ProviderOrder, left *v1.DealLeftWon) (bool, error) {
	if left.GetLeftAt().CheckValid() != nil {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
	}
	deal, leftAt := orders.NewDeal(ts, deals.Origin, left.GetExternalId()), left.GetLeftAt().AsTime()
	if leftAt.Before(deals.Since) {
		return false, nil
	}
	if err := deal.KeepLeft(ctx, leftAt); err != nil {
		return false, err
	}
	return m.cancelWinnings(ctx, ts, deal, fact, turn{at: leftAt, left: true})
}

// turn is what ends the winnings of a deal before it.
type turn struct {
	at time.Time
	// left tells a deal that left Won from one that was won again.
	left bool
}

// cancelWinnings cancels the Orders of the winnings that by ends. One that was cancelled before, by a
// report or by another way, stays cancelled as it was.
func (m *Module) cancelWinnings(ctx context.Context, ts *scoped.Scoped, deal *orders.Deal, fact ProviderOrder, by turn) (changed bool, err error) {
	winnings, err := deal.OrderedBefore(ctx, by.at, by.left)
	if err != nil {
		return false, err
	}
	for _, wonAt := range winnings {
		id := deal.OrderID(wonAt)
		known, err := m.orders.Reported(ctx, ts, fact.Origin, id)
		if err != nil {
			return false, err
		}
		cancelled, err := known.Cancelled(ctx)
		if err != nil {
			return false, err
		}
		if cancelled || !known.Known() {
			continue
		}
		fact.Order = &v1.Order{ExternalId: id, Currency: known.Currency()}
		err = m.recordFollowUp(ctx, ts, fact, orderFact{action: orders.ActionCancelled, at: by.at, clientID: orderEventID("cancelled", id)})
		if err != nil {
			return false, err
		}
		changed = true
	}
	return changed, nil
}
