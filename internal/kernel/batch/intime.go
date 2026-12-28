package batch

import (
	"context"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Reserve is what a batch a client waits for keeps of its request's time: to answer, and to record
// what it did.
const Reserve = 5 * time.Second

// ErrNotProcessed is what became of an item InTime did not get to: the client sends it again.
var ErrNotProcessed = validation.Unavailable("batch: the item was not processed in time", i18n.ErrorsNotProcessed).
	Coded(validation.CodeNotProcessed)

// Deadline is ctx for the items of a batch a client waits for: it ends Reserve before ctx does. A
// ctx with no deadline is left as it is.
func Deadline(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, deadline.Add(-Reserve))
}

// InTime is Each for the items that can be done while ctx lasts (Deadline): once it ends, no item
// is started, and one it cut off is ErrNotProcessed, as each item left is. A refusal stands, since
// the same item would be refused again.
func InTime[I, T any](ctx context.Context, items []I, do func(context.Context, I) (T, error)) Result[T] {
	left := 0
	result := Each(items, func(item I) (T, error) {
		var value T
		err := ctx.Err()
		if err == nil {
			value, err = do(ctx, item)
		}
		if err != nil && ctx.Err() != nil && !validation.IsRefusal(err) {
			left++
			var none T
			return none, ErrNotProcessed
		}
		return value, err
	})
	if left > 0 {
		slog.WarnContext(ctx, "batch ran out of time", "items", len(items), "not_processed", left)
	}
	return result
}
