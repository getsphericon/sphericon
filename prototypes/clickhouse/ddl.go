package main

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// eventColumns is the copy of an Event: what a Condition or a report reads. 0 and the empty text stand for no value, so
// that no column is Nullable (argMax skips a NULL, so it would answer with the Contact an Event had before).
const eventColumns = `
	workspace_id Int64 CODEC(Delta, ZSTD(1)),
	id Int64 CODEC(Delta, ZSTD(1)),
	written_xid UInt64 CODEC(Delta, ZSTD(1)),
	action LowCardinality(String),
	occurred_at DateTime64(6, 'UTC') CODEC(Delta, ZSTD(1)),
	contact_id Int64 DEFAULT 0 CODEC(ZSTD(1)),
	visitor_id String CODEC(ZSTD(1)),
	source_id String CODEC(ZSTD(1)),
	machine Bool,
	captured Bool,
	broadcast_id Int64 DEFAULT 0 CODEC(ZSTD(1)),
	automation_id Int64 DEFAULT 0 CODEC(ZSTD(1)),
	url String CODEC(ZSTD(1)),
	properties %s CODEC(ZSTD(1))`

// eventVariants are the tables of the Events compared. Each replaces a row by its written_xid.
var eventVariants = []struct{ name, properties, partition, order string }{
	{"events_action_time", "String", "", "(workspace_id, action, occurred_at, id)"},
	{"events_action_id", "String", "", "(workspace_id, action, id)"},
	{"events_time", "String", "", "(workspace_id, occurred_at, id)"},
	{"events_id", "String", "", "(workspace_id, id)"},
	{"events_action_time_month", "String", "toYYYYMM(occurred_at)", "(workspace_id, action, occurred_at, id)"},
	{"events_action_time_json", "JSON(max_dynamic_paths = 256)", "", "(workspace_id, action, occurred_at, id)"},
}

// first is the variant the app's rows are loaded into through the client library; the others are copied from it.
const first = "events_action_time"

func createTables(ctx context.Context, ch driver.Conn) error {
	table := func(name, columns, partition, order string) string {
		if partition != "" {
			partition = " PARTITION BY " + partition
		}
		return fmt.Sprintf("CREATE TABLE %s (%s) ENGINE = ReplacingMergeTree(written_xid)%s ORDER BY %s", name, columns, partition, order)
	}
	var ddl []string
	for _, v := range eventVariants {
		ddl = append(ddl, table(v.name, fmt.Sprintf(eventColumns, v.properties), v.partition, v.order))
	}
	ddl = append(ddl, fmt.Sprintf("CREATE TABLE events_stage (%s) ENGINE = MergeTree ORDER BY (written_xid, id)", fmt.Sprintf(eventColumns, "String")))
	orders := `
	workspace_id Int64, id Int64, written_xid UInt64, contact_id Int64 DEFAULT 0, currency LowCardinality(String),
	lines String CODEC(ZSTD(1)), broadcast_id Int64 DEFAULT 0, automation_id Int64 DEFAULT 0, credited_channel LowCardinality(String),
	credited_message_id Int64 DEFAULT 0`
	movements := `
	workspace_id Int64, id Int64, written_xid UInt64, order_id Int64, kind LowCardinality(String), currency LowCardinality(String),
	change Decimal(38, 9), occurred_at DateTime64(6, 'UTC')`
	messages := `
	workspace_id Int64, id Int64, written_xid UInt64, kind LowCardinality(String), channel LowCardinality(String), contact_id Int64 DEFAULT 0,
	delivery_state LowCardinality(String), claimed_at DateTime64(6, 'UTC'), sent_at DateTime64(6, 'UTC'), delivered_at DateTime64(6, 'UTC'),
	bounced_at DateTime64(6, 'UTC'), complained_at DateTime64(6, 'UTC'), opened_at DateTime64(6, 'UTC'), clicked_at DateTime64(6, 'UTC'),
	tracked Bool, tracking_withdrawn_at DateTime64(6, 'UTC'), broadcast_id Int64 DEFAULT 0, automation_id Int64 DEFAULT 0`
	ddl = append(ddl,
		table("orders_id", orders, "", "(workspace_id, id)"),
		table("movements_order", movements, "", "(workspace_id, order_id, id)"),
		table("movements_time", movements, "", "(workspace_id, occurred_at, id)"),
		table("messages_id", messages, "", "(workspace_id, id)"),
		table("messages_claimed", messages, "", "(workspace_id, claimed_at, id)"),
		table("messages_kind_claimed", messages, "", "(workspace_id, kind, claimed_at, id)"),
	)
	for _, q := range ddl {
		if err := ch.Exec(ctx, q); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}
