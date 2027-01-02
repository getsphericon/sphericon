package jobs

import (
	"context"
)

// PruneStartTokensArgs is the daily tick that deletes the Start tokens that lapsed or were used
// (ADR 0254).
type PruneStartTokensArgs struct{}

func (PruneStartTokensArgs) Kind() string { return "start_tokens_prune" }

// run deletes the lapsed and used Start tokens of every Workspace, lapsed by the clock of the
// Chats.
func (PruneStartTokensArgs) run(ctx context.Context, d *Deps) error {
	deleted, err := d.Chats.PruneStartTokens(ctx, d.Unscoped)
	return logPruned(ctx, "lapsed and used start tokens pruned", deleted, err)
}
