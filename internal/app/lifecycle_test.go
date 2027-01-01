package app_test

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The job workers have no outside face: that Close stops them is checked
// by the goleak guard in main_test.go, which fails the package on a goroutine left running.

// answers reports whether url answers at all, with any status.
func answers(t *testing.T, url string) bool {
	t.Helper()
	code, _, err := testhelper.TryHTTPGet(t.Context(), url)
	return err == nil && code != 0
}

func TestStartServesAndCloseStopsEverything(t *testing.T) {
	a, base := lifecycleApp(t)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	require.ErrorIs(t, a.Start(t.Context()), app.ErrAlreadyStarted, "an App starts once")

	require.Eventually(t, func() bool {
		code, _, err := testhelper.TryHTTPGet(t.Context(), applink.At(paths.Healthz).On(origin.Origin(base)))
		return err == nil && code == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond, "the public server answers once Start returned")

	firstClose := a.Close(closeCtx(t))
	require.NoError(t, firstClose)
	secondClose := a.Close(closeCtx(t))
	require.NoError(t, secondClose, "Close is idempotent")

	closeErr := testhelper.Receive(t, a.Done(), "Done never reported")
	require.NoError(t, closeErr, "a graceful close is not a server error")
	served := answers(t, applink.At(paths.Healthz).On(origin.Origin(base)))
	assert.False(t, served, "the listener is closed")
}

func TestStartAppliesTheMarketingEmailArmingUpgrade(t *testing.T) {
	saasMode(t)
	a, _ := lifecycleApp(t, app.WithEdition(staffEdition))
	serveOn(t, a.Internal)
	// test writes: startup applies the arming policy to the Workspace of the archived, sent Broadcast
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })

	sqlDB, err := sql.Open("pgx", a.Config.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "the startup database") })
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
	ws, err := client.Workspace.Get(t.Context(), fixtures.SqWithdrawID)
	require.NoError(t, err)
	require.NotNil(t, ws.MarketingEmailArmedAt)
	require.NotNil(t, ws.SecondFactorRequiredAt)
	assert.True(t, ws.MarketingEmailArmedAt.Equal(*ws.SecondFactorRequiredAt))
}

func TestStartServesEveryAPISurfaceOnACallerProvidedListener(t *testing.T) {
	a, base := lifecycleApp(t)
	assert.Equal(t, base, a.Config.AppURL.String(), "the public URL is derived from the listener")

	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })

	for _, path := range []string{"/healthz", "/api/me", "/ui/workspaces", "/collect/events"} {
		require.Eventually(t, func() bool {
			code, _, err := testhelper.TryHTTPGet(t.Context(), base+path)
			return err == nil && code != http.StatusNotFound
		}, 5*time.Second, 20*time.Millisecond, path)
	}
}

func TestStartServesMetricsAndCloseStopsThem(t *testing.T) {
	baseline(t)
	t.Setenv("SPHERICON_METRICS_ADDR", unboundAddr)
	a, err := app.New("test", app.WithListener(listen(t)))
	require.NoError(t, err)
	require.NotNil(t, a.Metrics)
	serveOn(t, a.Metrics)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	url := applink.At(paths.Metrics).On(origin.Origin("http://" + a.Metrics.Addr()))

	require.Eventually(t, func() bool { return answers(t, url) }, 5*time.Second, 20*time.Millisecond,
		"the metrics listener accepts once Start returned")

	closeErr := a.Close(closeCtx(t))
	require.NoError(t, closeErr)
	served := answers(t, url)
	assert.False(t, served, "the metrics listener stopped accepting after Close")
}

func TestCloseStopsAnAppWhoseStartContextWasCancelled(t *testing.T) {
	a, _ := lifecycleApp(t)
	ctx, cancel := context.WithCancel(t.Context())
	require.NoError(t, a.Start(ctx))
	cancel()
	closeErr := a.Close(closeCtx(t))
	require.NoError(t, closeErr)
}

func TestStartUnwindsWhenTheMetricsAddressIsTaken(t *testing.T) {
	baseline(t)
	taken := listen(t)
	t.Cleanup(func() { cleanup.Close(taken, "taken") })
	t.Setenv("SPHERICON_METRICS_ADDR", taken.Addr().String())
	ln := listen(t)
	a, err := app.New("test", app.WithListener(ln))
	require.NoError(t, err)

	require.ErrorContains(t, a.Start(t.Context()), "address already in use")

	served := answers(t, applink.At(paths.Healthz).On(origin.Origin("http://"+ln.Addr().String())))
	assert.False(t, served, "nothing serves after a failed Start")
	assert.NotNil(t, a.Shutdown(t.Context()), "the container is already shut down")
	closeErr := a.Close(closeCtx(t))
	assert.NoError(t, closeErr, "Close after a failed Start is harmless")
}

// unmigratedApp builds an app on an empty database of the test's own, which has run none of the
// migrations, and returns it with the base URL it serves on and the database's URL.
func unmigratedApp(t *testing.T) (a *app.App, base, url string) {
	t.Helper()
	url = testhelper.EmptyDBURL(t)
	t.Setenv("SPHERICON_DATABASE_URL", url)
	t.Setenv("SPHERICON_METRICS_ADDR", "")
	ln := listen(t)
	a, err := app.New("test", app.WithListener(ln))
	require.NoError(t, err)
	require.True(t, a.Config.MigratesFromThePage(), "the test env lets the error page run the migrations")
	return a, "http://" + ln.Addr().String(), url
}

// A development build starts on a database that has not run its migrations and answers 503 until
// they run (ADR 0033): nothing Start does may need the schema this binary expects.
func TestStartServesOnADatabaseThatHasNotRunItsMigrations(t *testing.T) {
	a, base, _ := unmigratedApp(t)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))

	code, _, err := testhelper.TryHTTPGet(t.Context(), sitelinks.WorkspacesList().On(origin.Origin(base)))
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, code, "every request waits for the migrations")

	closeErr := a.Close(closeCtx(t))
	require.NoError(t, closeErr, "an app still waiting for its migrations closes cleanly")
}

// Once the migrations ran, the app that waited for them serves, and what Start deferred runs.
func TestStartOnAnUnmigratedDatabaseServesOnceTheMigrationsRan(t *testing.T) {
	a, base, url := unmigratedApp(t)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })

	_, err := db.ApplyMigrations(t.Context(), url)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		code, _, err := testhelper.TryHTTPGet(t.Context(), sitelinks.WorkspacesList().On(origin.Origin(base)))
		return err == nil && code == http.StatusUnauthorized
	}, 10*time.Second, 50*time.Millisecond, "the API answers once the migrations ran")

	sqlDB, err := sql.Open("pgx", url)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "the migrated database") })
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
	require.Eventually(t, func() bool {
		made, err := client.InstanceState.Query().Exist(t.Context())
		return err == nil && made
	}, 10*time.Second, 50*time.Millisecond, "the deferred start gave the Instance its state and id")
}

// A server with another key would seal new secrets beside those it cannot read, so it does not start.
func TestStartRefusesAKeyThatIsNotTheDatabases(t *testing.T) {
	first, _ := lifecycleApp(t)
	require.NoError(t, first.Start(context.WithoutCancel(t.Context())))
	closed := first.Close(closeCtx(t))
	require.NoError(t, closed)
	other, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	t.Setenv("SPHERICON_ENCRYPTION_KEY", other)
	ln := listen(t)
	a, err := app.New("test", app.WithListener(ln))
	require.NoError(t, err)

	err = a.Start(context.WithoutCancel(t.Context()))

	require.ErrorIs(t, err, instancestates.ErrEncryptionKeyMismatch)
	assert.ErrorIs(t, ln.Close(), net.ErrClosed, "the refused start left nothing listening")
}

// The App owns the listener from New on, so a New that fails closes it: the caller gets no App to
// Close.
func TestNewThatFailsClosesItsListener(t *testing.T) {
	noDatabase(t)
	t.Setenv("SPHERICON_ENCRYPTION_KEY", "not-a-keyset")
	ln := listen(t)

	_, err := app.New("test", app.WithListener(ln))

	require.ErrorContains(t, err, "decode encryption keyset")
	assert.ErrorIs(t, ln.Close(), net.ErrClosed, "the failed New closed the listener it was given")
}
