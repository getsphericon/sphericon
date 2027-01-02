package main

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures/conditioncorpus"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The shared corpus of Conditions runs on ClickHouse, in every variant of the Events and every way of
// reading the newest version, with a stale version of each Event loaded beside its newest one.
func TestCorpusOnClickHouse(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	admin, err := clickhouse.Open(&clickhouse.Options{Addr: []string{os.Getenv("CH_ADDR")}})
	require.NoError(t, err)
	require.NoError(t, admin.Exec(ctx, "DROP DATABASE IF EXISTS corpus SYNC"))
	require.NoError(t, admin.Exec(ctx, "CREATE DATABASE corpus"))
	ch, err := clickhouse.Open(&clickhouse.Options{Addr: []string{os.Getenv("CH_ADDR")}, Auth: clickhouse.Auth{Database: "corpus"}})
	require.NoError(t, err)
	require.NoError(t, createTables(ctx, ch))
	url := os.Getenv("SPHERICON_DATABASE_URL")
	pg, err := pgx.Connect(ctx, url)
	require.NoError(t, err)
	pool, err := db.OpenSQLDB(url, config.DBPool{MaxOpenConns: 2, ConnMaxLifetime: time.Hour})
	require.NoError(t, err)
	for name, src := range sources {
		_, st, err := load(ctx, pool, pg, ch, src, src.into, position{}, 10_000)
		require.NoError(t, err, name)
		t.Logf("%s: %d rows", name, st.rows)
	}
	// The version before: another Contact's, with a property every filter would read otherwise.
	require.NoError(t, ch.Exec(ctx, "INSERT INTO events_action_time SELECT * REPLACE (written_xid - 1 AS written_xid, contact_id + 1 AS contact_id, '{}' AS properties) FROM events_action_time"))
	require.NoError(t, ch.Exec(ctx, "INSERT INTO orders_id SELECT * REPLACE (written_xid - 1 AS written_xid, contact_id + 1 AS contact_id, '[]' AS lines) FROM orders_id"))
	var others []string
	for _, v := range eventVariants[1:] {
		others = append(others, v.name)
	}
	require.NoError(t, copyEvents(ctx, ch, first, others...))

	bus := testhelper.Module[*events.Bus](env)
	for _, v := range eventVariants {
		for _, read := range []string{final, argMax, limitBy} {
			t.Run(v.name+"/"+read, func(t *testing.T) {
				for _, c := range conditioncorpus.Cases() {
					t.Run(c.Name, func(t *testing.T) {
						s := scoped.New(env.DB, c.Workspace)
						source := &store{ch: ch, events: v.name, orders: "orders_id", movements: "movements_order", read: read}
						var matched, leftOut []int64
						err := bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
							m, err := condition.NewReadingSets(time.Now, source).WithSetsOf(ctx, ts, c.Condition)
							if err != nil {
								return err
							}
							matched, leftOut = conditioncorpus.Verdicts(t, m, ts, c)
							return nil
						})
						require.NoError(t, err)
						slices.Sort(matched)
						conditioncorpus.AssertVerdicts(t, c, matched, leftOut)
					})
				}
			})
		}
	}
}
