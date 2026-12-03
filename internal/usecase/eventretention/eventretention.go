// Package eventretention is the use case of Event retention (ADR 0019): it deletes the analytical
// Events older than the window and what is kept for the same window, each through its owner: the
// Events and the receipts of external facts (events, ADR 0114), the Rule Firings (rules, ADR 0054)
// and the tombstones of the withdrawn Outbound messages message retention deleted
// (outboundmessagesunchecked, ADR 0120). A tombstone outlives its message so that a click Event
// naming it credits no Order, so it goes only after the Events of its age: a run stops at the first
// error, and the next one starts over. Evidentiary Events are never deleted by age. The use case
// owns the window they share. It spans every Workspace, so it takes the raw client.
package eventretention

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// UseCase is Event retention over the raw client.
type UseCase struct {
	client    *ent.Client
	firings   *rules.Module
	messages  *outboundmessagesunchecked.Module
	retention time.Duration
	now       func() time.Time
}

// New returns the use case deleting what is older than retention (0 disables it), by the Instance
// clock now; firings, the Rules module, prunes its Firings by the same window.
func New(client *ent.Client, firings *rules.Module, retention time.Duration, now func() time.Time) *UseCase {
	return &UseCase{client: client, firings: firings, messages: outboundmessagesunchecked.New(), retention: retention, now: now}
}

// Pruned is how many rows a run deleted: the Events, the receipts, the Firings and the withdrawal
// tombstones. A step that failed, and every step after it, count nothing.
type Pruned struct {
	Events, Receipts, Firings, Tombstones int64
}

// Prune deletes the expired Events, then their receipts, then the Rule Firings, then the withdrawal
// tombstones, each in batches of drain.Size, and stops at the first step that fails, with what the
// steps before it deleted.
func (u *UseCase) Prune(ctx context.Context) (Pruned, error) {
	var pruned Pruned
	now := u.now()
	expired, err := events.PruneEvents(ctx, u.client, u.retention, drain.Size, now)
	if err != nil {
		return pruned, err
	}
	pruned.Events = expired
	receipts, err := events.PruneReceipts(ctx, u.client, u.retention, drain.Size, now)
	if err != nil {
		return pruned, err
	}
	pruned.Receipts = receipts
	firings, err := u.firings.PruneFirings(ctx, u.client, u.retention, drain.Size)
	if err != nil {
		return pruned, err
	}
	pruned.Firings = firings
	// Last, by the cutoff the Events were pruned by: every Event that names a tombstone's message
	// was stored before the tombstone. A zero retention keeps them, as it keeps the Events.
	if u.retention <= 0 {
		return pruned, nil
	}
	in := outboundmessagesunchecked.TombstonePrune{Before: now.Add(-u.retention), Batch: drain.Size}
	tombstones, err := u.messages.PruneTombstones(ctx, u.client, in)
	if err != nil {
		return pruned, err
	}
	pruned.Tombstones = tombstones
	return pruned, nil
}
