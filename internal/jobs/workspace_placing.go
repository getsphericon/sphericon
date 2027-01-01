package jobs

import (
	"context"
	"time"
)

// placingInterval is how often the Workspaces with no Organization are looked for: one the release
// before this one makes while an Upgrade rolls out is placed within this long (ADR 0368).
const placingInterval = time.Minute

// PlaceWorkspacesArgs is the periodic tick that gives an Organization to every Workspace that has
// none (ADR 0411). Every start does the same before it serves.
type PlaceWorkspacesArgs struct{}

func (PlaceWorkspacesArgs) Kind() string { return "workspace_place" }

func (PlaceWorkspacesArgs) run(ctx context.Context, d *Deps) error {
	return d.Organizations.PlaceWorkspaces(ctx)
}
