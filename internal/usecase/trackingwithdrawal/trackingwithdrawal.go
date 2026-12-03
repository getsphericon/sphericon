// Package trackingwithdrawal is the use case of the withdrawals of tracking (ADR 0120): a refusal's
// reach-back (Withdraw) and the withdrawal by the default (WithdrawUngranted).
//
// A refusal reaches back: once a
// Destination refuses tracking, what was collected of its earlier Outbound messages goes. Each
// message records the withdrawal of its tracking, and the opens and clicks recorded of it (their
// Events, human and machine), its opened and clicked stamps and the credit of every Order credited
// through one of its clicks are deleted, and so is every copy a Wait for event kept of one of those
// Events (ADR 0136). What they did stays: an Automation the Events triggered, its Enrollment, the
// path a Wait for event took on one, a send, a Rule's action, a picked Winner, a Broadcast's frozen
// figures.
//
// A default turned to `dont_track` withdraws, but deletes nothing, and leaves the Events as they
// are (they are immutable, ADR 0002): each message of a Destination without a granted records the
// withdrawal of its tracking, so its clicks credit no Order from then on (outboundmessages.LastClick
// reads the message, and message retention keeps the withdrawal of a message it deletes), and so
// does the credit of every Order credited through one of its clicks (orders.MarkCreditsWithdrawn),
// so the attributed revenue keeps the Order and no Revenue per recipient counts it (ADR 0191).
//
// It writes the rows of four owners, each through the owner's function: the Outbound messages
// (outboundmessages), the Events (eventsunchecked, which only a use case imports), the Orders
// (orders) and the Step records that keep a copy (automations). The messages' rows are taken for
// their update first, in each batch's transaction, so a hit, a stamp's projection or an Order's
// credit of one of them either commits before the batch (and the batch deletes or marks it) or
// waits and finds the message withdrawn (and records nothing).
package trackingwithdrawal

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// Batch is the messages one transaction of the reach-back takes: few enough that a Destination
// with a long history never holds a long lock.
const Batch = 500

// UseCase is the reach-back of a refusal of tracking over the event bus, the Outbound messages, the
// Orders and the Automations' kept Events.
type UseCase struct {
	bus         *events.Bus
	messages    *outboundmessages.Module
	orders      *orders.Module
	automations *automations.Module
	events      *eventsunchecked.Module
	batch       int
}

// New returns the withdrawals, a reach-back taking batch messages to a transaction (Batch; a test
// passes 1 to turn every loop).
func New(bus *events.Bus, messages *outboundmessages.Module, credits *orders.Module, automationsModule *automations.Module, batch int) *UseCase {
	return &UseCase{bus: bus, messages: messages, orders: credits, automations: automationsModule, events: eventsunchecked.New(), batch: batch}
}

// Refusal is the Destination that refused tracking, in the form its consent is stored in.
type Refusal struct {
	Channel     channels.Channel
	Destination string
}

// Withdraw reaches back from the refusal r to every Outbound message of its Destination in the
// Workspace of s, whatever its status, a batch at a time in id order, each batch a transaction of
// its own whose result persists at once. It is idempotent: a message withdrawn before keeps its
// first moment and has nothing left to delete, so a second run, or one that resumes a run cut
// short, changes nothing more.
func (u *UseCase) Withdraw(ctx context.Context, s *ent.Scoped, r Refusal) error {
	which := outboundmessages.OfDestination(r.Channel, r.Destination)
	var after int64
	for {
		var taken []*ent.OutboundMessage
		err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
			var err error
			taken, err = u.messages.WithdrawTracking(ctx, ts, outboundmessages.WithdrawalBatch{Messages: which, After: after, Limit: u.batch})
			if err != nil || len(taken) == 0 {
				return err
			}
			return u.forget(ctx, ts, taken)
		})
		if err != nil {
			return fmt.Errorf("withdraw the tracking of a %s destination: %w", r.Channel, err)
		}
		if len(taken) < u.batch {
			return nil
		}
		after = taken[len(taken)-1].ID
	}
}

// forget deletes what was recorded of the withdrawn messages: their opens and clicks, the copies a
// Wait for event kept of them, their stamps and the credits their clicks earned. The copies are
// cleared by the ids of the Events deleted in the same transaction, so a run that resumes finds
// neither the Events nor their copies left.
func (u *UseCase) forget(ctx context.Context, ts *ent.Scoped, msgs []*ent.OutboundMessage) error {
	ids := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) int64 { return m.ID })
	if err := u.messages.ForgetEngagement(ctx, ts, ids); err != nil {
		return err
	}
	deleted, err := u.events.DeleteEngagementOf(ctx, ts, msgs)
	if err != nil {
		return fmt.Errorf("delete the opens and clicks: %w", err)
	}
	if err := u.automations.ForgetKept(ctx, ts, deleted); err != nil {
		return fmt.Errorf("clear the kept copies of the opens and clicks: %w", err)
	}
	return u.orders.ClearCredits(ctx, ts, ids)
}

// Ungranted is a run of the withdrawal by the default: the messages created up to Before, after the
// message id After, in up to Batches transactions of Limit messages each
// (outboundmessages.WithdrawUngrantedIn).
type Ungranted struct {
	Before  time.Time
	After   int64
	Limit   int
	Batches int
}

// Progress is how far a withdrawal by the default got: the last message id it reached, and whether
// messages may be left after it.
type Progress struct {
	Last int64
	More bool
}

// WithdrawUngranted withdraws the tracking of the tracked messages of the Workspace of s created up
// to in.Before whose Destination has no granted Engagement tracking consent on their Channel (ADR
// 0120), in up to in.Batches batches of in.Limit messages after the message id in.After, each in a
// transaction of its own that persists at once. Each batch marks the credits the withdrawn
// messages' clicks earned in the transaction that withdraws them, and deletes nothing. It is
// idempotent: a message withdrawn stays so, a mark keeps its first moment, and a run over them
// again changes nothing more.
func (u *UseCase) WithdrawUngranted(ctx context.Context, s *ent.Scoped, in Ungranted) (Progress, error) {
	out := Progress{Last: in.After, More: true}
	for range in.Batches {
		err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
			taken, err := u.messages.WithdrawUngrantedIn(ctx, ts, outboundmessages.UngrantedPage{Before: in.Before, After: out.Last, Limit: in.Limit})
			if err != nil {
				return err
			}
			out.More = len(taken) == in.Limit
			if len(taken) == 0 {
				return nil
			}
			out.Last = taken[len(taken)-1].ID
			ids := lo.Map(taken, func(m *ent.OutboundMessage, _ int) int64 { return m.ID })
			return u.orders.MarkCreditsWithdrawn(ctx, ts, ids)
		})
		if err != nil {
			return out, fmt.Errorf("withdraw the tracking of the messages without a grant: %w", err)
		}
		if !out.More {
			return out, nil
		}
	}
	return out, nil
}
