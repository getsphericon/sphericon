// Package messageretention is the use case of message retention (ADR 0143): it deletes the
// Outbound messages, Broadcast recipients and tracked links older than the window and keeps the
// figures they made, and the tombstone of each message whose tracking was withdrawn (ADR 0120). A finished Broadcast is frozen whole (broadcastsunchecked), an Automation's
// old messages are counted into its figures as they go (automationsunchecked), and a Transactional
// message just goes; the deletes are Outbound send's (outboundmessagesunchecked). What is past the
// window is each owner's to say (broadcastsunchecked.FinishedBefore, outboundmessagesunchecked.Expired
// and TestReceiptExpired): the use case only unions and works them.
//
// The work fans out by Workspace (ADR 0144): Due lists the Workspaces with something past the
// window, and Prune works one of them in batches, a transaction each, whose results persist at
// once. A run that stops, by its budget of batches or by a timeout, loses at most the batch in
// flight, and the next continues from what is left: frozen figures stay frozen, deleted rows stay
// deleted. The use case takes the raw client, since Due reads across every Workspace.
package messageretention

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts/broadcastsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// Budget is the batches one run of Prune works before it stops and says more is left: enough to
// drain a day of a large Workspace's sends in a few runs, few enough for a run to fit its job's
// timeout.
const Budget = 100

// UseCase is message retention over the raw client and the event bus.
type UseCase struct {
	client    *ent.Client
	bus       *events.Bus
	unchecked *broadcastsunchecked.Module
	retention time.Duration
	batch     int
	now       func() time.Time
	// messages deletes the Outbound messages, automations counts an Automation's into its figures
	// and eventMarks marks the machine opens of a Broadcast's pruned messages, which New builds
	// (ADR 0110: only a use case imports them).
	messages    *outboundmessagesunchecked.Module
	automations *automationsunchecked.Module
	eventMarks  *eventsunchecked.Module
}

// New returns the use case deleting messages older than retention (0 disables it), batch rows to a
// transaction (drain.Size; a test passes 1 to turn every loop), by the Instance clock now. A finished
// Broadcast of catalogue is frozen and pruned by its unchecked steps.
func New(client *ent.Client, bus *events.Bus, catalogue *broadcasts.Module, retention time.Duration, batch int, now func() time.Time) *UseCase {
	return &UseCase{client: client, bus: bus, unchecked: broadcastsunchecked.New(catalogue, bus, now), retention: retention, batch: batch, now: now,
		messages: outboundmessagesunchecked.New(), automations: automationsunchecked.New(bus), eventMarks: eventsunchecked.New()}
}

// Pruned is how many Outbound messages a run deleted, by kind, and whether its budget ran out
// before the Workspace's work did.
type Pruned struct {
	Broadcast, Automation, Transactional, Confirmation, TestReceipts int
	More                                                             bool
}

// Due lists the Workspaces with something past the window: a finished Broadcast not pruned yet
// (broadcastsunchecked.FinishedBefore), a message of a kind pruned by kind that has left pending
// (outboundmessagesunchecked.Expired), or a Test send reference
// (outboundmessagesunchecked.TestReceiptExpired).
func (u *UseCase) Due(ctx context.Context) ([]int64, error) {
	if u.retention <= 0 {
		return nil, nil
	}
	cutoff := u.now().Add(-u.retention)
	var withBroadcasts []int64
	err := u.client.Broadcast.Query().
		Where(broadcastsunchecked.FinishedBefore(cutoff)).
		Unique(true).
		Select(broadcast.FieldWorkspaceID).
		Scan(ctx, &withBroadcasts)
	if err != nil {
		return nil, err
	}
	kinds := lo.Map(u.byKind(), func(k kindPrune, _ int) outboundmessage.Kind { return k.kind })
	var withMessages []int64
	err = u.client.OutboundMessage.Query().
		Where(outboundmessagesunchecked.Expired(cutoff, kinds...)).
		Unique(true).
		Select(outboundmessage.FieldWorkspaceID).
		Scan(ctx, &withMessages)
	if err != nil {
		return nil, err
	}
	var withTestReceipts []int64
	if err := u.client.TestSendReceipt.Query().Where(outboundmessagesunchecked.TestReceiptExpired(cutoff)).
		Unique(true).Select(testsendreceipt.FieldWorkspaceID).Scan(ctx, &withTestReceipts); err != nil {
		return nil, err
	}
	due := slices.Concat(withBroadcasts, withMessages, withTestReceipts)
	slices.Sort(due)
	return slices.Compact(due), nil
}

// kindPrune is how a run prunes the Outbound messages of one kind no Broadcast frees: keep, when
// set, counts each batch into the figures it made in the transaction that deletes it, and into is
// where Pruned reports how many went.
type kindPrune struct {
	kind outboundmessage.Kind
	keep func(context.Context, *ent.Scoped, []*ent.OutboundMessage) error
	into func(*Pruned) *int
}

// byKind is the kinds a run prunes by kind, in its order: an Automation's messages are counted
// into its figures as they go, and a Transactional or confirmation message just goes.
func (u *UseCase) byKind() []kindPrune {
	return []kindPrune{
		{outboundmessage.KindAutomation, u.automations.AddPruned, func(p *Pruned) *int { return &p.Automation }},
		{outboundmessage.KindTransactional, nil, func(p *Pruned) *int { return &p.Transactional }},
		{outboundmessage.KindConfirmation, nil, func(p *Pruned) *int { return &p.Confirmation }},
	}
}

// Prune works the Workspace's messages past the window, at most budget batches, and returns how
// many went. It is idempotent: a run cut short leaves frozen figures that the next one keeps.
func (u *UseCase) Prune(ctx context.Context, workspaceID int64, budget int) (Pruned, error) {
	var p Pruned
	if u.retention <= 0 {
		return p, nil
	}
	r := run{UseCase: u, s: u.client.Scoped(workspaceID), cutoff: u.now().Add(-u.retention), budget: budget}
	var err error
	if p.TestReceipts, err = r.testReceipts(ctx); err != nil {
		return p, fmt.Errorf("prune test send receipts: %w", err)
	}
	if p.Broadcast, err = r.broadcasts(ctx); err != nil {
		return p, fmt.Errorf("prune finished broadcasts: %w", err)
	}
	for _, k := range u.byKind() {
		if *k.into(&p), err = r.kind(ctx, k.kind, k.keep); err != nil {
			return p, fmt.Errorf("prune %s messages: %w", k.kind, err)
		}
	}
	p.More = r.exhausted
	return p, nil
}

// run is one Prune of one Workspace: its scope, its window and the batches it has left.
type run struct {
	*UseCase

	s      *ent.Scoped
	cutoff time.Time
	budget int
	// exhausted is set once the budget refused a batch: work may be left for the next run. A run
	// whose every kind found its work done before the budget ran out leaves it false.
	exhausted bool
}

// spend takes one batch from the budget, false once it is spent.
func (r *run) spend() bool {
	if r.budget <= 0 {
		r.exhausted = true
		return false
	}
	r.budget--
	return true
}

// broadcasts freezes and deletes the Workspace's finished Broadcasts not pruned yet.
func (r *run) broadcasts(ctx context.Context) (int, error) {
	finished, err := r.unchecked.Finished(ctx, r.s, r.cutoff)
	if err != nil {
		return 0, err
	}
	var total int
	for _, id := range finished {
		// A spent budget prunes nothing more: the next run freezes and prunes the rest.
		if r.budget <= 0 {
			r.exhausted = true
			break
		}
		n, err := r.broadcast(ctx, id)
		total += n
		if err != nil {
			return total, fmt.Errorf("broadcast %d: %w", id, err)
		}
	}
	return total, nil
}

// broadcast freezes one finished Broadcast's figures, deletes its recipients each with its
// messages, then the messages left, and marks it pruned once nothing is. A spent budget stops it
// before the mark: the next run deletes what is left, and only then marks it.
func (r *run) broadcast(ctx context.Context, id int64) (int, error) {
	if err := r.unchecked.Freeze(ctx, r.s, id); err != nil {
		return 0, err
	}
	// The recipients are taken a batch at a time and their batch ends the drain when it is short,
	// but what the Broadcast reports is the messages that went with them.
	var total int
	_, err := drain.Batches(r.batch, func() (int, error) {
		if !r.spend() {
			return 0, nil // a spent budget ends the drain as a short batch does
		}
		var ids []int64
		var deleted int
		err := r.bus.WithinAuditTx(ctx, r.s, func(ts *ent.Scoped) error {
			var err error
			if ids, err = r.unchecked.RecipientsOf(ctx, ts, id, r.batch); err != nil || len(ids) == 0 {
				return err
			}
			msgs, err := r.messages.TakeOfRecipients(ctx, ts, ids)
			if err != nil {
				return err
			}
			deleted = len(msgs)
			if err := r.markMachineOpens(ctx, ts, id, msgs); err != nil {
				return err
			}
			return r.unchecked.DeleteRecipients(ctx, ts, ids)
		})
		if err != nil {
			return 0, err
		}
		total += deleted
		return len(ids), nil
	})
	if err != nil || r.exhausted {
		return total, err
	}
	left, err := drain.Batches(r.batch, func() (int, error) {
		if !r.spend() {
			return 0, nil // a spent budget ends the drain as a short batch does
		}
		var n int
		err := r.bus.WithinAuditTx(ctx, r.s, func(ts *ent.Scoped) error {
			msgs, err := r.messages.TakeOfBroadcast(ctx, ts, id, r.batch)
			if err != nil {
				return err
			}
			n = len(msgs)
			return r.markMachineOpens(ctx, ts, id, msgs)
		})
		return n, err
	})
	total += left
	if err != nil || r.exhausted {
		return total, err
	}
	return total, r.unchecked.Pruned(ctx, r.s, id)
}

// kind deletes the Workspace's messages of the kind expired before the cutoff
// (outboundmessagesunchecked.Expired), a batch to a transaction; keep, when set, counts each batch
// in the transaction that deletes it.
func (r *run) kind(ctx context.Context, kind outboundmessage.Kind, keep func(context.Context, *ent.Scoped, []*ent.OutboundMessage) error) (int, error) {
	return drain.Batches(r.batch, func() (int, error) {
		if !r.spend() {
			return 0, nil // a spent budget ends the kind as a short batch does
		}
		var taken []*ent.OutboundMessage
		err := r.bus.WithinAuditTx(ctx, r.s, func(ts *ent.Scoped) error {
			var err error
			if taken, err = r.messages.TakeExpired(ctx, ts, outboundmessagesunchecked.TakeExpiredInput{Kind: kind, Cutoff: r.cutoff, Limit: r.batch}); err != nil || len(taken) == 0 || keep == nil {
				return err
			}
			return keep(ctx, ts, taken)
		})
		return len(taken), err
	})
}

// testReceipts uses the message retention window for the callback references Test sends leave.
// Each nonempty batch costs one slot, like a batch of Outbound messages.
func (r *run) testReceipts(ctx context.Context) (int, error) {
	total := 0
	for {
		ids, err := r.messages.ExpiredTestReceipts(ctx, r.s, r.cutoff, r.batch)
		if err != nil || len(ids) == 0 {
			return total, err
		}
		if !r.spend() {
			return total, nil
		}
		deleted, err := r.messages.DeleteTestReceipts(ctx, r.s, ids)
		if err != nil {
			return total, err
		}
		total += deleted
		if len(ids) < r.batch {
			return total, nil
		}
	}
}

// markMachineOpens copies the tracking of the Broadcast's messages deleted in ts onto their machine
// opens, so the machine count keeps its tracked cohort without the rows (ADR 0189).
func (r *run) markMachineOpens(ctx context.Context, ts *ent.Scoped, broadcastID int64, msgs []*ent.OutboundMessage) error {
	tracked, untracked := lo.FilterReject(msgs, func(msg *ent.OutboundMessage, _ int) bool { return outboundmessages.IsTracked(msg) })
	ids := func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID }
	if err := r.eventMarks.MarkBroadcastMachineOpens(ctx, ts, broadcastID, lo.Map(tracked, ids), event.PrunedMessageTrackingTracked); err != nil {
		return err
	}
	return r.eventMarks.MarkBroadcastMachineOpens(ctx, ts, broadcastID, lo.Map(untracked, ids), event.PrunedMessageTrackingUntracked)
}
