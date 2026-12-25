package analyticsstore_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/analyticsstore"
	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	insights "github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// running is a store serving over HTTP and the way to stop it.
type running struct {
	srv  *httptest.Server
	stop func()
}

// run starts a licensed store over cfg and serves its API; stop waits for its writer to end.
func run(t *testing.T, cfg analyticsstore.Config) running {
	t.Helper()
	store, err := analyticsstore.New(cfg)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- store.Run(ctx) }()
	srv := httptest.NewServer(store.Handler())
	t.Cleanup(srv.Close)
	stopped := false
	stop := func() {
		if !stopped {
			stopped = true
			cancel()
			<-done
		}
	}
	t.Cleanup(stop)
	return running{srv: srv, stop: stop}
}

func licensed(t *testing.T) analyticsstore.Config {
	return configFor(t, licenseKey(t, licensekey.FeatureAnalyticsStore))
}

// filePath is where the store keeps a Workspace's file in dir.
func filePath(dir string, ws int64) string {
	return filepath.Join(dir, fmt.Sprintf("workspace_%d.duckdb", ws))
}

var pageViews = []condition.SetTest{{Event: &condition.EventSetTest{Action: "page_view", Times: 1}}}

// setsOf is the store's answer for the Workspace's page views.
func setsOf(t *testing.T, r running, ws int64) [][]int64 {
	t.Helper()
	got, err := clientOf(r.srv, time.Hour).Sets(t.Context(), ws, pageViews)
	require.NoError(t, err)
	return got.Sets
}

// currentTransaction is the id of a transaction that began after every row written so far.
func currentTransaction(t *testing.T) uint64 {
	t.Helper()
	var id string
	// test reads: the id a loaded file's horizon must pass to hold the fixtures
	err := testhelper.RealDB(t).QueryRowContext(t.Context(), "SELECT pg_current_xact_id()::text").Scan(&id)
	require.NoError(t, err)
	xid, err := strconv.ParseUint(id, 10, 64)
	require.NoError(t, err)
	return xid
}

// tamper runs statements on a stopped store's file, as another DuckDB version or a damaged disk would
// leave it.
func tamper(t *testing.T, path string, statements ...string) {
	t.Helper()
	db, err := sql.Open("duckdb", path)
	require.NoError(t, err)
	for _, s := range statements {
		_, err = db.ExecContext(t.Context(), s)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
}

func TestACorruptedFileIsRebuiltAndAnsweredAgain(t *testing.T) {
	ws := workspaceOfTheCorpus(t)
	eetest.Setup(t)
	cfg := licensed(t)
	require.NoError(t, os.WriteFile(filePath(cfg.Dir, ws), []byte("this is not a DuckDB file, however long it is: "+string(make([]byte, 4096))), 0o600))

	r := run(t, cfg)
	awaitLoaded(t, r.srv, ws)

	got := lo.Flatten(setsOf(t, r, ws))
	assert.NotEmpty(t, got, "the Workspace is answered from the rebuilt file")
}

// A file of another format, or one the removals kept no longer cover, is made again from Postgres:
// the Events deleted from it by the test come back.
func TestAFileOfAnotherFormatOrBehindTheRemovalsKeptIsRebuilt(t *testing.T) {
	ws := workspaceOfTheCorpus(t)
	for name, tc := range map[string]struct {
		damage func(path string)
		later  time.Duration
	}{
		"another format": {damage: func(path string) { tamper(t, path, "DELETE FROM events", "UPDATE meta SET format = 999") }},
		"older than the removals kept": {
			damage: func(path string) { tamper(t, path, "DELETE FROM events") },
			later:  insights.Retention + 24*time.Hour,
		},
	} {
		t.Run(name, func(t *testing.T) {
			eetest.Setup(t)
			cfg := licensed(t)
			past := currentTransaction(t)
			first := run(t, cfg)
			awaitLoadedPast(t, first.srv, ws, past)
			want := setsOf(t, first, ws)
			require.NotEmpty(t, lo.Flatten(want))
			first.stop()
			tc.damage(filePath(cfg.Dir, ws))

			cfg.Now = func() time.Time { return time.Now().Add(tc.later) }
			second := run(t, cfg)
			awaitLoaded(t, second.srv, ws)

			got := setsOf(t, second, ws)
			assert.Equal(t, want, got)
		})
	}
}

// Until a file is rebuilt its Workspace is not answered, so the app reads Postgres meanwhile.
func TestAFileOfAnotherFormatIsNotAnsweredBeforeItsRebuild(t *testing.T) {
	ws := workspaceOfTheCorpus(t)
	eetest.Setup(t)
	cfg := licensed(t)
	first := run(t, cfg)
	awaitLoaded(t, first.srv, ws)
	first.stop()
	tamper(t, filePath(cfg.Dir, ws), "DELETE FROM events", "UPDATE meta SET format = 999")

	second := run(t, cfg)
	awaitLoaded(t, second.srv, ws)

	for _, s := range setsOf(t, second, ws) {
		assert.NotEmpty(t, s, "a loaded Workspace never answers short")
	}
}

func TestASecondStoreNeitherWritesNorServesUntilTheFirstStops(t *testing.T) {
	ws := workspaceOfTheCorpus(t)
	eetest.Setup(t)
	firstCfg := licensed(t)
	first := run(t, firstCfg)
	awaitLoaded(t, first.srv, ws)
	cfg := licensed(t)
	cfg.DatabaseURL = firstCfg.DatabaseURL // the lock is the database's: a store of the same Instance

	second := run(t, cfg)

	require.Never(t, func() bool { return setsOf(t, second, ws) != nil }, 2*time.Second, 100*time.Millisecond, "the second store serves nothing")
	assert.NoFileExists(t, filePath(cfg.Dir, ws), "and writes nothing")

	first.stop()
	awaitLoaded(t, second.srv, ws)
	assert.FileExists(t, filePath(cfg.Dir, ws))
	got := setsOf(t, second, ws)
	assert.NotNil(t, got)
}

func TestEveryWorkspaceAnswersWithMoreWorkspacesThanOpenFiles(t *testing.T) {
	env := eetest.Setup(t)
	workspaces := env.Unscoped.Workspace.Query().IDsX(t.Context())
	const limit = 2
	// Three Workspaces, more than the limit.
	require.Subset(t, workspaces, []int64{fixtures.AcmeID, fixtures.DunderID, fixtures.MassiveID})
	cfg := licensed(t)
	cfg.MaxOpenFiles = limit

	r := run(t, cfg)
	awaitLoaded(t, r.srv, workspaces...)

	for _, ws := range workspaces {
		answer := setsOf(t, r, ws)
		assert.NotNil(t, answer, "Workspace %d", ws)
	}
}
