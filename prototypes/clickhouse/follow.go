package main

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// The Events that get another Contact after the first load: 800k anonymous ones an Identify links, and 200k
// a Merge moves, 5,000 in a transaction.
const changeEvents = `
UPDATE events SET contact_id = gen.contact_of(gen.u(id, 12)), updated_at = now(), written_xid = pg_current_xact_id()
WHERE id IN (SELECT id FROM change WHERE n = $1)`

const changes = `
CREATE TEMP TABLE change AS SELECT id, (row_number() OVER (ORDER BY hashint8extended(id, 7)) - 1) / 5000 AS n FROM (
	(SELECT id FROM events WHERE contact_id IS NULL ORDER BY hashint8extended(id, 5) LIMIT 800000)
	UNION ALL
	(SELECT id FROM events WHERE contact_id IS NOT NULL AND id % 90 = 11 LIMIT 200000)) x;
CREATE INDEX ON change (n);
ANALYZE change`

// follow changes the Events in Postgres in 200 transactions and loads them in 40 passes, as the job that
// follows the changes does, into every variant.
func follow(ctx context.Context, ch driver.Conn) error {
	in, err := newInstance(nil)
	if err != nil {
		return err
	}
	defer in.close()
	pg, err := connectLoader(ctx)
	if err != nil {
		return err
	}
	var from position
	if err := pg.QueryRow(ctx, "SELECT max(written_xid)::text::bigint FROM events").Scan(&from.xid); err != nil {
		return err
	}
	from.id = 1 << 62
	if _, err := pg.Exec(ctx, changes); err != nil {
		return err
	}
	var passes []time.Duration
	total := 0
	for n := range 200 {
		tag, err := pg.Exec(ctx, changeEvents, n)
		if err != nil {
			return err
		}
		total += int(tag.RowsAffected())
		if n%5 != 4 {
			continue
		}
		if err := ch.Exec(ctx, "TRUNCATE TABLE events_stage"); err != nil {
			return err
		}
		to, st, err := load(ctx, in.db, pg, ch, sources["events"], "events_stage", from, *batch)
		if err != nil {
			return err
		}
		from = to
		passes = append(passes, st.elapsed)
		for _, v := range eventVariants {
			if err := copyEvents(ctx, ch, "events_stage", v.name); err != nil {
				return err
			}
		}
	}
	m := summarize(passes)
	fmt.Printf("%d Events changed; a pass of 25,000 took %.0f ms (%.0f–%.0f)\n", total, m.Median, m.Min, m.Max)
	return nil
}
