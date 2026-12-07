package events

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// pruneBatches runs deleteBatch, which deletes at most batchSize rows, until a batch comes back short,
// and returns how many it removed. what names the rows in its errors.
func pruneBatches(ctx context.Context, what string, batchSize int, deleteBatch func(context.Context) (int, error)) (int64, error) {
	removed, err := drain.Batches(batchSize, func() (int, error) { return deleteBatch(ctx) })
	if err != nil {
		return int64(removed), fmt.Errorf("delete %s batch: %w", what, err)
	}
	return int64(removed), nil
}
