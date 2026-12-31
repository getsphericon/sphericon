package jobextension

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/riverqueue/river"
)

// insertChunk bounds a single InsertMany so a very large fan-out is queued in pieces rather than
// one huge statement.
const insertChunk = 1000

// InsertMany queues params through rc, insertChunk at a time. River refuses an empty InsertMany,
// so no params queue nothing.
func InsertMany(ctx context.Context, rc *river.Client[*sql.Tx], params []river.InsertManyParams) error {
	for chunk := range slices.Chunk(params, insertChunk) {
		if _, err := rc.InsertMany(ctx, chunk); err != nil {
			return err
		}
	}
	return nil
}

// QueueEach fans a job out into one job per row, args(row) each, through the river client of the
// job it runs in: the shape of every periodic tick that queues a check per due row or a job per
// Workspace (ADR 0144), so each gets its own isolation and retry. No rows queue nothing and need no
// river client.
func QueueEach[T any](ctx context.Context, rows []T, args func(T) river.JobArgs) error {
	if len(rows) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(rows))
	for i, row := range rows {
		params[i] = river.InsertManyParams{Args: args(row)}
	}
	return InsertMany(ctx, river.ClientFromContext[*sql.Tx](ctx), params)
}

// QueueSpread is QueueEach with the jobs spread evenly over the time over, from now on, so that a sweep that finds
// many rows due does not call their services at one moment.
func QueueSpread[T any](ctx context.Context, rows []T, now time.Time, over time.Duration, args func(T) river.JobArgs) error {
	if len(rows) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(rows))
	for i, row := range rows {
		params[i] = river.InsertManyParams{Args: args(row)}
		if i > 0 {
			params[i].InsertOpts = &river.InsertOpts{ScheduledAt: now.Add(over * time.Duration(i) / time.Duration(len(rows)))}
		}
	}
	return InsertMany(ctx, river.ClientFromContext[*sql.Tx](ctx), params)
}

// QueueDue reads the rows due and queues one job for each (QueueEach).
func QueueDue[T any](ctx context.Context, due func(context.Context) ([]T, error), args func(T) river.JobArgs) error {
	rows, err := due(ctx)
	if err != nil {
		return err
	}
	return QueueEach(ctx, rows, args)
}
