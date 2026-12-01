package jobs

import (
	"context"
	"log/slog"
	"time"
)

// workspaceErasureInterval is how often the erasure job looks for Workspaces whose
// deletion window has passed; the window is 30 days, so hourly is ample.
const workspaceErasureInterval = time.Hour

// EraseWorkspacesArgs is the periodic tick that erases Workspaces whose deletion
// window has passed (ADR 0043).
type EraseWorkspacesArgs struct{}

func (EraseWorkspacesArgs) Kind() string { return "workspace_erasure" }

// prune triggers the Workspace deletion use case's erase of the Workspaces whose deletion window
// has passed by its clock, and logs those it erased even when it fails.
func (EraseWorkspacesArgs) prune(ctx context.Context, d Deps) error {
	n, err := d.Deletion.EraseDue(ctx)
	if n > 0 {
		slog.InfoContext(ctx, "workspaces erased", "count", n)
	}
	return err
}
