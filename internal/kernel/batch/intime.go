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

// RecordTimeout is what a record made whatever became of the request's context may take: the
// Audit entry of a Contacts batch, the Live Events attempts of a tracking request. Twice it fits
// in Reserve with time left to answer.
const RecordTimeout = 2 * time.Second

// requestDeadline is the context key of the deadline Deadline took Reserve from.
type requestDeadline struct{}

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
	return context.WithDeadline(context.WithValue(ctx, requestDeadline{}, deadline), deadline.Add(-Reserve))
}

// Commit is the context the transaction of an item begins with, under which database/sql runs its
// COMMIT: ctx's values, ending when the request's time does and not when the items' does. A COMMIT
// cut off may or may not have written, and an item answered ErrNotProcessed after one that did
// would be written twice. The statements of the transaction still run under ctx. A ctx that is not
// of Deadline is left as it is.
func Commit(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Value(requestDeadline{}).(time.Time)
	if !ok {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(context.WithoutCancel(ctx), deadline)
}

// CutOff reports whether err of an item is what the end of ctx, the time of the items, made of it.
// A refusal is not: the same item would be refused again.
func CutOff(ctx context.Context, err error) bool {
	return err != nil && ctx.Err() != nil && !validation.IsRefusal(err)
}

// OutOfTime is ErrNotProcessed for what stops at the first item the end of ctx, the time of the
// items, left undone, where InTime goes on to answer each; it logs that the time ran out, as InTime
// does.
func OutOfTime(ctx context.Context) error {
	slog.WarnContext(ctx, "batch ran out of time")
	return ErrNotProcessed
}

// InTime is Each for the items that can be done while ctx lasts (Deadline): once it ends, no item
// is started, and one it cut off (CutOff) is ErrNotProcessed, as each item left is.
func InTime[I, T any](ctx context.Context, items []I, do func(context.Context, I) (T, error)) Result[T] {
	left := 0
	result := Each(items, func(item I) (T, error) {
		var value T
		err := ctx.Err()
		if err == nil {
			value, err = do(ctx, item)
		}
		if CutOff(ctx, err) {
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
