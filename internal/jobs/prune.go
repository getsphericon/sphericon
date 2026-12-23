package jobs

import (
	"context"
	"log/slog"
)

// logPruned is the end of a prune job: its error, or else what it pruned, logged when it pruned
// any rows.
func logPruned[N int | int64](ctx context.Context, msg string, deleted N, err error) error {
	if err != nil {
		return err
	}
	if deleted > 0 {
		slog.InfoContext(ctx, msg, "deleted", deleted)
	}
	return nil
}
