package jobs

import "context"

// PruneSyncRunsArgs is the daily tick that deletes the Sync runs that finished more than 30 days
// ago (ADR 0350).
type PruneSyncRunsArgs struct{}

func (PruneSyncRunsArgs) Kind() string { return "connection_sync_runs_prune" }

func (PruneSyncRunsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Connections.PruneSyncRuns(ctx, d.Unscoped)
	return logPruned(ctx, "finished Sync runs pruned", deleted, err)
}
