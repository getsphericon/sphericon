// Package eventretention is the use case of Event retention (ADR 0019): it deletes the analytical
// Events older than the window, the receipts of external facts (ADR 0114) and the Rule Firings
// (ADR 0054) kept for the same window. Evidentiary Events are never deleted by age. The Events and
// their receipts are the bus's, the Firings the Rules'; the use case owns the window they share.
// It spans every Workspace, so it takes the raw client.
package eventretention

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// UseCase is Event retention over the raw client.
type UseCase struct {
	client    *ent.Client
	firings   *rules.Module
	retention time.Duration
	now       func() time.Time
}

// New returns the use case deleting what is older than retention (0 disables it), by the Instance
// clock now; firings, the Rules module, prunes its Firings by the same window.
func New(client *ent.Client, firings *rules.Module, retention time.Duration, now func() time.Time) *UseCase {
	return &UseCase{client: client, firings: firings, retention: retention, now: now}
}

// Pruned is how many rows a run deleted: the Events, the receipts and the Firings. A step that
// failed, and every step after it, count nothing.
type Pruned struct {
	Events, Receipts, Firings int64
}

// Prune deletes the expired Events, then their receipts, then the Rule Firings, each in batches of
// drain.Size, and stops at the first step that fails, with what the steps before it deleted.
func (u *UseCase) Prune(ctx context.Context) (Pruned, error) {
	var pruned Pruned
	expired, err := events.PruneEvents(ctx, u.client, u.retention, drain.Size, u.now())
	if err != nil {
		return pruned, err
	}
	pruned.Events = expired
	receipts, err := events.PruneReceipts(ctx, u.client, u.retention, drain.Size, u.now())
	if err != nil {
		return pruned, err
	}
	pruned.Receipts = receipts
	firings, err := u.firings.PruneFirings(ctx, u.client, u.retention, drain.Size)
	if err != nil {
		return pruned, err
	}
	pruned.Firings = firings
	return pruned, nil
}
