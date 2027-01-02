package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// A loader reads one table of Postgres by (written_xid, id) below the safe horizon, as the app's job would,
// and appends each batch to ClickHouse.
type source struct {
	table, into, query string
	columns            int
}

// never is the epoch, which stands for a moment that has not come.
func at(column string) string { return "coalesce(" + column + ", 'epoch'::timestamptz)" }

var sources = map[string]source{
	"events": {table: "events", into: first, query: `SELECT workspace_id, id, written_xid::text::bigint, action, occurred_at, coalesce(contact_id, 0), coalesce(visitor_id, ''),
		coalesce(source_id, ''), machine, captured, coalesce(broadcast_id, 0), coalesce(automation_id, 0), coalesce(url, ''), coalesce(properties, '{}')::text FROM events`},
	"orders": {table: "orders", into: "orders_id", query: `SELECT workspace_id, id, written_xid::text::bigint, coalesce(contact_id, 0), currency, coalesce(lines, '[]')::text,
		coalesce(broadcast_id, 0), coalesce(automation_id, 0), coalesce(credited_channel, ''), coalesce(credited_message_id, 0) FROM orders`},
	"movements": {table: "order_movements", into: "movements_order", query: `SELECT workspace_id, id, written_xid::text::bigint, order_id, kind, currency, change::text, occurred_at FROM order_movements`},
	// Outbound messages have no written_xid yet (#4610): xmin stands for it.
	"messages": {table: "outbound_messages", into: "messages_id", query: `SELECT workspace_id, id, xmin::text::bigint, kind, channel, coalesce(contact_id, 0), delivery_state, claimed_at, ` +
		at("sent_at") + ", " + at("delivered_at") + ", " + at("bounced_at") + ", " + at("complained_at") + ", " + at("opened_at") + ", " + at("clicked_at") + ", tracked, " + at("tracking_withdrawn_at") +
		`, coalesce(broadcast_id, 0), coalesce(automation_id, 0) FROM outbound_messages`},
}

// connectLoader opens the connection a load reads on.
func connectLoader(ctx context.Context) (*pgx.Conn, error) {
	return pgx.Connect(ctx, os.Getenv("SPHERICON_DATABASE_URL"))
}

// position is where a load stands: everything up to (xid, id) is in ClickHouse.
type position struct{ xid, id int64 }

type loadStats struct {
	rows, batches         int
	read, insert, elapsed time.Duration
}

// load appends the rows of src after from, batch rows at a time, and returns where it stands.
func load(ctx context.Context, db *sql.DB, pg *pgx.Conn, ch driver.Conn, src source, into string, from position, batch int) (position, loadStats, error) {
	var st loadStats
	start := time.Now()
	horizon, err := postgres.SafeHorizon(ctx, db)
	if err != nil {
		return from, st, err
	}
	byXID := src.table != "outbound_messages"
	for {
		readAt := time.Now()
		var rows pgx.Rows
		if byXID {
			// ORDER BY names the table: a bare written_xid is the output column, the stamp as a bigint, which
			// no index has, and each batch then sorts the whole table (9 s in place of 0.5 s).
			rows, err = pg.Query(ctx, src.query+fmt.Sprintf(" WHERE written_xid < $1::text::xid8 AND (written_xid, id) > ($2::text::xid8, $3) ORDER BY %[1]s.written_xid, %[1]s.id LIMIT $4", src.table),
				fmt.Sprint(horizon), fmt.Sprint(from.xid), from.id, batch)
		} else {
			rows, err = pg.Query(ctx, src.query+" WHERE id > $1 ORDER BY id LIMIT $2", from.id, batch)
		}
		if err != nil {
			return from, st, err
		}
		out, err := ch.PrepareBatch(ctx, "INSERT INTO "+into)
		if err != nil {
			return from, st, err
		}
		n := 0
		for rows.Next() {
			v, err := rows.Values()
			if err != nil {
				return from, st, err
			}
			from = position{xid: v[2].(int64), id: v[1].(int64)}
			v[2] = uint64(from.xid)
			if src.table == "order_movements" {
				if v[6], err = decimal.NewFromString(v[6].(string)); err != nil {
					return from, st, err
				}
			}
			if err := out.Append(v...); err != nil {
				return from, st, err
			}
			n++
		}
		if err := rows.Err(); err != nil {
			return from, st, err
		}
		st.read += time.Since(readAt)
		if n == 0 {
			_ = out.Abort()
			break
		}
		insertAt := time.Now()
		if err := out.Send(); err != nil {
			return from, st, err
		}
		st.insert += time.Since(insertAt)
		st.rows += n
		st.batches++
		if n < batch {
			break
		}
	}
	st.elapsed = time.Since(start)
	return from, st, nil
}

// columnsOf are the names of the event columns, in their order.
func eventColumnNames() string {
	var names []string
	for line := range strings.SplitSeq(strings.TrimSpace(eventColumns), "\n") {
		names = append(names, strings.Fields(line)[0])
	}
	return strings.Join(names, ", ")
}

// copyEvents appends the rows of table to the other variants in the order they were written.
func copyEvents(ctx context.Context, ch driver.Conn, table string, into ...string) error {
	for _, v := range into {
		start := time.Now()
		ctx := clickhouse.Context(ctx, clickhouse.WithSettings(clickhouse.Settings{
			"max_threads": 4, "max_insert_threads": 1, "input_format_try_infer_dates": 0, "input_format_try_infer_datetimes": 0,
			"max_partitions_per_insert_block": 1000, "max_bytes_before_external_sort": 2_000_000_000,
		}))
		if err := ch.Exec(ctx, fmt.Sprintf("INSERT INTO %s SELECT %s FROM %s ORDER BY written_xid, id", v, eventColumnNames(), table)); err != nil {
			return fmt.Errorf("%s: %w", v, err)
		}
		if table == first {
			fmt.Printf("%-28s copied in %s\n", v, time.Since(start).Round(time.Millisecond))
		}
	}
	return nil
}
