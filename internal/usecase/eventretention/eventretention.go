// Package eventretention is the use case of Event retention (ADR 0019): once a day it deletes the
// analytical Events older than the window and what is kept for the same window, each through its
// owner: the Events and the receipts of external facts (events, ADR 0114), the Rule Firings
// (rules) and the tombstones of the withdrawn Outbound messages message retention deleted
// (outboundmessagesunchecked, ADR 0120). A tombstone outlives its message so that a click Event
// naming it credits no Order, so it goes only after the Events of its age: a run stops at the
// first error, and the next one starts over. Evidentiary Events are never deleted by age. It spans
// every Workspace, so it takes the raw client.
package eventretention

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Batch bounds the rows one DELETE removes, so a large backlog never holds a long lock.
const Batch = 2000

// UseCase is Event retention over the raw client.
type UseCase struct {
	client    *ent.Client
	rules     *rules.Module
	messages  *outboundmessagesunchecked.Module
	retention time.Duration
	batch     int
	now       func() time.Time
}

// New returns Event retention deleting what is older than retention (0 disables it), batch rows to
// a statement (Batch), by the Instance clock now; firings, the Rules module, prunes its Firings by
// the same window.
func New(client *ent.Client, firings *rules.Module, retention time.Duration, batch int, now func() time.Time) *UseCase {
	return &UseCase{client: client, rules: firings, messages: outboundmessagesunchecked.New(), retention: retention, batch: batch, now: now}
}

// Pruned is how many rows a run deleted, by kind.
type Pruned struct {
	Events, Receipts, Firings, Tombstones int64
}

// Prune deletes what is past the window. It is idempotent: a rerun finds nothing left to delete.
func (u *UseCase) Prune(ctx context.Context) (Pruned, error) {
	var p Pruned
	if u.retention <= 0 {
		return p, nil
	}
	now := u.now()
	var err error
	if p.Events, err = events.PruneEvents(ctx, u.client, u.retention, u.batch, now); err != nil {
		return p, err
	}
	if p.Receipts, err = events.PruneReceipts(ctx, u.client, u.retention, u.batch, now); err != nil {
		return p, err
	}
	if p.Firings, err = u.rules.PruneFirings(ctx, u.client, u.retention, u.batch); err != nil {
		return p, err
	}
	// Last, by the cutoff the Events were pruned by: every Event that names a tombstone's message was
	// stored before the tombstone.
	in := outboundmessagesunchecked.TombstonePrune{Before: now.Add(-u.retention), Batch: u.batch}
	if p.Tombstones, err = u.messages.PruneTombstones(ctx, u.client, in); err != nil {
		return p, err
	}
	return p, nil
}
