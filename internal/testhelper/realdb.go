package testhelper

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mokevnin/dbcleaner/v2"
	dbcleanerpg "github.com/mokevnin/dbcleaner/v2/postgres"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// RealDB is a database of the test's own on the test server, at the fixture state and
// NOT inside a transaction: whatever the test commits is committed, and a second
// connection sees it. It is what a committed env (Setup with Committed) rides, and alone it is
// for a test below the Instance: a raw pool, a migration, river's own middleware. It is cloned
// from this process's baseline (see baselineDB) and dropped when the test ends, so nothing is
// cleaned up by hand. The ordinary tests ride go-txdb (Setup).
func RealDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("pgx", RealDBURL(t))
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "RealDB") })
	return sqlDB
}

// RealDBURL is RealDB for code that opens its own connection (an app, a pool under
// test): the URL of the test's own database at the fixture state, dropped with the test.
func RealDBURL(t *testing.T) string {
	t.Helper()
	return cloneURL(t, baselineDB(t).name)
}

// cloneURL is the URL of a copy of the database source, the baseline or a dataset's, dropped with the
// test.
func cloneURL(t *testing.T, source string) string {
	t.Helper()
	base := baselineDB(t)
	name := base.cloneName()
	ctx := context.WithoutCancel(t.Context())

	// The test's own connection to the shared test database, closed with it: a pool that outlived
	// the test would be a goroutine the packages that verify none are left (goleak) refuse.
	admin, err := sql.Open("pgx", base.shared)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(admin, "RealDB admin") })

	// A database cannot be cloned while another clone of the same template is being made.
	cloneMu.Lock()
	err = cloneBaseline(ctx, admin, name, source)
	cloneMu.Unlock()
	require.NoError(t, err, "clone the database %s", source)
	t.Cleanup(func() {
		require.NoError(t, dropDatabase(ctx, admin, name), "drop the clone %s", name)
	})
	return withDatabase(t, base.url, name)
}

// cloneBaseline creates the database clone as a copy of the baseline. Postgres refuses to copy a
// database a session is on once it has waited 5s for it to leave, and nothing connects to the
// baseline once it is cloned from the template; yet CI has found a session on it, likely one of
// the process that leased its worker before and outlived it. The lease makes any such session nobody's, so it
// is ended first, as dbcleaner drops a worker WITH (FORCE), and Postgres's wait covers its exit.
func cloneBaseline(ctx context.Context, admin *sql.DB, clone, baseline string) error {
	// raw sql: pg_stat_activity is a server catalog and pg_terminate_backend a server function.
	_, err := admin.ExecContext(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1`, baseline)
	if err != nil {
		return err
	}
	// raw sql: CREATE DATABASE ... TEMPLATE is server DDL; ent models tables, not databases.
	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+pgx.Identifier{clone}.Sanitize()+" TEMPLATE "+pgx.Identifier{baseline}.Sanitize())
	return err
}

// CutOffQuery runs a query on pool that the end of its context cuts off while the server works on
// it, as a request the client gave up on leaves one. The pool holds an open connection already, so
// it is the query that is cut off, not the connecting.
func CutOffQuery(t *testing.T, pool *sql.DB) {
	t.Helper()
	require.NoError(t, pool.PingContext(t.Context()))
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	// raw sql: pg_sleep is a server function that reads no table; ent has no query for it.
	_, err := pool.ExecContext(ctx, "SELECT pg_sleep(30)")
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

// EmptyDBURL is the URL of a test's own database with no schema at all, for code that
// migrates a fresh instance (RealDB starts at the fixture state). It is dropped with the test.
func EmptyDBURL(t *testing.T) string {
	t.Helper()
	dsn, err := sharedDatabaseURL()
	require.NoError(t, err)
	return dbcleanerpg.ScratchDatabase(t, dsn)
}

// AbsentDBURL is the URL of a database on the test server that does not exist, for code that
// creates a database itself (the dev database tasks). Its name is name with a random suffix, so it
// keeps whatever characters name has; whatever the test made of it is dropped when the test ends.
func AbsentDBURL(t *testing.T, name string) string {
	t.Helper()
	shared, err := sharedDatabaseURL()
	require.NoError(t, err)
	unique := name + " " + rand.Text()[:10]
	ctx := context.WithoutCancel(t.Context())

	admin, err := sql.Open("pgx", shared)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(admin, "AbsentDB admin") })
	t.Cleanup(func() {
		require.NoError(t, dropDatabase(ctx, admin, unique), "drop %s", unique)
	})
	return withDatabase(t, shared, unique)
}

var (
	cloneMu  sync.Mutex
	cloneSeq atomic.Int64
)

// baselineHandle is this process's baseline database: the one every RealDB is cloned from.
type baselineHandle struct {
	name   string // the database's name
	url    string // its URL
	shared string // the URL of the shared test database, where the clones are created and dropped
	// The Cleaner that leased the worker, kept for as long as the process runs: its session holds
	// the lease, and a session nothing refers to is closed by the garbage collector, which would
	// give the worker to another process while this one still clones from it.
	lease *dbcleaner.Cleaner
}

// cloneName is a new name for a database of this process: dropClones finds it when the process dies
// before it drops it.
func (b baselineHandle) cloneName() string { return fmt.Sprintf("%s_c%d", b.name, cloneSeq.Add(1)) }

// datasets holds, for each opt-in fixture dataset a test of this process asked for, the function that
// builds its database once and names it.
var (
	datasetsMu sync.Mutex
	datasets   = map[string]func() (string, error){}
)

// datasetDB is the database of the opt-in fixture dataset, built on the first call of the process and,
// like the baseline, only cloned from: the load costs seconds, a clone tens of milliseconds.
func datasetDB(t *testing.T, dataset string) string {
	t.Helper()
	base := baselineDB(t)
	datasetsMu.Lock()
	build, ok := datasets[dataset]
	if !ok {
		build = sync.OnceValues(func() (string, error) { return buildDataset(base, dataset) })
		datasets[dataset] = build
	}
	datasetsMu.Unlock()
	name, err := build()
	require.NoError(t, err, "load the fixture dataset %s", dataset)
	return name
}

// buildDataset creates a database with the fixtures and the dataset. It is named as a clone of the
// baseline, so the next process that leases the baseline's worker drops it.
func buildDataset(base baselineHandle, dataset string) (string, error) {
	ctx := context.Background()
	cfg, err := config.Load(config.EnvTest)
	if err != nil {
		return "", err
	}
	admin, err := sql.Open("pgx", base.shared)
	if err != nil {
		return "", err
	}
	defer cleanup.Close(admin, "dataset admin")
	name := base.cloneName()
	// raw sql: CREATE DATABASE is server DDL; ent models tables, not databases.
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		return "", err
	}
	u, err := url.Parse(base.url)
	if err != nil {
		return "", err
	}
	u.Path = "/" + name
	database, err := sql.Open("pgx", u.String())
	if err != nil {
		return "", err
	}
	defer cleanup.Close(database, "dataset database")
	return name, migrateFixtures(ctx, database, cfg, dataset)
}

// baselineDB leases, on the first call of the process, a database of its own (a dbcleaner
// worker, like the one Setup's transactions run on, built from the same schema template) and
// loads the fixtures into it NOW, so their relative dates count from this process's start and
// not from when a template was built. Nothing connects to it afterwards: it is only the source
// the clones are made from, which is why a clone costs tens of milliseconds and not the half
// second the fixtures take to load. The server releases the lease when the process ends, however
// it ends; the clones a crashed process left behind are dropped by the next one that leases the
// same worker.
func baselineDB(t *testing.T) baselineHandle {
	t.Helper()
	base, err := baseline()
	require.NoError(t, err, "open the baseline database")
	return base
}

// baseline is openBaseline, once per process: the handle it keeps holds the lease.
var baseline = sync.OnceValues(openBaseline)

func openBaseline() (baselineHandle, error) {
	ctx := context.Background()
	shared, err := sharedDatabaseURL()
	if err != nil {
		return baselineHandle{}, err
	}
	cfg, err := config.Load(config.EnvTest)
	if err != nil {
		return baselineHandle{}, err
	}
	// The Null strategy: nothing is undone between tests, a test only ever gets a clone.
	leased := newCleaner(shared, cfg, dbcleaner.WithStrategy(dbcleaner.Null()))
	dsn, err := leased.URL(ctx)
	if err != nil {
		return baselineHandle{}, err
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return baselineHandle{}, err
	}
	name := u.Path[1:]

	admin, err := sql.Open("pgx", shared)
	if err != nil {
		return baselineHandle{}, err
	}
	defer cleanup.Close(admin, "baseline admin")
	if err := dropClones(ctx, admin, name); err != nil {
		return baselineHandle{}, err
	}
	return baselineHandle{name: name, url: dsn, shared: shared, lease: leased}, nil
}

// BaselineLeaseHeld tells whether this process still holds the lease of the worker its RealDB
// clones are made from: the advisory lock dbcleaner takes on the worker's name (the FNV-64a of
// "worker:<name>", split by the server into its class and object ids), which the server drops
// with the session that took it. A test of the harness asks it after a garbage collection.
func BaselineLeaseHeld(t *testing.T) bool {
	t.Helper()
	base := baselineDB(t)
	admin, err := sql.Open("pgx", base.shared)
	require.NoError(t, err)
	defer cleanup.Close(admin, "BaselineLeaseHeld admin")

	// dbcleaner takes the lease as an advisory lock on the shared database, keyed by the FNV-64a
	// hash of "worker:<name>" read as a signed bigint (its key derivation is unexported).
	h := fnv.New64a()
	_, err = h.Write([]byte("worker:" + base.name))
	require.NoError(t, err)
	var key int64
	require.NoError(t, binary.Read(bytes.NewReader(h.Sum(nil)), binary.BigEndian, &key))
	holders, err := postgres.LockHolders(t.Context(), admin, key, 0)
	require.NoError(t, err)
	return len(holders) > 0
}

// dropDatabase drops the database name, closing the sessions still connected to it.
func dropDatabase(ctx context.Context, admin *sql.DB, name string) error {
	// raw sql: DROP DATABASE is server DDL; ent models tables, not databases.
	_, err := admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
	return err
}

// dropClones drops what an earlier process left of the baseline's clones. Only the process that
// leases the baseline's worker is here, so none of them is in use.
func dropClones(ctx context.Context, admin *sql.DB, base string) error {
	stale, err := cloneNames(ctx, admin, base)
	if err != nil {
		return err
	}
	for _, name := range stale {
		if err := dropDatabase(ctx, admin, name); err != nil {
			return err
		}
	}
	return nil
}

// cloneNames lists the databases that are clones of base.
func cloneNames(ctx context.Context, admin *sql.DB, base string) ([]string, error) {
	// raw sql: pg_database is a server catalog; ent has no entity for it.
	rows, err := admin.QueryContext(ctx, `SELECT datname FROM pg_database WHERE datname LIKE $1`, base+`\_c%`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// withDatabase is dsn pointed at the database name.
func withDatabase(t *testing.T, dsn, name string) string {
	t.Helper()
	u, err := url.Parse(dsn)
	require.NoError(t, err)
	u.Path = "/" + name
	return u.String()
}

// LockWaiters counts the connections to db's database that wait for a lock another transaction
// holds: a test of the order two transactions take tells by it that the second one waits for the
// first, without guessing how long it takes to get there.
// It returns an error rather than failing the test, so a condition polled off the test's
// goroutine (require.Eventually) can call it.
func LockWaiters(ctx context.Context, db *sql.DB) (int, error) {
	// raw sql: pg_stat_activity is a server view; ent has no entity for it.
	row := db.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'")
	var n int
	err := row.Scan(&n)
	return n, err
}

// Listeners counts the connections to db's database whose last statement was a LISTEN: a client
// that waits for notifications. Like LockWaiters it returns an error rather than failing the test.
func Listeners(ctx context.Context, db *sql.DB) (int, error) {
	// raw sql: pg_stat_activity is a server view; ent has no entity for it.
	row := db.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND query ILIKE 'listen%'")
	var n int
	err := row.Scan(&n)
	return n, err
}

// sharedDatabaseURL is the test database every process and every checkout run shares, as
// SPHERICON_DATABASE_URL names it before process points the process at its own leased database.
// It is read once, so it never depends on whether a test in the process has called Setup yet.
var sharedDatabaseURL = sync.OnceValues(func() (string, error) {
	cfg, err := config.Load(config.EnvTest)
	if err != nil {
		return "", err
	}
	return cfg.DatabaseURL, nil
})

// ProjectRoot is the directory of this module, wherever the test that runs on this harness lives: a module
// that imports this one (the Analytics store's, ADR 0347) has a go.mod of its own, and only Go knows where
// it takes this one from. Source paths cannot say it: the build runs with -trimpath (GOFLAGS in .mise.toml),
// so runtime.Caller reports the import path, not a file on disk.
var ProjectRoot = sync.OnceValue(func() string {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/getsphericon/sphericon").Output()
	if err != nil {
		panic(fmt.Sprintf("testhelper: find the module's directory: %v", err))
	}
	return strings.TrimSpace(string(out))
})

// OpenTransactions counts the connections to db's database that stand in a transaction and run
// nothing: a test tells by it that no transaction is held open while the code under test waits.
// Like LockWaiters it returns an error rather than failing the test.
func OpenTransactions(ctx context.Context, db *sql.DB) (int, error) {
	// raw sql: pg_stat_activity is a server view; ent has no entity for it.
	row := db.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND state LIKE 'idle in transaction%'")
	var n int
	err := row.Scan(&n)
	return n, err
}
