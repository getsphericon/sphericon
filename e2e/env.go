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
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// Env is the running application under test plus its Mailpit. One Env serves every
// test of the run; tests isolate themselves with their own Workspace.
type Env struct {
	// BaseURL is the application's public URL (the base of every link in an email).
	BaseURL string
	mailpit *Mailpit
	hooks   *Hooks
	// dns is the suite's DNS server, where a scenario publishes the records of its domains.
	dns *DNS

	users       *users.Module
	creation    *workspaceview.UseCase
	memberships *memberships.Module
	tokens      *apitokens.Module
	bus         *events.Bus
	// brandKit is the product's own module, for the arrange step the public API leaves to a
	// person: saving the Brand kit, which makes the starter Templates.
	brandKit *brandkits.Module
	// sessions issues the cookie a signed-in User of the SPA carries.
	sessions *apiauth.Sessions
}

// freeLoopbackAddr is a loopback host:port nothing listens on, for the internal listener.
func freeLoopbackAddr(ctx context.Context) (string, error) {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("find a free port: %w", err)
	}
	addr := ln.Addr().String()
	cleanup.Close(ln, "probe listener")
	return addr, nil
}

// SystemSenderFrom is the From address of the Instance's System sender in the suite.
const SystemSenderFrom = "noreply@sphericon.e2e.test"

// Boot starts Mailpit and the full application (job queue, HTTP server)
// on a free loopback port and returns the Env with a stop function. The database named
// by SPHERICON_DATABASE_URL must already be migrated (the e2e task does that on a fresh one).
func Boot() (*Env, func(), error) {
	ctx := context.Background()
	mp, stopMailpit, err := StartMailpit(ctx)
	if err != nil {
		return nil, nil, err
	}

	// The third-party receiver is up before the application is built: its address is the
	// Instance's outbound allowlist, which the configuration reads once (ADR 0039).
	hooks, stopHooks, err := StartHooks(ctx)
	if err != nil {
		stopMailpit()
		return nil, nil, err
	}
	stopMailpit = stopBoth(stopMailpit, stopHooks)

	// The DNS is up before the application is built: every lookup of the process goes to it.
	dnsServer, stopDNS, err := StartDNS()
	if err != nil {
		stopMailpit()
		return nil, nil, err
	}
	stopMailpit = stopBoth(stopMailpit, stopDNS)
	if err := os.Setenv("SPHERICON_OUTBOUND_ALLOW", hooks.Addr()); err != nil {
		stopMailpit()
		return nil, nil, err
	}

	// The Instance's System sender is Mailpit too: with no verified Sending domain a Test send
	// goes from it (ADR 0041), and platform mail lands in the same catcher.
	// The suite runs the SaaS: its flows (the verification mail, the Sign-up survey) are the ones
	// the saas Mode switches on (ADR 0060), and the Mode needs a License key with `staff`, which
	// the development key signs, and the values only a deployment gives.
	licenseKey, err := licensekey.IssueDev()
	if err != nil {
		stopMailpit()
		return nil, nil, fmt.Errorf("issue the development license key: %w", err)
	}
	internalAddr, err := freeLoopbackAddr(ctx)
	if err != nil {
		stopMailpit()
		return nil, nil, err
	}
	for k, v := range map[string]string{
		"SPHERICON_SMTP_HOST":             mp.SMTPHost,
		"SPHERICON_SMTP_PORT":             strconv.Itoa(mp.SMTPPort),
		"SPHERICON_SYSTEM_EMAIL_FROM":     SystemSenderFrom,
		"SPHERICON_MODE":                  "saas",
		"SPHERICON_LICENSE_KEY":           licenseKey,
		"SPHERICON_STAFF_JWT_SECRET":      "e2e-staff-secret-distinct-from-the-site-one",
		"SPHERICON_INTERNAL_ADDR":         internalAddr,
		"SPHERICON_TRACKING_CNAME_TARGET": "edge.sphericon.e2e.test",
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
		"SPHERICON_RATE_LIMIT_COLLECT_IP_PER_MINUTE":                "0",
		"SPHERICON_RATE_LIMIT_SERVICE_PER_MINUTE":                   "0",
		"SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_PER_ADDRESS_PER_HOUR": "0",
		"SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_IP_PER_HOUR":          "0",
		// Mailpit, the Workspaces' SMTP relay in the suite, is a loopback host.
		"SPHERICON_SMTP_ALLOW_PRIVATE_HOSTS": "true",
		// The suite scrapes no metrics: no listener collides with a running dev stack's.
		"SPHERICON_METRICS_ADDR": "",
	} {
		if err := os.Setenv(k, v); err != nil {
			stopMailpit()
			return nil, nil, err
		}
	}

	// The listener comes first: the public URL (SPHERICON_APP_URL) is derived from its address.
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		stopMailpit()
		return nil, nil, err
	}
	a, err := app.New(config.EnvTest, app.WithListener(ln))
	if err != nil {
		cleanup.Close(ln, "listener")
		stopMailpit()
		return nil, nil, fmt.Errorf("start application: %w", err)
	}
	// The arrange step goes through the product's own Users and Memberships modules and its
	// Workspace view, which creates a Workspace, taken from the application's container (no second pool).
	acc, err := a.Users()
	if err != nil {
		cleanup.Report("close the application", a.Close(ctx))
		stopMailpit()
		return nil, nil, fmt.Errorf("resolve users: %w", err)
	}
	creation, err := a.WorkspaceView()
	if err != nil {
		cleanup.Report("close the application", a.Close(ctx))
		stopMailpit()
		return nil, nil, fmt.Errorf("resolve workspace summary: %w", err)
	}
	ms, err := a.Memberships()
	if err != nil {
		cleanup.Report("close the application", a.Close(ctx))
		stopMailpit()
		return nil, nil, fmt.Errorf("resolve memberships: %w", err)
	}
	bus, err := a.Bus()
	if err != nil {
		cleanup.Report("close the application", a.Close(ctx))
		stopMailpit()
		return nil, nil, fmt.Errorf("resolve bus: %w", err)
	}
	tokens, err := a.APITokens()
	if err != nil {
		cleanup.Report("close the application", a.Close(ctx))
		stopMailpit()
		return nil, nil, fmt.Errorf("resolve api tokens: %w", err)
	}
	// The same start/stop ordering as the binary; Start unwinds itself on failure.
	if err := a.Start(ctx); err != nil {
		stopMailpit()
		return nil, nil, err
	}

	stop := func() {
		cctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cleanup.Report("close the application", a.Close(cctx))
		stopMailpit()
	}
	return &Env{
		BaseURL:     a.Config.AppURL.String(),
		mailpit:     mp,
		hooks:       hooks,
		dns:         dnsServer,
		users:       acc,
		creation:    creation,
		memberships: ms,
		tokens:      tokens,
		bus:         bus,

		brandKit: brandkits.New(bus, emailtemplates.New(emaildoc.New(), brandkits.NewBrands())),
		sessions: apiauth.NewSessions(a.Config.JWTSecret, a.Config.SessionTTL, a.Config.SecureCookies(), time.Now, a.Config.JWTVerifySecrets()...),
	}, stop, nil
}

// stopBoth is one stop function for two.
func stopBoth(first, second func()) func() {
	return func() {
		second()
		first()
	}
}
