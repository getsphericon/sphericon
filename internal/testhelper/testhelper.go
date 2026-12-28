// Package testhelper is the test harness: it builds the application over a per-process database
// with the committed fixtures loaded, and hands tests typed actors for each API surface.
package testhelper

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/usecase/instanceactivity"
	"github.com/getsphericon/sphericon/internal/usecase/messageobservation"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"

	providerexec "github.com/getsphericon/integrations"
	sharedses "github.com/getsphericon/integrations/providers/ses"
	"github.com/riverqueue/river"
	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	apisite "github.com/getsphericon/sphericon/internal/api/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/blobstore"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/deliverabilitywarning"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"

	// The pgx driver behind database/sql.
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mokevnin/dbcleaner/v2"
	dbcleanerpg "github.com/mokevnin/dbcleaner/v2/postgres"
	ht "github.com/ogen-go/ogen/http"
	"github.com/peterldowns/pgtestdb"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/sumdb/dirhash"
)

// Every test process (one per package) leases a database of its own, cloned from a
// template of the schema and the fixtures (see process), so packages run in parallel without sharing
// rows or locks. Each test then asks the cleaner for a database: a real transaction that is
// rolled back when the test ends (dbcleaner's Transaction strategy, go-txdb underneath), so
// tests are fully isolated and the DB stays at the fixture state. No hand-rolled
// transaction plumbing.
type testProcess struct {
	cfg     *config.Config     // the configuration every test's is copied from
	cleaner *dbcleaner.Cleaner // the leased database, kept for as long as the process runs
}

// ID is a key as the APIs show it, a decimal string, and as a raw request's path names it.
func ID[N ~int64 | ~int](key N) string { return strconv.FormatInt(int64(key), 10) }

// EID is a key as the contract of one API writes it, the EntityID of that API's package:
// testhelper.EID[siteapi.EntityID](fixtures.AcmeID).
func EID[T ~string](key int64) T { return convert.ID[T](key) }

// Key is the primary key an EntityID of a response holds.
func Key[T ~string](id T) int64 { return convert.Key(id) }

// process leases this process's database, on the first call of the process, and points
// SPHERICON_DATABASE_URL at it.
var process = sync.OnceValues(func() (testProcess, error) {
	cfg, err := config.Load(config.EnvTest)
	if err != nil {
		return testProcess{}, err
	}
	// Read the shared URL before SPHERICON_DATABASE_URL is pointed at this process's own database.
	if _, err := sharedDatabaseURL(); err != nil {
		return testProcess{}, err
	}
	// Every process leases a database of its own, cloned from a template of the schema and the
	// fixtures (newCleaner), so packages run in parallel without sharing rows or locks.
	cleaner := newCleaner(cfg.DatabaseURL, cfg)
	url, err := cleaner.URL(context.Background())
	if err != nil {
		return testProcess{}, err
	}
	// A test that loads the config itself (to open a pool of its own) must reach this
	// process's database, not the shared one.
	cfg.DatabaseURL = url
	if err := os.Setenv("SPHERICON_DATABASE_URL", url); err != nil {
		return testProcess{}, err
	}
	// A developer's own environment may enable Sign-in providers; no test starts from them, each
	// one enables what it needs (WithSignin, WithSigninGitHub).
	cfg.Signin = config.SigninProviders{}
	// Nor a Turnstile bot check: WithTurnstile turns it on.
	cfg.Turnstile = config.Turnstile{}
	// A test starts with the Collect API and SDK on the app origin.
	cfg.TrackerURL = ""
	cfg.FormURL = ""
	return testProcess{cfg: cfg, cleaner: cleaner}, nil
})

type TestEnv struct {
	// holds are the calls OccupyProvider keeps waiting.
	holds *providerHolds
	// DB is the plain client the modules under test get, transaction-bound and rolled back when
	// the test finishes. Like production's (internal/app/entclient) it refuses a change the Workspace
	// feed, the User feed, the Tracking host log or, with the `staff` license, the Usage peak would
	// record outside a bus transaction, so a module that forgets the transaction fails its tests.
	DB *ent.Client
	// Unscoped is the access across Workspaces on the same client as DB: how a test arranges and
	// asserts rows of any Workspace (ADR 0242).
	Unscoped *ent.Unscoped
	// SQLDB is the database the ent client and the bus ride: the test's one txdb connection, or the
	// pool of a committed env's own database (Committed).
	SQLDB  *sql.DB
	Bus    *events.Bus // domain-event bus over SQLDB (a savepoint per WithinTx on txdb)
	Server http.Handler
	// Internal is the handler of the internal listener (ADR 0026), from the production
	// container: the TLS ask, and the service endpoints with the `staff` license.
	Internal http.Handler
	// Tracker is the instance the server and the sender share: mint tracking,
	// unsubscribe and confirmation tokens with it, never with a second one.
	Tracker *messagetoken.Tracker
	// Cipher is the instance the server seals with, for modules a test builds directly.
	Cipher *secrets.Cipher

	// AppURL is SPHERICON_APP_URL of the env: the origin and relying party id of a Passkey
	// ceremony (ADR 0051).
	AppURL string

	clockHeldBack *atomic.Int64 // how far Earlier holds the Instance's clock back

	buildWorkers func(testing.TB) performers // builds the workers of PerformEnqueuedJobs (workers)
	workers      performers                  // built once per env, at the first job worked, as the job client registers each once
	tb           testing.TB                  // the test, for the Notices' jobs SystemMail works before a read
	// working counts the jobs being worked, one inside another (widenForWork).
	working int
	// riverClient is river's insert-only client over SQLDB (RiverClientOn), which the job helpers
	// queue and read through.
	riverClient *river.Client[*sql.Tx]

	injector do.Injector // the Instance's container, which Module reads
	// committed is whether the env rides a database of its own whose writes commit (Committed)
	// rather than the test's rolled-back transaction.
	committed bool

	// Captured sends of the jobs tests work at once, for assertions.
	SystemMail   *CapturingSender // the Notices (welcome, …), sent through the System sender
	CustomerMail *CapturingSender // workspace/campaign mail (broadcasts)

	// SES scripts the send quota every "ses" Integration reports.
	SES *FakeSES

	// Telegram is the fake Bot API every Telegram Integration's bot is reached at
	// (the embedded catalog points at it): add bots, script failures, read the calls.
	Telegram *telegramtest.Server

	// SMS answers for the Provider every fixture SMS Integration sends through: script refusals, read
	// the texts it accepted.
	SMS *FakeSMS

	// Meta is the Graph API the WhatsApp adapter is pointed at: set what a number reports, refuse a
	// token or a number with Meta's error code, read the requests.
	Meta *FakeMeta

	PrivateRelay *FakeRelayRanges

	// Confirmations records the subscription URLs an adapter's confirm action fetched.
	Confirmations *Confirmations
}

// TrackingCNAMETarget is the edge host the test instance names for Tracking domain CNAMEs
// (SPHERICON_TRACKING_CNAME_TARGET); WithConfig clears it to test the feature off.
const TrackingCNAMETarget = "edge.sphericon.test"

// Option tunes the server a test builds with Setup.
type Option func(*setup)

// setup is what the options edit: a private copy of the test config, the clock the
// account attempt module reads, and the Edition the Instance is built with.
type setup struct {
	clockHeldBack *atomic.Int64 // TestEnv.clockHeldBack

	duringCustomerSend func()
	// database is the URL of a committed env's own database (Committed); nil rides the test's
	// transaction.
	database func(*testing.T) string
	cfg      *config.Config
	now      func() time.Time
	// edition is what the Instance adds to the core, with the workers of its jobs (WithEdition).
	edition        app.Edition
	editionWorkers func(do.Injector, Workers)
	// editionOverride replaces services the Edition registered (WithEditionOverride).
	editionOverride func(do.Injector)
	// build is the running build, whose version the Instance module judges releases against; the
	// test build is "dev", which is no release.
	build buildinfo.Info
	// certs is where the `ses` adapter gets its signing certificate; nil is the test certificate.
	certs sharedses.Certificates
	// oauthFetcher downloads OAuth Client ID Metadata Documents; nil is the production fetcher.
	oauthFetcher                 webhook.Doer
	providerExecutor             providerexec.Executor
	embeddedProviders            []providerexec.Provider
	holds                        *providerHolds
	useSystemMailProvider        bool
	remoteProviderExecution      bool
	workspaceMailThroughExecutor bool
	// receiver is the base URL every Webhook delivery goes to; empty is the production client.
	receiver string
	// noSystemFrom gives the System sender no default From (it is not a DefaultFromer).
	noSystemFrom bool
	// txt is the TXT resolver Sending domain and Join domain verification use; nil is the
	// always-NXDOMAIN stub (WithTXTLookup).
	txt domainname.TXTLookup
	mx  domainname.MXLookup
	// mail is the DNS the Contact intake reads an address's domain from; nil is allAccept
	// (WithMailResolver).
	mail addresscheck.Resolver
	// signinEndpoints point the Sign-in registry at a fake provider (WithSignin).
	signinEndpoints app.SigninEndpoints
	// turnstileURL points the bot check at a fake `siteverify` (WithTurnstile).
	turnstileURL app.TurnstileVerifyURL
	// slotWait is how a send waits for its slot under a rate per second (WithSlotWait).
	slotWait outboundmessages.SlotWait
	// firstRun, set by WithFirstRun, empties the fixtures but the Staff members'.
	firstRun func(txDB *sql.DB, cfg *config.Config, dir string) error
	// defaultSendCap, set by WithDefaultSendCap, stores the default Send cap the Instance starts with.
	defaultSendCap func(txDB *sql.DB) error
	// instanceSeeds, set by WithStoredRelease, WithTelemetryStoredOff and WithSignUpOpen, store
	// the Instance rows a test starts from.
	instanceSeeds []func(txDB *sql.DB) error
}

// WithMXLookup replaces the resolver of the Sending domain envelope exchangers.
func WithMXLookup(lookup domainname.MXLookup) Option { return func(s *setup) { s.mx = lookup } }

// WithTXTLookup replaces the TXT resolver of Sending domain, Join domain and Tracking domain
// verification, so a
// test publishes and withdraws records in a zone of its own (dnstest.NewZone). The default
// answers NXDOMAIN to everything.
func WithTXTLookup(lookup domainname.TXTLookup) Option { return func(s *setup) { s.txt = lookup } }

// provideDNS installs the test zone or a definite negative answer for each record type.
func (s *setup) provideEnvironment(injector do.Injector) {
	do.OverrideValue(injector, app.Clock(s.now))
	do.OverrideValue(injector, s.build)
	do.OverrideValue(injector, s.mailResolver())
}

func (s *setup) provideDNS(injector do.Injector) {
	if s.txt == nil {
		s.txt = func(context.Context, string) ([]string, error) { return nil, &net.DNSError{IsNotFound: true} }
	}
	if s.mx == nil {
		s.mx = func(context.Context, string) ([]*net.MX, error) { return nil, &net.DNSError{IsNotFound: true} }
	}
	do.OverrideValue(injector, s.txt)
	do.OverrideValue(injector, s.mx)
}

// mailResolver is the DNS of the Contact intake's address check: the test's, or every domain
// accepting mail.
func (s *setup) mailResolver() addresscheck.Resolver {
	if s.mail != nil {
		return s.mail
	}
	return allAccept{}
}

// allAccept is the Contact intake's DNS of the fixtures, whose addresses are at no real domain:
// every domain has a mail exchanger.
type allAccept struct{}

// LookupMX answers every domain with one mail exchanger.
func (allAccept) LookupMX(_ context.Context, name string) ([]*net.MX, error) {
	return []*net.MX{{Host: "mx." + name + ".", Pref: 10}}, nil
}

// LookupNetIP is never reached: every domain has an MX.
func (allAccept) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return nil, nil
}

// WithMailResolver replaces the DNS the Contact intake reads an address's domain from (ADR 0117),
// so a test serves the domains of its addresses (dnstest.Resolver). The default gives every domain
// a mail exchanger, as the fixtures' addresses are at no real domain.
func WithMailResolver(r addresscheck.Resolver) Option { return func(s *setup) { s.mail = r } }

// WithWebhookReceiver sends every Webhook delivery, test delivery, Rule HTTP action and Automation
// HTTP step to the receiver at base, whatever URL the fixture endpoint names, through the production
// client that checks addresses against an allowlist holding only the receiver's host: a test keeps
// the fixture endpoints as committed and still reads the receiver's answer.
//
// It bypasses the production allowlist (which refuses a loopback receiver) and rewrites the host of
// every request to the receiver's, so the URL a delivery was meant for never reaches the guard: a test
// of the URL guard (which hosts a Webhook endpoint, Rule action or HTTP step may name) must not use it,
// and builds the endpoint with the URL under test instead.
func WithWebhookReceiver(base string) Option { return func(s *setup) { s.receiver = base } }

// fetcher is the client that downloads OAuth Client ID Metadata Documents: the test's own, or the production one.
func (s *setup) fetcher() webhook.Doer {
	if s.oauthFetcher != nil {
		return s.oauthFetcher
	}
	return oauthclients.NewFetcher()
}

// provideReceiver gives the injector the delivery client of WithWebhookReceiver, when one is set.
func (s *setup) provideReceiver(t *testing.T, injector do.Injector) {
	t.Helper()
	if s.receiver == "" {
		return
	}
	to, err := url.Parse(s.receiver)
	require.NoError(t, err, "parse the webhook receiver")
	allow, err := webhook.ParseAllowlist(to.Host)
	require.NoError(t, err, "allow the webhook receiver")
	do.OverrideValue(injector, app.DeliveryClient{Doer: redirectedDoer{to: to, next: webhook.NewClientAllowing(webhook.DeliveryTimeout, allow)}})
}

// redirectedDoer sends a request to another host and port, through next.
type redirectedDoer struct {
	to   *url.URL
	next webhook.Doer
}

func (d redirectedDoer) Do(req *http.Request) (*http.Response, error) {
	moved := req.Clone(req.Context())
	moved.URL.Scheme, moved.URL.Host, moved.Host = d.to.Scheme, d.to.Host, d.to.Host
	return d.next.Do(moved)
}

// WithProviderExecutor routes provider execution to a fixture.
func WithProviderExecutor(executor providerexec.Executor) Option {
	return func(s *setup) { s.providerExecutor = executor }
}

// WithOAuthFetcher replaces the client that downloads OAuth Client ID Metadata Documents, so a
// test serves a document from an httptest TLS server (the production client refuses loopback).
func WithOAuthFetcher(f webhook.Doer) Option { return func(s *setup) { s.oauthFetcher = f } }

// WithoutSystemSender runs the Instance with no outbound mail, so it has no System sender
// for a Test send to fall back to (ADR 0041).
func WithoutSystemSender() Option {
	return func(s *setup) { s.cfg.SystemEmailProvider, s.cfg.SystemEmailCredentials = "", "" }
}

// WithSystemSenderWithoutFrom gives the Instance a System sender that names no From of its own,
// which a Test send must refuse rather than send with an empty From.
func WithSystemSenderWithoutFrom() Option { return func(s *setup) { s.noSystemFrom = true } }

// WithRunningVersion sets the version the Instance's Release check compares against, so a
// test runs as a release build ("0.1.0") instead of the "dev" test build.
func WithRunningVersion(v string) Option { return func(s *setup) { s.build.Version = v } }

// WithRunningBuild sets the whole build the Instance runs: its version, commit and date.
func WithRunningBuild(b buildinfo.Info) Option { return func(s *setup) { s.build = b } }

// WithSNSCertificates replaces where the `ses` adapter gets its signing certificate (the
// test certificate by default), so a test makes the fetch fail.
func WithSNSCertificates(c sharedses.Certificates) Option { return func(s *setup) { s.certs = c } }

// DuringCustomerSend runs a provider action before it returns its acceptance to the sender.
func DuringCustomerSend(f func()) Option { return func(s *setup) { s.duringCustomerSend = f } }

// WithFirstRun builds the Instance as it is before anyone has signed up: every fixture table is
// emptied but the Staff members', so there is no User, Workspace or Sign-up item, and a test of what
// a first run does (sign-up is open whatever the switch) asks the real thing.
func WithFirstRun() Option { return WithFirstRunKeeping() }

// WithFirstRunKeeping is WithFirstRun that leaves the named fixture files (users.yml) as they are,
// for a test that needs an Instance with none of the Operator's configuration (no sign-up items, no
// Workspaces) but the rows of the files it names, read by a fixture User.
func WithFirstRunKeeping(files ...string) Option {
	return func(s *setup) {
		s.firstRun = func(txDB *sql.DB, cfg *config.Config, dir string) error {
			return emptyFixtures(txDB, cfg, dir, files...)
		}
	}
}

// WithDefaultSendCap builds the Instance with a default Send cap of perDay messages per rolling 24
// hours already stored (ADR 0146), as a Staff member set it before the test begins. The default is the
// Instance's one row, which a shared fixture would hand to every test that creates a Workspace, so
// the option loads it for the tests that start from it; a test of the change itself makes it through
// the console.
func WithDefaultSendCap(perDay int) Option {
	return func(s *setup) {
		s.defaultSendCap = func(txDB *sql.DB) error { return storeDefaultSendCap(txDB, perDay) }
	}
}

// WithStoredRelease builds the Instance with a newer release already stored by its Release check
// (the bare version, checked at the fixture time), as the check left it before the test begins. The
// Instance's one row is every test's, so a shared fixture cannot hold a newer release; a test of the
// check itself runs it.
func WithStoredRelease(version string) Option {
	return func(s *setup) {
		s.instanceSeeds = append(s.instanceSeeds, func(txDB *sql.DB) error {
			// raw sql: the Instance's one row is a shared fixture; a stored release would reach every test.
			_, err := txDB.ExecContext(context.Background(), `UPDATE instance_state SET latest_release = $1, latest_release_checked_at = now() WHERE id = 1`, version)
			return err
		})
	}
}

// WithTelemetryStoredOff builds the Instance with the Owner's telemetry choice already stored as
// off, as the in-app switch left it before the test begins (the fixture row stores it on).
func WithTelemetryStoredOff() Option {
	return func(s *setup) {
		s.instanceSeeds = append(s.instanceSeeds, func(txDB *sql.DB) error {
			// raw sql: the Instance's one row is a shared fixture; a stored off would reach every test.
			_, err := txDB.ExecContext(context.Background(), `UPDATE instance_state SET telemetry_enabled = false WHERE id = 1`)
			return err
		})
	}
}

// WithSignUpOpen builds the Instance with its sign-up switch already opened by a Staff member
// (ADR 0237), whatever the Mode defaults to. A test of the switch itself sets it through the console.
func WithSignUpOpen() Option {
	return func(s *setup) {
		s.instanceSeeds = append(s.instanceSeeds, func(txDB *sql.DB) error {
			// raw sql: the switch row is made by the first change; a fixture row would open sign-up for every test.
			_, err := txDB.ExecContext(context.Background(), `INSERT INTO sign_up_setting (id, choice, created_at, updated_at) VALUES (1, 'open', now(), now()) ON CONFLICT (id) DO UPDATE SET choice = 'open'`)
			return err
		})
	}
}

// seedInstance applies the options that change the Instance's rows before the env is built: the
// first run's emptied fixtures (WithFirstRun) and a stored default Send cap (WithDefaultSendCap).
func (s *setup) seedInstance(t *testing.T, txDB *sql.DB, cfg *config.Config) {
	t.Helper()
	if s.firstRun != nil {
		require.NoError(t, s.firstRun(txDB, cfg, t.TempDir()))
	}
	if s.defaultSendCap != nil {
		require.NoError(t, s.defaultSendCap(txDB), "store the default Send cap")
	}
	for _, seed := range s.instanceSeeds {
		require.NoError(t, seed(txDB), "store the Instance state")
	}
}

// storeDefaultSendCap stores the default of perDay messages in the one row the default has. Like
// emptyFixtures it opens with a background context: Setup has none to pass, and WithDefaultSendCap only
// names the function.
func storeDefaultSendCap(txDB *sql.DB, perDay int) error {
	// raw sql: the fixture library loads YAML for every test, and a stored default would reach all of them; the row is made for this one Setup.
	_, err := txDB.ExecContext(context.Background(), `INSERT INTO default_send_cap (id, per_day, created_at, updated_at) VALUES (1, $1, now(), now())`, perDay)
	return err
}

// Committed builds the same Instance over a database of the test's own (RealDB) whose writes
// really commit, for a test that cannot ride the rolled-back transaction: transactions that meet
// (the races of ADR 0099, run with QueueBehindWorkspaceLock, QueueBehindKey, HoldOpen and
// QueueBehind), a river runtime, code that opens its own connection. Everything else about the
// env is the same: the modules (Module), the actors, PerformEnqueuedJobs, Feed. It costs a clone of
// the database, ten times a rolled-back test, so only such a test takes it.
func Committed() Option { return func(s *setup) { s.database = RealDBURL } }

// CommittedOn is Committed over the database at databaseURL, a clone the test made with RealDBURL: for a
// test whose other process (the Analytics store, ADR 0347) reads the same database through its own
// connection, or whose second Setup is the Instance restarted on what the first one wrote.
func CommittedOn(databaseURL string) Option {
	return func(s *setup) { s.database = func(*testing.T) string { return databaseURL } }
}

// WithFixtureDataset is Committed over a database that also holds an opt-in fixture dataset, loaded
// once per process.
func WithFixtureDataset(name string) Option {
	return func(s *setup) {
		s.database = func(t *testing.T) string {
			t.Helper()
			return cloneURL(t, datasetDB(t, name))
		}
	}
}

// committedConns is the pool of a committed env: enough for the writers of a race to wait side by
// side while the lock's holder and the race's own queries of the server keep theirs.
const committedConns = 16

// WithoutLicense builds the core alone, as a self-host without a License key runs it. Setup's
// default is the core with the `staff` feature granted, which the saas Mode needs.
func WithoutLicense() Option { return WithGrant(app.EditionGrant{}) }

// WithGrant builds the core with what an Edition grants and none of its parts, for a test of what
// the core does with a License feature.
func WithGrant(grant app.EditionGrant) Option { return WithEdition(grants(grant), nil) }

// WithEdition builds the Instance with an Edition, as app.WithEdition does. workers adds the workers
// of the Edition's jobs, which PerformEnqueuedJobs works beside the core's; nil adds none.
func WithEdition(edition app.Edition, workers func(do.Injector, Workers)) Option {
	return func(s *setup) { s.edition, s.editionWorkers = edition, workers }
}

// WithEditionOverride replaces services the Instance's Edition registered, whichever option gave the
// Edition. A Setup takes one: the last replaces the others.
func WithEditionOverride(override func(do.Injector)) Option {
	return func(s *setup) { s.editionOverride = override }
}

// grants is an Edition that switches grant on and adds no part of its own.
func grants(grant app.EditionGrant) app.Edition {
	return func(i do.Injector) { do.OverrideValue(i, grant) }
}

// staffGrant is the default Edition of a test Instance.
var staffGrant = grants(app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseStaff}})

// WithoutStaffSecret builds the instance without SPHERICON_STAFF_JWT_SECRET, so the Staff
// sign-in is off. It needs WithoutLicense: the `staff` feature refuses to start without it.
func WithoutStaffSecret() Option { return func(s *setup) { s.cfg.StaffJWTSecret = "" } }

// WithComplaintRateFloor sets the fewest counted deliveries in a window for the Complaint rate
// to be defined (ADR 0185), so a test crosses the floor with a handful of Events.
func WithComplaintRateFloor(n int) Option { return func(s *setup) { s.cfg.ComplaintRateFloor = n } }

// WithMode runs the test Instance in a Mode, with every setting the Mode decides.
func WithMode(m config.Mode) Option { return func(s *setup) { s.cfg.ApplyMode(m) } }

// WithConfig edits a private copy of the test config before the server is built.
func WithConfig(edit func(*config.Config)) Option { return func(s *setup) { edit(s.cfg) } }

// WithClock replaces the clock of the Instance (app.Clock: session expiry, the login delay,
// holds, second factors, the Outbound send's Provider limit and claim lease, the open and click
// stamps, an Enrollment's waits, the Automation report's period, …), so a test freezes or advances
// time instead of sleeping.
func WithClock(now func() time.Time) Option { return func(s *setup) { s.now = now } }

// newSetup applies the options, then lets Earlier hold back whatever clock they left.
func newSetup(cfg *config.Config, opts []Option) *setup {
	st := &setup{cfg: cfg, edition: staffGrant, now: time.Now, build: buildinfo.Current(), holds: newProviderHolds(), clockHeldBack: new(atomic.Int64),
		// The test's clock stands, so a send goes on at once instead of waiting for its slot.
		slotWait: func(context.Context, time.Duration) error { return nil }}
	for _, opt := range opts {
		opt(st)
	}
	clock := st.now
	st.now = func() time.Time { return clock().Add(-time.Duration(st.clockHeldBack.Load())) }
	return st
}

// WithRateLimits turns the rate limits on with the given (small) budgets. Without
// it every limit is 0 (disabled), so tests never throttle each other; limiters
// are per Setup, so budgets never leak between tests either.
func WithRateLimits(limits config.RateLimits) Option {
	return func(s *setup) { s.cfg.RateLimits = limits }
}

// newStaffSecret is the secret Staff member sessions are signed with in a test env: random
// and its own, never the site's.
func newStaffSecret() string { return rand.Text() + rand.Text() }

// testConfig is a private copy of the baseline config for one test. The test Instance has the `staff`
// feature, so the harness runs in the saas Mode and the existing tests keep the gates the SaaS has
// on (verification, the Sign-up survey); a test of selfhosted says so with WithMode (ADR 0060).
func testConfig(base *config.Config) config.Config {
	cfg := *base
	cfg.ApplyMode(config.ModeSaaS)
	cfg.RateLimits = config.RateLimits{}
	cfg.TrackingCNAMETarget = TrackingCNAMETarget
	// Uploaded pictures go to a bucket in memory, a new one for each test's Instance, which holds the
	// fixture Images' files (fixtureStorage); a test of an Instance without storage clears it with
	// WithConfig.
	cfg.BlobURL = "mem://"
	// Every in-memory request comes from httptest's address, 192.0.2.1 (ProxyAddr: ServeHandler sets
	// it on a request that has none, and the actors' transport does): the harness stands where the
	// Instance's reverse proxy stands, so a test's X-Forwarded-For is believed (ADR 0175).
	cfg.TrustedProxyCIDRs = []netip.Prefix{netip.MustParsePrefix(ProxyAddr + "/32")}
	return cfg
}

// Setup builds the test Instance from the production container (app.Container) over the test's
// own transaction. What differs from production is configuration, set here and by the Options,
// and the seams the container names, replaced here: the clock, the database, the License, the
// password hasher, the mail senders and the provider catalog, DNS, the job queue (run inline),
// the Inbound adapters' certificates, the Private Relay list, the OAuth fetcher and the Sign-in providers.
func Setup(t *testing.T, opts ...Option) *TestEnv {
	t.Helper()
	proc, err := process()
	require.NoError(t, err, "init test baseline")

	cfg := testConfig(proc.cfg)
	cfg.StaffJWTSecret = newStaffSecret()
	st := newSetup(&cfg, opts)

	// All queries ride the SAME transaction (the cleaner limits the pool to one
	// connection); it is rolled back when the test ends. The bus opens a nested (savepoint)
	// transaction on it, so producer writes, Event rows and the jobs queued in a bus
	// transaction roll back with the test; no worker runs them. A committed env rides a database
	// of its own instead, dropped when the test ends, whose pool lets transactions meet.
	var txDB *sql.DB
	if st.database == nil {
		txDB = proc.cleaner.DB(t)
	} else {
		cfg.DatabaseURL = st.database(t)
		txDB, err = sql.Open("pgx", cfg.DatabaseURL)
		require.NoError(t, err)
		t.Cleanup(func() { cleanup.Close(txDB, "committed env") })
		txDB.SetMaxOpenConns(committedConns)
	}

	st.seedInstance(t, txDB, &cfg)

	// Captured sends of the jobs tests work at once, for assertions.
	systemMail := &CapturingSender{}
	customerMail := &CapturingSender{duringSend: st.duringCustomerSend}
	systemSender := st.systemSender(&cfg, systemMail)
	// The `ses` adapter checks an SNS signature against the test certificate, so a test posts a
	// notification signed offline; confirmations are recorded, never fetched. A test with
	// certificates of its own checks against them.
	var certs sharedses.Certificates = &testCertificates{}
	if st.certs != nil {
		certs = st.certs
	}
	oauthFetcher := st.fetcher()
	fakeSES := &FakeSES{}
	botAPI := telegramtest.New(t)
	fakeSMS := newFakeSMS()
	fakeMeta := newFakeMeta(t)
	cfg.ProviderOptions = offlineProviderOptions(t, botAPI.URL(), fakeMeta.url())
	relay, confirmations := &FakeRelayRanges{}, &Confirmations{}

	injector := app.Container(&cfg)
	st.edition(injector)
	if st.editionOverride != nil {
		st.editionOverride(injector)
	}
	st.provideEnvironment(injector)
	do.OverrideValue(injector, app.Database{DB: txDB})
	do.OverrideValue(injector, Passwords())
	if !st.useSystemMailProvider {
		do.OverrideValue(injector, app.SystemSender{EmailSender: systemSender})
	}
	st.wireProviderCatalog(t, injector, &cfg, fakeSES, fakeSMS, certs)
	systemSender = do.MustInvoke[app.SystemSender](injector).EmailSender
	st.provideDNS(injector)
	do.OverrideValue[privaterelayranges.Source](injector, relay)
	do.Override(injector, fixtureStorage)
	do.OverrideValue(injector, migrated)
	// No error-page button that runs the migrations: it would migrate the process's database from
	// under the test's transaction.
	do.OverrideValue[apisite.Migrations](injector, nil)
	do.OverrideValue(injector, app.OAuthFetcher{Doer: oauthFetcher})
	st.provideReceiver(t, injector)
	do.OverrideValue(injector, st.signinEndpoints)
	if st.turnstileURL != "" {
		do.OverrideValue(injector, st.turnstileURL)
	}
	do.OverrideValue[integrations.Confirmer](injector, confirmations)
	do.OverrideValue(injector, st.slotWait)
	// A Workspace's mail lands in CustomerMail unless its Integration is a Test inbox
	// or the test exercises the real dispatch path over an offline executor.
	if !st.workspaceMailThroughExecutor {
		do.Override(injector, func(i do.Injector) (outboundmessages.Senders, error) {
			return inboxResolver{fixed: fixedResolver{sender: customerMail}, real: do.MustInvoke[*messaging.Resolver](i)}, nil
		})
	}

	// The job queue's UI is River UI's own; a test reaches a stand-in through the Staff session
	// guard (JobsUIStub).
	do.OverrideValue(injector, &app.JobsUI{Handler: JobsUIStub})

	handler, err := do.Invoke[app.Handler](injector)
	require.NoError(t, err, "build server")
	// The container closes the bucket; the test's Instance is not shut down whole, since its
	// database is the cleaner's.
	t.Cleanup(func() { cleanup.Report("close the test storage", do.Shutdown[app.Storage](injector)) })
	internal, err := do.Invoke[app.InternalHandler](injector)
	require.NoError(t, err, "build internal handler")
	// Every live event the test publishes is handed to the harness's recorder too, so
	// QueuedEnvelopes sees it whether or not a consumer of the application wants it.
	do.MustInvoke[*events.Bus](injector).UseConsumers(recorder)

	// The workers PerformEnqueuedJobs works the queued jobs with, against the capturing senders,
	// so a test asserts the real effect.
	workers := func(tb testing.TB) performers {
		tb.Helper()
		client := do.MustInvoke[*ent.Client](injector)
		unscoped := do.MustInvoke[*ent.Unscoped](injector)
		cfg := workerConfig(injector)
		p := performers{}
		add(tb, p, txDB, cfg, jobs.NewSendNoticeWorker(systemSender, do.MustInvoke[app.Clock](injector)))
		add(tb, p, txDB, cfg, jobs.NewSendNotifyNoticeWorker(unscoped, systemSender))
		add(tb, p, txDB, cfg, jobs.NewDeliverStaffInvitationWorker(do.MustInvoke[*staffmembers.Module](injector)))
		addScheduled(tb, p, txDB, client, injector)
		// The consumers of the domain events (ADR 0101).
		add(tb, p, txDB, cfg, jobs.NewOrderEventWorker(client, do.MustInvoke[*orderrecording.UseCase](injector)))
		addResultCreditWorkers(tb, p, txDB, cfg, injector, client)
		add(tb, p, txDB, cfg, jobs.NewProcessBusinessEventDeliveryWorker(unscoped, do.MustInvoke[*businesseventintake.Module](injector)))
		add(tb, p, txDB, cfg, jobs.NewSweepStreamReconciliationsWorker(unscoped, do.MustInvoke[*connections.Module](injector), do.MustInvoke[app.Clock](injector)))
		add(tb, p, txDB, cfg, &jobs.QueueStreamReconciliationWorker{})
		addStreamImportWorkers(tb, p, txDB, cfg, injector, unscoped)
		addAdAudienceWorkers(tb, p, txDB, cfg, injector, unscoped)
		add(tb, p, txDB, cfg, jobs.NewBroadcastUnsubscribeEventWorker(client, do.MustInvoke[*broadcasts.Module](injector)))
		add(tb, p, txDB, cfg, jobs.NewMessageObservationWorker(client, do.MustInvoke[*messageobservation.UseCase](injector)))
		add(tb, p, txDB, cfg, jobs.NewDeleteImageFilesWorker(do.MustInvoke[*images.Module](injector)))
		add(tb, p, txDB, cfg, jobs.NewSendConfirmationWorker(client, do.MustInvoke[*confirmationrequests.Module](injector)))
		add(tb, p, txDB, cfg, jobs.NewSendPreferenceWorker(client, do.MustInvoke[*preferencerequests.Module](injector)))
		add(tb, p, txDB, cfg, jobs.NewTrackingWithdrawalWorker(client, do.MustInvoke[*trackingwithdrawal.UseCase](injector)))
		add(tb, p, txDB, cfg, jobs.NewWithdrawUngrantedWorker(client, do.MustInvoke[*trackingwithdrawal.UseCase](injector)))
		add(tb, p, txDB, cfg, jobs.NewInstanceActivityEventWorker(do.MustInvoke[*instanceactivity.UseCase](injector)))
		add(tb, p, txDB, cfg, jobs.NewNoticeEventWorker(unscoped, do.MustInvoke[*noticedelivery.Module](injector), systemSender, do.MustInvoke[*events.Registry](injector)))
		add[recordedArgs](tb, p, txDB, cfg, recordedWorker{})
		addWebhookWorkers(tb, p, txDB, cfg, injector)
		add(tb, p, txDB, cfg, jobs.NewEvaluateTriggerWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*automations.StepExecution](injector)))
		// The Steps of the Enrollments the trigger makes, so a test follows a chain of Automations
		// through the jobs that carry it.
		add(tb, p, txDB, cfg, jobs.NewRunStepWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*automations.StepExecution](injector)))
		// The date scheduler's tick and the decision it queues per Automation (ADR 0126).
		add(tb, p, txDB, cfg, jobs.NewPeriodicWorker[jobs.DateTickArgs](jobs.Deps{Unscoped: do.MustInvoke[*ent.Unscoped](injector), Automations: do.MustInvoke[*automations.Module](injector)}))
		add(tb, p, txDB, cfg, jobs.NewDecideOccurrencesWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*automations.StepExecution](injector)))
		add(tb, p, txDB, cfg, jobs.NewEvaluateRulesWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*rules.Module](injector)))
		// The Actions of the Firings the evaluation makes, so a chain runs through a Rule too.
		add(tb, p, txDB, cfg, jobs.NewRunRuleActionsWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*rules.Module](injector),
			do.MustInvoke[*automations.StepExecution](injector), do.MustInvoke[*unsubscriberecording.Hand](injector)))
		if st.editionWorkers != nil {
			st.editionWorkers(injector, Workers{tb: tb, performers: p, db: txDB, cfg: cfg})
		}
		return p
	}

	env := &TestEnv{
		AppURL:        cfg.AppURL.String(),
		clockHeldBack: st.clockHeldBack,
		DB:            do.MustInvoke[*ent.Client](injector),
		Unscoped:      do.MustInvoke[*ent.Unscoped](injector),
		SQLDB:         txDB,
		holds:         st.holds,
		Bus:           do.MustInvoke[*events.Bus](injector),
		Server:        handler.Handler,
		Internal:      internal.Handler,
		Tracker:       do.MustInvoke[*messagetoken.Tracker](injector),
		Cipher:        do.MustInvoke[*secrets.Cipher](injector),
		buildWorkers:  workers,
		riverClient:   RiverClientOn(t, txDB),
		injector:      injector,
		committed:     st.database != nil,
		SystemMail:    systemMail,
		CustomerMail:  customerMail,
		SES:           fakeSES,
		Telegram:      botAPI,
		SMS:           fakeSMS,
		Meta:          fakeMeta,
		PrivateRelay:  relay,
		Confirmations: confirmations,
	}
	fakeMeta.serve = env.Serve
	// The Notices a request's events call for are sent by the time a test reads them.
	env.tb = t
	systemMail.pending = env.performMail
	return env
}

// CapturingSender is a messaging.EmailSender that records sends for assertions.
// SetErr makes Send fail — used to drive the send-path error branches
// (e.g. the verified-domain gate) that the real providers are stubbed out of.
type CapturingSender struct {
	duringSend func()
	mu         sync.Mutex
	sent       []messaging.EmailMessage
	err        error

	// pending works the Notices' jobs waiting in the queue before a read, so a test reads the mail
	// its request queued as sent (SystemMail); nil for a sender no job sends through.
	pending func()
}

// SetErr makes subsequent Send calls fail with err (nil clears it).
func (s *CapturingSender) SetErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

// DefaultFrom is the integration-configured sender the fixtures' default
// integration uses; its domain (codebasics.dev) is a verified Sending domain, so
// sends without an explicit From pass Outbound send's domain gate (ADR 0010).
func (s *CapturingSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*CapturingSender)(nil)

func (s *CapturingSender) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	if s.duringSend != nil {
		s.duringSend()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return messaging.Receipt{}, s.err
	}
	s.sent = append(s.sent, msg)
	return messaging.Receipt{MessageID: fmt.Sprintf("<test-%d@sphericon.test>", len(s.sent))}, nil
}

// Messages returns a copy of the captured sends, once the Notices' jobs waiting in the queue have run.
func (s *CapturingSender) Messages() []messaging.EmailMessage {
	if s.pending != nil {
		s.pending()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]messaging.EmailMessage(nil), s.sent...)
}

// To is the captured sends to address, as Messages reads them.
func (s *CapturingSender) To(address string) []messaging.EmailMessage {
	return lo.Filter(s.Messages(), func(m messaging.EmailMessage, _ int) bool { return m.To == address })
}

// SystemFrom is the From address of the test Instance's System sender.
const SystemFrom = "noreply@sphericon.test"

// systemSender is the System sender over mail, nil where cfg configures none.
func (s *setup) systemSender(cfg *config.Config, mail *CapturingSender) messaging.EmailSender {
	switch {
	case !cfg.SystemMailConfigured():
		return nil
	case s.noSystemFrom:
		return struct{ messaging.EmailSender }{mail}
	}
	return systemMailFrom{mail}
}

// systemMailFrom is the System sender over the capturing system mail: it sends from SystemFrom,
// where the capturing sender itself defaults to a Workspace's verified domain.
type systemMailFrom struct{ *CapturingSender }

func (systemMailFrom) DefaultFrom() (address emailaddress.Address, name string) {
	return SystemFrom, "sphericon"
}

var _ messaging.DefaultFromer = (*systemMailFrom)(nil)

// fixedResolver returns the same capturing sender for any Integration row. It answers
// messaging.ErrNoProvider for none only as production's Resolver does; the hold of a Workspace with
// no Integration is decided by the Send route before a sender is asked.
type fixedResolver struct{ sender messaging.EmailSender }

func (r fixedResolver) EmailSender(_ context.Context, _ *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	if integ == nil {
		return nil, messaging.ErrNoProvider
	}
	return r.sender, nil
}

// inboxResolver is the capturing sender for every Workspace, except one whose default email
// Integration is a Test inbox: that one is resolved as in production (the real Resolver over the
// harness catalog, its Captured messages written to the database), so a Test inbox scenario sends
// through the real provider while every other test keeps the capturing sender.
type inboxResolver struct {
	fixed fixedResolver
	real  *messaging.Resolver
}

func (r inboxResolver) EmailSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	if integ != nil && integ.ConnectionID == nil {
		// No Connection: the real Resolver knows from the manifest whether it is a Built-in provider's.
		return r.real.EmailSender(ctx, s, integ)
	}
	if integ != nil && integ.InboundAdapter != nil {
		// The real sender sets the headers its Provider's callbacks echo (ADR 0319); the captured
		// message carries them too, so a test reads the mail as the relay receives it.
		if provider, err := r.real.EmailSender(ctx, s, integ); err == nil {
			return echoingSender{EmailSender: r.fixed.sender, echo: messaging.EchoOf(provider)}, nil
		}
	}
	return r.fixed.EmailSender(ctx, s, integ)
}

// echoingSender is the capturing sender with the echo headers of the sender it stands in for.
type echoingSender struct {
	messaging.EmailSender

	echo messaging.EchoHeaders
}

func (s echoingSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.Echo = s.echo
	return s.EmailSender.Send(ctx, msg)
}

func (s echoingSender) DefaultFrom() (address emailaddress.Address, name string) {
	return messaging.EffectiveFrom(s.EmailSender, "", "")
}

var _ messaging.DefaultFromer = echoingSender{}

// Transport returns an ogen http.Client that dispatches in-memory to the
// server (no socket). Pass it via the generated client's WithClient option so
// the typed client builds URLs and encodes/decodes DTOs for you. extraHeaders
// are applied to every request (e.g. x-collect-key).
func (env *TestEnv) Transport(extraHeaders map[string]string) ht.Client {
	return injectClient{handler: env.Server, headers: extraHeaders}
}

// InternalTransport is Transport for the internal listener's handler (env.Internal).
func (env *TestEnv) InternalTransport() ht.Client { return injectClient{handler: env.Internal} }

// injectClient serves each request straight from handler with headers set, as an ogen client
// (Do) and as an http.RoundTripper (the MCP client's). The request comes from addr, ProxyAddr when
// it is empty.
type injectClient struct {
	handler http.Handler
	headers map[string]string
	addr    string
}

func (c injectClient) Do(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if c.addr != "" {
		r.RemoteAddr = net.JoinHostPort(c.addr, "1234")
	}
	for k, v := range c.headers {
		r.Header.Set(k, v)
	}
	return ServeHandler(c.handler, r).Result(), nil
}

func (c injectClient) RoundTrip(r *http.Request) (*http.Response, error) { return c.Do(r) }

// newCleaner is a Cleaner of a database of the process's own, leased next to the one at dsn and
// cloned from a template that holds the schema and the fixtures (postgres.WithTemplate of
// dbcleaner), so packages run in parallel without sharing rows or locks.
func newCleaner(dsn string, cfg *config.Config, opts ...dbcleaner.Option) *dbcleaner.Cleaner {
	return dbcleaner.New(dbcleanerpg.Dialect(dbcleanerpg.WithTemplate(fixturesTemplate{cfg: cfg})), dsn, opts...)
}

// fixturesTemplate is the pgtestdb.Migrator that builds the templates the worker databases are
// cloned from: the migrated schema with the fixtures loaded, once per test run. Loading them was
// the most of a test process's start (1.4 s of about 3600 rows, in each of a hundred packages),
// and a clone costs some 50 ms.
type fixturesTemplate struct {
	cfg *config.Config
}

// Hash digests everything that decides what a template holds: the migrations, which are the only
// thing that creates the schema (an ent/schema edit shows up here once `mise run db:generate` has
// written its migration), the fixtures, and the instant of the test run their relative dates count
// from, so each run builds a template of its own. The names are hashed relative to their
// directories, so a checkout's location does not matter.
func (fixturesTemplate) Hash() (string, error) {
	at, err := runInstant()
	if err != nil {
		return "", err
	}
	parts := []string{at.Format(time.RFC3339Nano)}
	for _, dir := range []string{"migrations", "fixtures"} {
		sum, err := dirhash.HashDir(filepath.Join(ProjectRoot(), dir), dir, dirhash.Hash1)
		if err != nil {
			return "", err
		}
		parts = append(parts, sum)
	}
	return strings.Join(parts, " "), nil
}

// Migrate applies the embedded migrations to an empty database, the same files the same way
// (goose) that production gets, so the app schema and river's tables come from them, and loads the
// fixtures dated from the test run's instant.
func (t fixturesTemplate) Migrate(ctx context.Context, sqlDB *sql.DB, _ pgtestdb.Config) error {
	return migrateFixtures(ctx, sqlDB, t.cfg)
}

func migrateFixtures(ctx context.Context, sqlDB *sql.DB, cfg *config.Config, datasets ...string) error {
	if _, err := db.Migrate(ctx, sqlDB); err != nil {
		return err
	}
	cipher, err := secrets.NewCipher(cfg.EncryptionKey)
	if err != nil {
		return err
	}
	at, err := runInstant()
	if err != nil {
		return err
	}
	return fixtures.LoadAt(ctx, sqlDB, cipher, filepath.Join(ProjectRoot(), "fixtures"), at, datasets...)
}

// runInstant is the instant the fixtures of this test run are dated from, which the test database
// task wrote on the shared test database before go test started (fixtures.MarkRun). Every process
// of the run reads the same one, so the template they clone is built once and a row's calendar day
// is the same in every database of the run.
var runInstant = sync.OnceValues(func() (time.Time, error) {
	shared, err := sharedDatabaseURL()
	if err != nil {
		return time.Time{}, err
	}
	admin, err := sql.Open("pgx", shared)
	if err != nil {
		return time.Time{}, err
	}
	defer cleanup.Close(admin, "run instant")
	return fixtures.RunInstant(context.Background(), admin)
})

// FixturesNow is the instant the fixtures' relative dates count from, the start of the test run: a
// row dated '{{daysAgo 3}}' fell on the UTC date of FixturesNow less three days. A test that
// expects the day a fixture row falls on computes it from here, never from time.Now(): the run may
// have passed midnight since its fixtures were loaded.
func (env *TestEnv) FixturesNow() time.Time {
	at, err := runInstant()
	require.NoError(env.tb, err, "the test run's instant")
	return at
}

// migrated is the schema watch of the test server: every test database is cloned from the
// migrated template, so none is ever behind. The guard's own answers are tested on it directly
// (internal/server), and asking the database for every test cost a query each.
var migrated = db.WatchSchema(func(context.Context) (int, error) { return 0, nil }, time.Now)

// workerConfig is the worker client's river configuration over the container's Workspaces and the
// hook of the orders job.
func workerConfig(injector do.Injector) *river.Config {
	return jobs.WorkerConfig(do.MustInvoke[*workspaces.Module](injector),
		jobs.NewOrderReactions(do.MustInvoke[*ent.Client](injector), do.MustInvoke[*events.Bus](injector)))
}

// addScheduled registers the workers of the scheduled work a test runs: the Integration quota
// refresh, the release of a deleted Telegram bot's webhook, the Sending domain check, the
// prune of the tracking attempts, the CSV import's run with its hourly sweep and the check of a run's job it queues (ADR 0138), the daily
// prunes of the receipts of external facts (ADR 0215) and of the Frequency cap's count rows (ADR
// 0178), and the Mailbox providers' lookup (ADR 0185).
func addScheduled(tb testing.TB, p performers, sqlDB *sql.DB, client *ent.Client, injector do.Injector) {
	tb.Helper()
	cfg := workerConfig(injector)
	add(tb, p, sqlDB, cfg, jobs.NewSweepConnectionSettingsWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*integrations.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewRefreshConnectionQuotaWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*integrations.EmailProvider](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewReleaseWebhookWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*integrations.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewReleaseAccountCallbackWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*integrations.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewVerifySendingDomainWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*sendingdomains.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewReadSendingDomainEnvelopeWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*sendingdomains.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewRunSegmentErasureWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*contacterasure.UseCase](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewRunContactImportWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*contactimports.Module](injector), do.MustInvoke[app.Clock](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewTagBatchWorker(do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*contacts.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewSweepContactImportsWorker(do.MustInvoke[*contactimports.Module](injector), do.MustInvoke[*ent.Unscoped](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewRecoverContactImportWorker(do.MustInvoke[*contactimports.Module](injector), do.MustInvoke[*ent.Unscoped](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.AttentionTickArgs](jobs.Deps{Unscoped: do.MustInvoke[*ent.Unscoped](injector), Endpoints: do.MustInvoke[*webhookendpoints.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewObserveAttentionWorker(client, do.MustInvoke[*needsattentionreport.UseCase](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneBusinessEventDeliveriesArgs](jobs.Deps{EventDeliveries: do.MustInvoke[*businesseventdeliveries.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneEventSourceIdentifiesArgs](jobs.Deps{EventSources: do.MustInvoke[*eventsources.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneTrackingAttemptsArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Clock: do.MustInvoke[app.Clock](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneWebhookAttemptsArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Endpoints: do.MustInvoke[*webhookendpoints.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneWebhookDeliveriesArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Endpoints: do.MustInvoke[*webhookendpoints.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneReceiptsArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Clock: do.MustInvoke[app.Clock](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneSyncRunsArgs](jobs.Deps{Unscoped: do.MustInvoke[*ent.Unscoped](injector), Connections: do.MustInvoke[*connections.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneIdempotencyKeysArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Idempotency: do.MustInvoke[*idempotencykeys.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneFrequencyCountsArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), FrequencyCaps: do.MustInvoke[*frequencycap.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneAnalyticsRemovalsArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), AnalyticsStore: do.MustInvoke[*analyticsstore.Pruner](injector)}))
	// The daily prunes of the Captured messages, the Unverified Users, the Passkey challenges and the
	// Start tokens, and the erase of the Workspaces whose deletion is due.
	appCfg := do.MustInvoke[*config.Config](injector)
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneCapturedMessagesArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), CapturedMessages: do.MustInvoke[*capturedmessages.Module](injector), Retention: jobs.Retention{CapturedMessages: appCfg.TestInboxRetention}}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneUnverifiedUsersArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), UnverifiedPrune: do.MustInvoke[*unverifieduserprune.UseCase](injector), Retention: jobs.Retention{UnverifiedUsers: appCfg.UnverifiedUserRetention}}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PrunePasskeyChallengesArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Passkeys: do.MustInvoke[*passkeys.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.PruneStartTokensArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Chats: do.MustInvoke[*bindings.Chats](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.EraseWorkspacesArgs](jobs.Deps{Ent: client, Unscoped: do.MustInvoke[*ent.Unscoped](injector), Deletion: do.MustInvoke[*workspacedeletion.UseCase](injector)}))
	// The Mailbox providers' lookup (ADR 0185), which LookUpMailboxProviders runs.
	add(tb, p, sqlDB, cfg, jobs.NewLookUpRecipientDomainsWorker(do.MustInvoke[*mailboxproviders.Module](injector)))
	// The deliverability warning's tick and the job it fans out into (ADR 0273).
	warnings := do.MustInvoke[*deliverabilitywarning.UseCase](injector)
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.DeliverabilityWarningArgs](jobs.Deps{DeliverabilityWarning: warnings}))
	add(tb, p, sqlDB, cfg, jobs.NewWorkspaceDeliverabilityWarningWorker(warnings))
}

// MailRecipients is the To address of each sent message, in the order they were sent.
func MailRecipients(msgs []messaging.EmailMessage) []string {
	return lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
}

// fixtureStorage provides the image library's storage of a test's Instance, in place of the
// container's own: the bucket of its SPHERICON_BLOB_URL, holding the files of the fixture Images,
// as their rows say it does. None without the setting. Like the container's provider it takes no
// context and opens with a background one: Setup, which has none to pass, only names it, so a test
// that holds a context is not asked to pass one to Setup (contextcheck).
func fixtureStorage(i do.Injector) (app.Storage, error) {
	cfg := do.MustInvoke[*config.Config](i)
	ctx := context.Background()
	bucket, err := blobstore.Open(ctx, cfg.BlobURL, cfg.Replicas)
	if err != nil || bucket == nil {
		return app.Storage{}, err
	}
	err = fixtures.StoreFiles(ctx, bucket, filepath.Join(ProjectRoot(), "fixtures", "images"))
	if err != nil {
		cleanup.Close(bucket, "the test storage")
		return app.Storage{}, fmt.Errorf("store the fixture files: %w", err)
	}
	return app.Storage{Bucket: bucket}, nil
}

// emptyFixtures loads the fixture library over txDB with every fixture table of the project empty
// but the Staff members' (WithFirstRun): the library replaces the contents of each table a file
// names, so an empty file empties it, written into the empty directory. Like fixtureStorage it opens with a background context:
// Setup has none to pass, and a test that holds one is not asked to pass it (contextcheck): WithFirstRun only names it, as fixtureStorage is named.
func emptyFixtures(txDB *sql.DB, cfg *config.Config, empty string, keep ...string) error {
	root := filepath.Join(ProjectRoot(), "fixtures")
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".yml" || strings.HasPrefix(e.Name(), "staff_") {
			continue
		}
		if slices.Contains(keep, e.Name()) {
			continue // a file the library is not given leaves its tables as the full load made them
		}
		if err := os.WriteFile(filepath.Join(empty, e.Name()), []byte("[]\n"), 0o600); err != nil {
			return err
		}
	}
	cipher, err := secrets.NewCipher(cfg.EncryptionKey)
	if err != nil {
		return err
	}
	// txDB is rolled back and its database goes on to the next test and the next package: the
	// sequences, which a rollback does not restore, stay as they are.
	return fixtures.LoadKeepingSequences(context.Background(), txDB, cipher, empty)
}

func offlineProviderOptions(t *testing.T, botURL, metaURL string) string {
	t.Helper()
	options, err := json.Marshal(map[string]map[string]any{
		"telegram": {"apiURL": botURL},
		"meta":     {"endpoint": metaURL},
		"smtp":     {"allowPrivateHosts": true},
	})
	require.NoError(t, err)
	return string(options)
}

// Earlier runs ask with the Instance's clock standing by earlier than it does, whatever clock the env
// has: what ask gets from the server is then by old once it returns. Not for concurrent use.
func (env *TestEnv) Earlier(by time.Duration, ask func()) {
	env.clockHeldBack.Add(int64(by))
	defer env.clockHeldBack.Add(-int64(by))
	ask()
}

// WithLocale runs the Instance in locale (SPHERICON_APP_LOCALE). The language is the process's, so
// the test that asks for it is not parallel, and English is restored when it ends.
func WithLocale(t *testing.T, locale string) Option {
	t.Helper()
	// The language is the process's, set by the app's entry points, which a test does not go through.
	i18n.Configure(locale)
	t.Cleanup(func() { i18n.Configure(string(i18n.English)) })
	return WithConfig(func(c *config.Config) { c.Locale = locale })
}

// WithSlotWait sets how a send waits for its slot under a rate per second: what a test does during
// the wait, or a real wait.
func WithSlotWait(wait outboundmessages.SlotWait) Option {
	return func(s *setup) { s.slotWait = wait }
}
