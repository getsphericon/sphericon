package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneSkippedEntriesArgs is the daily tick that deletes the skipped entries into Automations past
// the analytical Events' window (ADR 0019, ADR 0127).
type PruneSkippedEntriesArgs struct{}

func (PruneSkippedEntriesArgs) Kind() string { return "automation_skipped_entries_retention" }

// prune deletes the skipped entries older than the Event retention window the automations module
// holds. It is instance-wide, so it hands the module the raw ent client; a zero retention disables
// it.
func (PruneSkippedEntriesArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Automations.PruneSkippedEntries(ctx, d.Ent, drain.Size)
	return logPruned(ctx, "expired automation skipped entries pruned", deleted, err)
}
