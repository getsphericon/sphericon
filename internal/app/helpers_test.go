package app_test

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/sidelistener"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// baseline points the app at a database of the test's own, at the fixture state: the app connects
// directly and commits for real, outside the txdb harness every other package uses. The database
// is dropped with the test.
func baseline(t *testing.T) {
	t.Helper()
	t.Setenv("SPHERICON_DATABASE_URL", testhelper.RealDBURL(t))
	// The dev stack sets SPHERICON_METRICS_ADDR and its backend holds that port, so an app built
	// here would fail its bind while the stack runs: no listener unless a test asks for one.
	t.Setenv("SPHERICON_METRICS_ADDR", "")
}

// newApp builds a test-profile app on the test's own database and shuts it down with the test.
func newApp(t *testing.T) *app.App {
	t.Helper()
	baseline(t)
	a, err := app.New("test")
	require.NoError(t, err)
	t.Cleanup(func() { app.ReportShutdown(a.Shutdown(context.WithoutCancel(t.Context()))) })
	return a
}

// listen opens a loopback listener on a free port.
func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	return ln
}

// unboundAddr is the address of a side listener no test binds: the app is built and never started, or takes
// an open listener in its place (serveOn).
const unboundAddr = "127.0.0.1:1"

// serveOn gives a side listener of an app that has not started a port opened here. A port found free and
// closed again could be another process's by the time Start binds it.
func serveOn(t *testing.T, side *sidelistener.Server) {
	t.Helper()
	sidelistener.WithListener(listen(t))(side)
}

// lifecycleApp builds an app on a caller-opened listener, so Start can bring every
// part up, and returns it with the base URL it serves on.
func lifecycleApp(t *testing.T, opts ...app.Option) (a *app.App, base string) {
	t.Helper()
	baseline(t)
	t.Setenv("SPHERICON_APP_URL", "http://localhost:3000") // This listener serves plain HTTP without Caddy.
	ln := listen(t)
	a, err := app.New("test", append(opts, app.WithListener(ln))...)
	require.NoError(t, err)
	return a, "http://" + ln.Addr().String()
}

// noDatabase points the app at a database nothing listens for, for a test whose app never
// connects: it clones no database, and a connection the app makes after all fails the test.
func noDatabase(t *testing.T) {
	t.Helper()
	t.Setenv("SPHERICON_DATABASE_URL", "postgres://sphericon@127.0.0.1:1/unreachable?connect_timeout=1")
	t.Setenv("SPHERICON_METRICS_ADDR", "")
}

// closeCtx bounds one Close.
func closeCtx(t *testing.T) context.Context {
	t.Helper()
	// A cleanup closes with it, after t.Context() is done.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), app.StopTimeout)
	t.Cleanup(cancel)
	return ctx
}

// inProcess sends a client's requests straight to a handler, without a socket.
type inProcess struct{ handler http.Handler }

func (c inProcess) Do(r *http.Request) (*http.Response, error) {
	return testhelper.ServeHandler(c.handler, r).Result(), nil
}

// bearer is the fixture token that carries every scope.
type bearer struct{}

func (bearer) BearerAuth(context.Context, externalapi.OperationName) (externalapi.BearerAuth, error) {
	return externalapi.BearerAuth{Token: credentials.APIToken.Value(fixtures.ContractTokenPrefix, fixtures.ContractTokenSecret)}, nil
}

// BootstrapTokenAuth is skipped: this client never creates a first token.
func (bearer) BootstrapTokenAuth(context.Context, externalapi.OperationName) (externalapi.BootstrapTokenAuth, error) {
	return externalapi.BootstrapTokenAuth{}, ogenerrors.ErrSkipClientSecurity
}

// externalClient is the app's /api, called in process with the fixture token that carries every
// scope.
func externalClient(t *testing.T, a *app.App) *externalapi.Client {
	t.Helper()
	client, err := externalapi.NewClient("http://local/api", bearer{}, externalapi.WithClient(inProcess{a.Server.Handler()}))
	require.NoError(t, err)
	return client
}
