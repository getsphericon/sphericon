package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// measureCopy measures the ways a set of n ids reaches Postgres and is counted against the Contacts there, on
// the driver's own connection: the app's temporary table filled from one array, the same with its index-only
// scan of the Contacts, COPY, and the array given to the query itself.
func measureCopy(ctx context.Context) error {
	pg, err := connectLoader(ctx)
	if err != nil {
		return err
	}
	for _, n := range []int{1_000, 100_000, 880_000} {
		ids := make([]int64, n)
		for i := range ids {
			ids[i] = (int64(i)*387421)%1_000_000 + 1
		}
		ways := []struct {
			name string
			fill func(tx pgx.Tx) error
			from string
		}{
			{"temp, unnest", func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, "INSERT INTO s SELECT unnest($1::bigint[])", ids)
				return err
			}, "SELECT id FROM s"},
			{"temp, COPY", func(tx pgx.Tx) error {
				_, err := tx.CopyFrom(ctx, pgx.Identifier{"s"}, []string{"id"}, pgx.CopyFromSlice(len(ids), func(i int) ([]any, error) { return []any{ids[i]}, nil }))
				return err
			}, "SELECT id FROM s"},
			{"array argument", nil, "SELECT unnest($1::bigint[])"},
		}
		for _, w := range ways {
			for _, not := range []bool{false, true} {
				waitQuiet()
				var fill, count []time.Duration
				var got int
				for i := range *runs + 1 {
					tx, err := pg.Begin(ctx)
					if err != nil {
						return err
					}
					if _, err := tx.Exec(ctx, "SET LOCAL plan_cache_mode = force_custom_plan"); err != nil {
						return err
					}
					start := time.Now()
					var args []any
					if w.fill == nil {
						args = []any{ids}
					} else {
						if _, err := tx.Exec(ctx, "CREATE TEMPORARY TABLE s (id bigint NOT NULL) ON COMMIT DROP"); err != nil {
							return err
						}
						if err := w.fill(tx); err != nil {
							return err
						}
						if _, err := tx.Exec(ctx, "ANALYZE s"); err != nil {
							return err
						}
					}
					filled := time.Now()
					where := "id IN (" + w.from + ")"
					if not {
						where = "NOT EXISTS (SELECT 1 FROM (" + w.from + ") AS x(id) WHERE x.id = contacts.id)"
					}
					if err := tx.QueryRow(ctx, "SELECT count(*) FROM contacts WHERE workspace_id = 1 AND "+where, args...).Scan(&got); err != nil {
						return err
					}
					if i > 0 {
						fill, count = append(fill, filled.Sub(start)), append(count, time.Since(filled))
					}
					if err := tx.Rollback(ctx); err != nil {
						return err
					}
				}
				f, c := summarize(fill), summarize(count)
				fmt.Printf("%7d ids  %-16s not=%-5v  fill %6.0f ms (%.0f–%.0f)  count %6.0f ms (%.0f–%.0f)  = %d\n", n, w.name, not, f.Median, f.Min, f.Max, c.Median, c.Min, c.Max, got)
				record(map[string]any{"kind": "copy", "ids": n, "way": w.name, "not": not, "fill": f, "count": c})
			}
		}
	}
	return nil
}
