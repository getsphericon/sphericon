package jobs

import (
	"context"
)

// capturedMessagesBatch bounds the rows one DELETE removes so a large backlog never holds a
// long lock.
const capturedMessagesBatch = 500

// PruneCapturedMessagesArgs is the daily tick that deletes Captured messages past the Test
// inbox's retention window (ADR 0058).
type PruneCapturedMessagesArgs struct{}

func (PruneCapturedMessagesArgs) Kind() string { return "captured_messages_prune" }

// prune deletes the Captured messages of every Workspace older than the retention window; the
// capturedmessages module does the deleting, Instance-wide, by its clock. A zero retention
// disables it.
func (PruneCapturedMessagesArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.CapturedMessages.Purge(ctx, d.Unscoped, d.Retention.CapturedMessages, capturedMessagesBatch)
	return logPruned(ctx, "expired captured messages pruned", deleted, err)
}
