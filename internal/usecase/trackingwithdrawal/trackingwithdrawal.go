// Package trackingwithdrawal is the use case of the withdrawals of tracking (ADR 0120): a refusal's
// reach-back (Withdraw) and the withdrawal by the default (WithdrawUngranted).
//
// A refusal reaches back: once a Destination refuses tracking, what was collected of its earlier
// Outbound messages goes. The reach-back itself, what each batch withdraws and deletes, is
// reachbackunchecked's, which an Erasure that comes first runs too (ADR 0113); this use case runs
// its batches, each in a transaction of its own.
//
// A default turned to `dont_track` withdraws, but deletes nothing, and leaves the Events as they
// are (they are immutable, ADR 0002): each message of a Destination without a granted records the
// withdrawal of its tracking, so its clicks credit no Order from then on (outboundmessages.LastClick
// reads the message, which is kept at any age, ADR 0215), and so
// does the credit of every Order credited through one of its clicks (orders.MarkCreditsWithdrawn),
// so the attributed revenue keeps the Order and no Revenue per recipient counts it (ADR 0191).
//
// The messages' rows are taken for their update first, in each batch's transaction, so a hit, a
// stamp's projection or an Order's credit of one of them either commits before the batch (and the
// batch deletes or marks it) or waits and finds the message withdrawn (and records nothing).
package trackingwithdrawal

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reachbackunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// UseCase is the withdrawals of tracking over the event bus, the Outbound messages and the Orders,
// and the reach-back of a refusal.
type UseCase struct {
	bus         *events.Bus
	withdrawals *outboundmessagesunchecked.Module
	orders      *orders.Module
	reachBack   *reachbackunchecked.Module
	results     *workspaceresults.Module
}

// Owners are the modules whose rows the withdrawals and the reach-back change. They are the
// reach-back's own (reachbackunchecked.Owners), which only a use case may name (ADR 0110).
type Owners struct {
	OutboundMessages *outboundmessages.Module
	Automations      *automations.Module
	Orders           *orders.Module
	Results          *workspaceresults.Module
	Sources          *contactsources.Module
}

// New returns the withdrawals over the owners of what they change, on the clock a withdrawal records
// its moment by. It builds the withdrawals and the reach-back (ADR 0110: only a use case imports them).
func New(bus *events.Bus, owners Owners, now func() time.Time) *UseCase {
	return &UseCase{
		bus: bus, withdrawals: outboundmessagesunchecked.New(owners.OutboundMessages, now), orders: owners.Orders,
		reachBack: reachbackunchecked.New(bus.Registry(), reachbackunchecked.Owners(owners), now),
		results:   owners.Results,
	}
}

// Refusal is the Destination that refused tracking, in the form its consent is stored in.
type Refusal struct {
	Channel     channels.Channel
	Destination string
}

// Withdraw reaches back from the refusal r to every Outbound message of its Destination in the
// Workspace of s, whatever its status, a batch at a time in id order
// (reachbackunchecked.Module.Withdraw), each batch a transaction of its own whose result persists
// at once. It is idempotent, as the reach-back is, so a second run, or one that resumes a run cut
// short, changes nothing more.
func (u *UseCase) Withdraw(ctx context.Context, s *scoped.Scoped, r Refusal) error {
	which := outboundmessages.OfDestination(r.Channel, r.Destination)
	var got reachbackunchecked.Progress
	for {
		after := got.Last
		err := u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			var err error
			got, err = u.reachBack.Withdraw(ctx, ts, which, after)
			return err
		})
		if err != nil {
			return fmt.Errorf("withdraw the tracking of a %s destination: %w", r.Channel, err)
		}
		if !got.More {
			return nil
		}
	}
}

// Ungranted is a run of the withdrawal by the default: the messages created up to Before, after the
// message id After, in up to Batches transactions of Limit messages each
// (outboundmessagesunchecked.Module.WithdrawUngrantedIn).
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
func (u *UseCase) WithdrawUngranted(ctx context.Context, s *scoped.Scoped, in Ungranted) (Progress, error) {
	out := Progress{Last: in.After, More: true}
	for range in.Batches {
		err := u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			taken, err := u.withdrawals.WithdrawUngrantedIn(ctx, ts, outboundmessagesunchecked.UngrantedPage{Before: in.Before, After: out.Last, Limit: in.Limit})
			if err != nil {
				return err
			}
			out.More = len(taken) == in.Limit
			if len(taken) == 0 {
				return nil
			}
			out.Last = taken[len(taken)-1].ID
			ids := lo.Map(taken, func(m *ent.OutboundMessage, _ int) int64 { return m.ID })
			if err := u.results.MarkCreditsWithdrawn(ctx, ts, ids); err != nil {
				return err
			}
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
