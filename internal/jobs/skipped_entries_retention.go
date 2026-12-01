package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneSkippedEntriesArgs is the daily tick that deletes the skipped entries into Automations past
// the analytical Events' window (ADR 0019, ADR 0127).
type PruneSkippedEntriesArgs struct{}

func (PruneSkippedEntriesArgs) Kind() string { return "automation_skipped_entries_retention" }

// PruneSkippedEntriesWorker deletes the skipped entries older than the Event retention window the
// module holds. It is instance-wide, so it holds the raw ent client; a zero retention disables it.
type PruneSkippedEntriesWorker struct {
	river.WorkerDefaults[PruneSkippedEntriesArgs]

	automations *automations.Module
	ent         *ent.Client
}

// NewPruneSkippedEntriesWorker builds the prune of the skipped entries into the Automations of the
// module, older than its Event retention (0 disables it).
func NewPruneSkippedEntriesWorker(module *automations.Module, client *ent.Client) *PruneSkippedEntriesWorker {
	return &PruneSkippedEntriesWorker{automations: module, ent: client}
}

func (w *PruneSkippedEntriesWorker) Work(ctx context.Context, _ *river.Job[PruneSkippedEntriesArgs]) error {
	deleted, err := w.automations.PruneSkippedEntries(ctx, w.ent, drain.Size)
	return logPruned(ctx, "expired automation skipped entries pruned", deleted, err)
}
