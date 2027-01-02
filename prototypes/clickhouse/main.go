// Command clickhouse is a throwaway prototype (#4619): it measures ClickHouse against Postgres under the
// app's own Conditions and reports. It is never merged.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// now is the moment the data ends at: the Instance clock of everything measured.
func now() time.Time { return time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC) }

// instance is the app's own modules over the database, with the Event sets of sets (nil: the core's).
type instance struct {
	segments *segments.Module
	reports  *analyticsreport.UseCase
	bus      *events.Bus
	scope    *scoped.Scoped
	db       *sql.DB
	close    func()
}

func newInstance(sets *store) (*instance, error) {
	cfg, err := config.Load(config.EnvDevelopment)
	if err != nil {
		return nil, err
	}
	c := app.Container(cfg)
	do.OverrideValue(c, app.Clock(now))
	if sets != nil {
		do.OverrideValue(c, app.EditionParts{EventSets: sets})
		events.SnapshotWrites, condition.ByArray, condition.NotIn = true, *copyBy == "array", *copyBy == "notin"
	}
	client := do.MustInvoke[*ent.Client](c)
	return &instance{
		segments: do.MustInvoke[*segments.Module](c), reports: do.MustInvoke[*analyticsreport.UseCase](c), bus: do.MustInvoke[*events.Bus](c),
		scope: scoped.New(client, 1), db: do.MustInvoke[app.Database](c).DB, close: func() { c.Shutdown() },
	}, nil
}

func openClickHouse(ctx context.Context) (driver.Conn, error) {
	ch, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{os.Getenv("CH_ADDR")}, Compression: &clickhouse.Compression{Method: clickhouse.CompressionLZ4}, ReadTimeout: 10 * time.Minute, MaxOpenConns: 4,
	})
	if err != nil {
		return nil, err
	}
	return ch, ch.Ping(ctx)
}

var (
	eventsTable    = flag.String("events", first, "the table of the Events")
	ordersTable    = flag.String("orders", "orders_id", "the table of the Orders")
	movementsTable = flag.String("movements", "movements_order", "the table of the Movements")
	messagesTable  = flag.String("messages", "messages_id", "the table of the Outbound messages")
	read           = flag.String("read", final, "how the newest version is read: final, argmax, limitby, plain")
	set            = flag.String("set", "", "ClickHouse settings, a=1,b=2")
	only           = flag.String("only", "", "the cases whose name has one of these prefixes, comma-separated; a name with = after it is that case alone")
	runs           = flag.Int("runs", 7, "how many times each is measured, after one run that is not")
	batch          = flag.Int("batch", 100_000, "the rows of a batch")
	label          = flag.String("label", "", "the name of the run in the results")
	out            = flag.String("out", "", "the file the results are appended to, a JSON line each")
	quiet          = flag.Bool("quiet", true, "wait until the machine is idle before each case")
	copyBy         = flag.String("copy", "temp", "how the ids reach Postgres: temp (the app's temporary table), array (an argument of each query), notin (temp, with NOT IN)")
	full           = flag.Bool("full", false, "the whole preview of a Broadcast: the recipients on email and a sample of ten too")
	cold           = flag.Bool("cold", false, "measure the first run alone")
)

func newStore(ch driver.Conn) *store {
	// The condition cache remembers which granules a filter matched: a repeat of one query would measure it.
	settings := clickhouse.Settings{"use_query_condition_cache": 0}
	if *set != "" {
		for pair := range strings.SplitSeq(*set, ",") {
			k, v, _ := strings.Cut(pair, "=")
			if n, err := strconv.Atoi(v); err == nil {
				settings[k] = n
			} else {
				settings[k] = v
			}
		}
	}
	return &store{ch: ch, events: *eventsTable, orders: *ordersTable, movements: *movementsTable, messages: *messagesTable, read: *read, settings: settings}
}

func chosen(name string) bool {
	if *only == "" {
		return true
	}
	for p := range strings.SplitSeq(*only, ",") {
		if exact, ok := strings.CutSuffix(p, "="); ok && name == exact || !ok && strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func record(v any) {
	if *out == "" {
		return
	}
	f, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	if err := json.NewEncoder(f).Encode(v); err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("init | load | follow | check | sets | segments-pg | segments-ch | reports-pg | reports-ch | sql")
		os.Exit(2)
	}
	command := os.Args[1]
	if err := flag.CommandLine.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	if err := run(context.Background(), command); err != nil {
		fmt.Fprintln(os.Stderr, command+":", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, command string) error {
	ch, err := openClickHouse(ctx)
	if err != nil && command != "segments-pg" && command != "reports-pg" {
		return err
	}
	switch command {
	case "init":
		return createTables(ctx, ch)
	case "load":
		return loadAll(ctx, ch)
	case "follow":
		return follow(ctx, ch)
	case "copy":
		for _, v := range eventVariants {
			if v.name == first || !chosen(v.name) {
				continue
			}
			if err := copyEvents(ctx, ch, first, v.name); err != nil {
				return err
			}
		}
		return nil
	case "copies":
		return measureCopy(ctx)
	case "check":
		return check(ctx, newStore(ch))
	case "sets":
		return measureSets(ctx, newStore(ch))
	case "sql":
		return printSQL(ctx, newStore(ch))
	case "segments-pg":
		return measureSegments(ctx, nil)
	case "segments-ch":
		return measureSegments(ctx, newStore(ch))
	case "reports-pg":
		return measureReports(ctx, nil)
	case "reports-ch":
		return measureReports(ctx, newStore(ch))
	}
	return fmt.Errorf("no command %q", command)
}

// loadAll loads the tables of Postgres, each from the start, and says how long it took.
func loadAll(ctx context.Context, ch driver.Conn) error {
	in, err := newInstance(nil)
	if err != nil {
		return err
	}
	defer in.close()
	pg, err := connectLoader(ctx)
	if err != nil {
		return err
	}
	for _, name := range []string{"events", "orders", "movements", "messages"} {
		if !chosen(name) {
			continue
		}
		src := sources[name]
		to, st, err := load(ctx, in.db, pg, ch, src, src.into, position{}, *batch)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Printf("%s: %d rows in %d batches, %s (read and encoded %s, sent %s), up to %+v\n", name, st.rows, st.batches, st.elapsed.Round(time.Millisecond), st.read.Round(time.Millisecond), st.insert.Round(time.Millisecond), to)
		record(map[string]any{"kind": "load", "table": name, "rows": st.rows, "batch": *batch, "ms": st.elapsed.Milliseconds(), "read_ms": st.read.Milliseconds(), "insert_ms": st.insert.Milliseconds()})
	}
	return nil
}
