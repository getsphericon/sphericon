//go:build e2e

// Package e2e is the end-to-end suite (ADR 0024): the whole application runs in the
// test process on a real listener, a Workspace's SMTP Integration points at a Mailpit
// started by the suite, everything is driven through the public HTTP API and the
// result is observed only in the Mailpit inbox and the test receivers. Tests never read the
// database, the job queue or an in-memory sender.
//
// Scenarios are written as domain steps on a [Workspace] (ImportContacts,
// SendBroadcast, Inbox.Wait ...); the HTTP transport stays inside this package, so a
// second transport (MCP) can later replay the same scenarios.
package e2e

import (
	"context"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// Env is the running application under test plus its Mailpit. One Env serves every
// test of the run; tests isolate themselves with their own Workspace.
type Env struct {
	// BaseURL is the application's public URL (the base of every link in an email).
	BaseURL     string
	clockOffset atomic.Int64
	cdp         *eventSourceExecutor
	mailpit     *Mailpit
	hooks       *Hooks
	// dns is the suite's DNS server, where a scenario publishes the records of its domains.
	dns *DNS

	users       *users.Module
	creation    *workspaceview.UseCase
	memberships *memberships.Module
	tokens      *apitokens.Module
	// sessions issues the cookie a signed-in User of the SPA carries.
	sessions *apiauth.Sessions
}

// SystemSenderFrom is the From address of the Instance's System sender in the suite.
const SystemSenderFrom = "noreply@sphericon.e2e.test"

// Boot starts Mailpit and the full application (job queue, HTTP server)
// on a free loopback port and returns the Env with a stop function. The database named
// by SPHERICON_DATABASE_URL must already be migrated (the e2e task does that on a fresh one).
func Boot() (_ *Env, _ func(), err error) {
	ctx := context.Background()
	// stops are what Boot started, undone last first by stop, or by Boot itself when it fails.
	var stops []func()
	stopAll := func() {
		for _, stop := range slices.Backward(stops) {
			stop()
		}
	}
	defer func() {
		if err != nil {
			stopAll()
		}
	}()

	mp, stopMailpit, err := StartMailpit(ctx)
	if err != nil {
		return nil, nil, err
	}
	stops = append(stops, stopMailpit)

	// The third-party receiver is up before the application is built: its address is the
	// Instance's outbound allowlist, which the configuration reads once (ADR 0039).
	hooks, stopHooks, err := StartHooks(ctx)
	if err != nil {
		return nil, nil, err
	}
	stops = append(stops, stopHooks)

	cdp, providerExecution, providerCache, stopCDP, err := startEventSourceExecutor()
	if err != nil {
		return nil, nil, err
	}
	stops = append(stops, stopCDP)

	// The DNS is up before the application is built: every lookup of the process goes to it.
	dnsServer, stopDNS, err := StartDNS()
	if err != nil {
		return nil, nil, err
	}
	stops = append(stops, stopDNS)
	if err := os.Setenv("SPHERICON_OUTBOUND_ALLOW", hooks.Addr()); err != nil {
		return nil, nil, err
	}

	// The Instance's System sender is Mailpit too: with no verified Sending domain a Test send
	// goes from it (ADR 0041), and platform mail lands in the same catcher.
	// The suite runs the SaaS: its flows (the verification mail, the Sign-up survey) are the ones
	// the saas Mode switches on (ADR 0060), and the Mode needs a License key with `staff`, which
	// the development key signs, and the values only a deployment gives.
	licenseKey, err := licensekey.IssueDev()
	if err != nil {
		return nil, nil, fmt.Errorf("issue the development license key: %w", err)
	}
	internalPort, err := freePort(ctx)
	if err != nil {
		return nil, nil, err
	}
	for k, v := range map[string]string{
		"SPHERICON_PROVIDER_EXECUTION":       providerExecution,
		"SPHERICON_PROVIDER_CATALOG_CACHE":   providerCache,
		"SPHERICON_SYSTEM_EMAIL_PROVIDER":    "smtp",
		"SPHERICON_SYSTEM_EMAIL_CREDENTIALS": fmt.Sprintf(`{"host":%q,"port":%q}`, mp.SMTPHost, strconv.Itoa(mp.SMTPPort)),
		"SPHERICON_SYSTEM_EMAIL_FROM":        SystemSenderFrom,
		"SPHERICON_MODE":                     "saas",
		"SPHERICON_LICENSE_KEY":              licenseKey,
		"SPHERICON_STAFF_JWT_SECRET":         "e2e-staff-secret-distinct-from-the-site-one",
		"SPHERICON_INTERNAL_ADDR":            fmt.Sprintf("127.0.0.1:%d", internalPort),
		"SPHERICON_TRACKING_CNAME_TARGET":    "edge.sphericon.e2e.test",
		// The listener serves TLS (serveTLS): the public URL takes its address and keeps this scheme.
		"SPHERICON_APP_URL": "https://127.0.0.1",
		// The suite polls freely: every per-policy rate limit is off (0), so a test client never
		// trips a budget (ADR 0025).
		"SPHERICON_RATE_LIMIT_HUMAN_PER_MINUTE":                     "0",
		"SPHERICON_RATE_LIMIT_API_BURST_PER_SECOND":                 "0",
		"SPHERICON_RATE_LIMIT_API_PER_MINUTE":                       "0",
		"SPHERICON_RATE_LIMIT_FAILED_AUTH_PER_MINUTE":               "0",
		"SPHERICON_RATE_LIMIT_TRACKING_PER_MINUTE":                  "0",
		"SPHERICON_RATE_LIMIT_LOGIN_FAILURES":                       "0",
		"SPHERICON_RATE_LIMIT_LOGIN_IP_PER_MINUTE":                  "0",
		"SPHERICON_RATE_LIMIT_COLLECT_PER_MINUTE":                   "0",
		"SPHERICON_RATE_LIMIT_EVENT_SOURCE_PER_MINUTE":              "0",
		"SPHERICON_RATE_LIMIT_COLLECT_IP_PER_MINUTE":                "0",
		"SPHERICON_RATE_LIMIT_SERVICE_PER_MINUTE":                   "0",
		"SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_PER_ADDRESS_PER_HOUR": "0",
		"SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_IP_PER_HOUR":          "0",
		"SPHERICON_RATE_LIMIT_SIGNUP_IP_PER_HOUR":                   "0",
		// Mailpit, the Workspaces' SMTP relay in the suite, is a loopback host.
		"SPHERICON_PROVIDER_OPTIONS": `{"smtp":{"allowPrivateHosts":true}}`,
		// The suite scrapes no metrics: no listener collides with a running dev stack's.
		"SPHERICON_METRICS_ADDR": "",
	} {
		if err := os.Setenv(k, v); err != nil {
			return nil, nil, err
		}
	}

	// The listener comes first: the public URL (SPHERICON_APP_URL) is derived from its address.
	plain, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	ln, err := serveTLS(plain)
	if err != nil {
		cleanup.Close(plain, "listener")
		return nil, nil, err
	}
	testEnv := &Env{}
	a, err := app.New(config.EnvTest, app.WithListener(ln), app.WithClock(testEnv.now))
	if err != nil {
		cleanup.Close(ln, "listener")
		return nil, nil, fmt.Errorf("start application: %w", err)
	}
	closeApp := func() {
		cctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cleanup.Report("close the application", a.Close(cctx))
	}
	stops = append(stops, closeApp)
	// The arrange step goes through the product's own Users and Memberships modules and its
	// Workspace view, which creates a Workspace, taken from the application's container (no second pool).
	acc, err := a.Users()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve users: %w", err)
	}
	creation, err := a.WorkspaceView()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve workspace summary: %w", err)
	}
	ms, err := a.Memberships()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve memberships: %w", err)
	}
	tokens, err := a.APITokens()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve api tokens: %w", err)
	}
	// The same start/stop ordering as the binary. Start unwinds itself on failure, so the
	// application is not closed again then.
	if err := a.Start(ctx); err != nil {
		stops = stops[:len(stops)-1]
		return nil, nil, err
	}

	testEnv.BaseURL = a.Config.AppURL.String()
	testEnv.mailpit = mp
	testEnv.hooks = hooks
	testEnv.dns = dnsServer
	testEnv.cdp = cdp
	testEnv.users = acc
	testEnv.creation = creation
	testEnv.memberships = ms
	testEnv.tokens = tokens
	testEnv.sessions = apiauth.NewSessions(a.Config.JWTSecret, a.Config.SessionTTL, a.Config.SecureCookies(), testEnv.now, a.Config.JWTVerifySecrets()...)
	return testEnv, stopAll, nil
}

func (e *Env) now() time.Time {
	return time.Now().Add(time.Duration(e.clockOffset.Load()))
}
