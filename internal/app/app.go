// Package app composes the application: it registers every singleton in the dependency container
// and starts and stops the servers and the job workers.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/infra/sidelistener"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/usecase/marketingarmingupgrade"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

type App struct {
	Config *config.Config
	// Server is the public listener; nil for the command app.
	Server *sidelistener.Server
	// Metrics is the opt-in Prometheus listener (ADR 0018); nil when SPHERICON_METRICS_ADDR
	// is empty and for the command app.
	Metrics *telemetry.MetricsServer
	// Internal is the opt-in internal listener: the edge's TLS ask (ADR 0038, always) and the
	// service endpoints (ADR 0026, with the `staff` license); nil when SPHERICON_INTERNAL_ADDR
	// is empty and for the command app.
	Internal *sidelistener.Server

	injector       *do.RootScope
	jobs           *jobsClient
	shutdownOnce   sync.Once
	closeOnce      sync.Once
	closeErr       error
	cancel         context.CancelFunc
	jobsStarted    bool // river's Start was attempted: its Stopped channel closes on success and on failure
	done           chan error
	shutdownReport *do.ShutdownReport

	// deferred closes when startOnceMigrated ends; nil unless Start began on a database that had
	// not run its migrations.
	deferred         chan struct{}
	providerPollDone chan struct{}
}

// Option customises how New builds the App.
type Option func(*options)

type options struct {
	listener net.Listener
	clock    Clock
	edition  Edition
	// variables are those the Edition reads (WithEditionVariables).
	variables []string
}

// WithListener makes the App serve on a listener the caller already opened (a free
// port, say). The configured public URL (SPHERICON_APP_URL, the base of unsubscribe, confirm
// and tracking links) and PORT are derived from the listener's address, so the order
// is: open the listener, then New, then Start. The App owns the listener from New on: Close
// closes it, and so does a New that fails.
func WithListener(ln net.Listener) Option {
	return func(o *options) { o.listener = ln }
}

// WithClock supplies the running application's clock to the end-to-end harness.
func WithClock(clock Clock) Option {
	return func(o *options) { o.clock = clock }
}

func optionsOf(opts []Option) options {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// container is the container of cfg with the program's Edition and clock.
func (o options) container(cfg *config.Config) *do.RootScope {
	injector := Container(cfg)
	if o.edition != nil {
		o.edition(injector)
	}
	if o.clock != nil {
		do.OverrideValue(injector, o.clock)
	}
	return injector
}

// New loads the configuration of env and builds the App on it.
func New(env string, opts ...Option) (*App, error) {
	o := optionsOf(opts)
	cfg, err := config.Load(env)
	if err != nil {
		return nil, errors.Join(err, closeListener(o.listener))
	}
	a, err := newApp(cfg, o)
	if err != nil {
		return nil, errors.Join(err, closeListener(o.listener))
	}
	return a, nil
}

// closeListener closes the listener a New that failed was given, so it is not left bound.
func closeListener(ln net.Listener) error {
	if ln == nil {
		return nil
	}
	if err := ln.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("close the listener: %w", err)
	}
	return nil
}

// newApp builds the App over a configuration already loaded (Serve loads it once, for the
// logger and the telemetry too): the container, then every singleton a running server needs,
// so a broken one fails here rather than on the first request.
func newApp(cfg *config.Config, o options) (*App, error) {
	if o.listener != nil {
		own := *cfg
		own.UseListener(o.listener.Addr())
		cfg = &own
	}
	injector := o.container(cfg)
	a, err := buildApp(injector, cfg, o)
	if err != nil {
		return nil, abort(injector, err)
	}
	return a, nil
}

// buildApp builds every singleton a running server needs.
func buildApp(injector *do.RootScope, cfg *config.Config, o options) (*App, error) {
	// Set the process-wide locale for system emails and API validation messages
	// (internal/kernel/i18n). Instance-global, read-only after this point.
	i18n.Configure(cfg.Locale)

	if _, err := do.Invoke[providerexecutor.Providers](injector); err != nil {
		return nil, err
	}
	if _, err := do.Invoke[SystemSender](injector); err != nil {
		return nil, err
	}
	handler, err := do.Invoke[Handler](injector)
	if err != nil {
		return nil, err
	}
	jobsCli, err := do.Invoke[*jobsClient](injector)
	if err != nil {
		return nil, err
	}
	// The gauges read on scrape; the container takes them off the meter when it shuts down.
	if _, err := do.Invoke[*queueDepthGauge](injector); err != nil {
		return nil, err
	}
	if _, err := do.Invoke[*instanceGauges](injector); err != nil {
		return nil, err
	}

	var metrics *telemetry.MetricsServer
	if cfg.MetricsAddr != "" {
		metrics = telemetry.NewMetricsServer(cfg.MetricsAddr)
	}

	// The internal listener exists only when an address is configured: it always
	// serves the edge's TLS ask (ADR 0038), the service endpoints only with the
	// `staff` license (ADR 0026).
	var internal *sidelistener.Server
	if cfg.InternalAddr != "" {
		ih, err := do.Invoke[InternalHandler](injector)
		if err != nil {
			return nil, err
		}
		internal = sidelistener.New("internal", cfg.InternalAddr, ih.Handler, sidelistener.WithTimeouts())
	}

	public := []sidelistener.Option{sidelistener.WithTimeouts()}
	if o.listener != nil {
		public = append(public, sidelistener.WithListener(o.listener))
	}

	return &App{
		Config:   cfg,
		Metrics:  metrics,
		Internal: internal,
		Server:   sidelistener.New("public", cfg.Addr(), handler.Handler, public...),
		injector: injector,
		done:     make(chan error, 1),
		jobs:     jobsCli,
	}, nil
}

// ErrNotServable means Start was called on an app that has no servers (the command app).
var ErrNotServable = errors.New("app: this app has no servers to start")

// ErrAlreadyStarted means Start was called a second time; an App starts once.
var ErrAlreadyStarted = errors.New("app: already started")

// NewCommandApp builds the minimal app the commands need (config, database,
// ent client, system sender) without the HTTP server or the job
// workers. Providers are lazy, so only what a command invokes is ever constructed;
// that keeps `sphericon workspace …` quick to start and to shut down.
func NewCommandApp(env string, opts ...Option) (*App, error) {
	cfg, err := config.Load(env)
	if err != nil {
		return nil, err
	}
	i18n.Configure(cfg.Locale)
	return &App{Config: cfg, injector: optionsOf(opts).container(cfg)}, nil
}

// abort shuts a container down after a start that failed, and returns the error that failed it.
func abort(injector do.Injector, err error) error {
	ReportShutdown(injector.Shutdown())
	return err
}

// Start brings the application up and returns without blocking: it binds every listener,
// starts the job queue, then serves the public HTTP server. It returns the first startup error after unwinding whatever it had
// already started (the container included), so a failed Start leaves nothing running.
//
// Start owns its cancellation: it derives its own context from ctx, and Close cancels
// it. Done reports how the public server ends; Close stops everything. An App starts
// once: a second Start returns ErrAlreadyStarted, whether or not the first succeeded. Start and
// Close are not safe to call at the same time: Close follows Start, from any goroutine.
func (a *App) Start(ctx context.Context) error {
	if a.Server == nil {
		return ErrNotServable
	}
	if a.cancel != nil {
		return ErrAlreadyStarted
	}
	runCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	if err := a.start(runCtx); err != nil {
		unwind, stop := context.WithTimeout(context.WithoutCancel(ctx), StopTimeout)
		defer stop()
		return errors.Join(err, a.Close(unwind))
	}
	return nil
}

func (a *App) start(ctx context.Context) error {
	behind, err := a.migrationsPending(ctx)
	if err != nil {
		return err
	}
	if !behind {
		if err := a.prepareInstance(ctx); err != nil {
			return err
		}
	}
	// Discovery runs before workers can send. An executor outage leaves the app
	// available with any previously discovered metadata.
	executor := do.MustInvoke[providerexecutor.Providers](a.injector)
	_, catalogErr := executor.ListProviders(ctx)
	cleanup.Report("discover providers at startup", catalogErr)
	// Every listener is bound before anything is served: a bind failure (port in use) fails the
	// boot, so the Instance never runs unmonitored, without the internal listener a self-hoster
	// asked for, or without its public port.
	for _, l := range []*sidelistener.Server{a.Server, a.Metrics, a.Internal} {
		if err := l.Listen(ctx); err != nil {
			return err
		}
	}
	for _, side := range []*sidelistener.Server{a.Metrics, a.Internal} {
		go func() {
			if err := side.Serve(); err != nil {
				slog.ErrorContext(ctx, "listener stopped", "err", err)
			}
		}()
	}

	if behind {
		a.deferred = make(chan struct{})
		go a.startOnceMigrated(ctx)
	} else if err := a.startJobs(ctx); err != nil {
		return err
	}

	a.providerPollDone = make(chan struct{})
	go func() {
		defer close(a.providerPollDone)
		executor.Poll(ctx, a.reviewConnectionSettings)
	}()

	go func() { a.done <- a.Server.Serve() }()
	return nil
}

// reviewConnectionSettings has the stored settings judged by the manifests the executors now run, and
// answers whether it could ask for that.
func (a *App) reviewConnectionSettings(ctx context.Context) bool {
	if a.deferred != nil {
		select {
		case <-a.deferred:
		default:
			return false
		}
	}
	return jobs.QueueSettingsSweep(ctx, do.MustInvoke[*river.Client[*sql.Tx]](a.injector))
}

// migrationsPending is whether a development build started on a database that has not run its
// migrations (ADR 0033): it serves the 503 and the error page's button, and nothing that needs the
// schema this binary expects runs until the migrations do. Any other start passed the guard
// (db.PrepareStart), which refuses such a database.
func (a *App) migrationsPending(ctx context.Context) (bool, error) {
	if !a.Config.MigratesFromThePage() {
		return false, nil
	}
	watch, err := do.Invoke[*db.SchemaWatch](a.injector)
	if err != nil {
		return false, err
	}
	pending, err := watch.Pending(ctx)
	return pending > 0, err
}

// migrationsPoll is how often a development build waiting for its migrations asks again: the
// error page's button and `mise run db:migrate` both run them, and only the first tells the
// process, so it asks the database.
const migrationsPoll = time.Second

// startOnceMigrated does what start defers while the migrations are pending: once the database
// has run them, it prepares the Instance and starts the job queue. It ends with ctx, which Close
// cancels, and closes a.deferred as it ends, so Close reads jobsStarted after it.
func (a *App) startOnceMigrated(ctx context.Context) {
	defer close(a.deferred)
	slog.WarnContext(ctx, "the job queue starts once the database has run its migrations")
	ticker := time.NewTicker(migrationsPoll)
	defer ticker.Stop()
	failing := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		behind, err := a.migrationsPending(ctx)
		// A database that does not answer is logged once per outage, not on every poll.
		if err != nil && ctx.Err() == nil && !failing {
			slog.WarnContext(ctx, "cannot read whether the migrations ran: asking again", "err", err)
		}
		failing = err != nil
		if err != nil || behind {
			continue
		}
		err = a.prepareInstance(ctx)
		if err == nil {
			err = a.startJobs(ctx)
		}
		// A failure Close brought (the context cancelled) is the end it asked for, not a failure.
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "the start after the migrations failed: restart the server", "err", err)
		}
		return
	}
}

// startJobs starts the job queue. It is marked started before the attempt: a Start that fails
// partway still closes river's Stopped channel, and Close waits for it so no worker outlives the
// unwind.
func (a *App) startJobs(ctx context.Context) error {
	a.jobsStarted = true
	if err := a.jobs.Start(ctx); err != nil {
		return fmt.Errorf("start job queue: %w", err)
	}
	return nil
}

// prepareInstance readies the Instance before anything is served. An Encryption key that is not the
// database's refuses the start (ADR 0375), before anything is sealed under it. The first start creates the
// Instance state row and its random Instance id (ADR 0032). The arming policy is restored from
// Workspace history (ADR 0281) before any announcement of a newer release.
func (a *App) prepareInstance(ctx context.Context) error {
	key, err := do.Invoke[*instancestates.EncryptionKey](a.injector)
	if err != nil {
		return err
	}
	if err := key.Claim(ctx); err != nil {
		return err
	}
	inst, err := do.Invoke[*instancestates.Settings](a.injector)
	if err != nil {
		return err
	}
	if _, err := inst.Ensure(ctx); err != nil {
		return err
	}
	// Before anything is served: the Workspaces with no Organization are placed (ADR 0411).
	orgs, err := do.Invoke[*organizations.Module](a.injector)
	if err != nil {
		return err
	}
	if err := orgs.PlaceWorkspaces(ctx); err != nil {
		return err
	}
	upgrade, err := do.Invoke[*marketingarmingupgrade.UseCase](a.injector)
	if err != nil {
		return err
	}
	if err := upgrade.Apply(ctx); err != nil {
		return err
	}
	releases, err := do.Invoke[*instancestates.Releases](a.injector)
	if err != nil {
		return err
	}
	return releases.AnnounceRelease(ctx)
}

// Done delivers, once, how the public server ended. A failure to serve arrives as an
// error; after a graceful Close the server ends cleanly and a nil error arrives, so a
// receiver must read nil as "stopped", not "still running". Nothing arrives if Start
// failed before serving. A binary waits on it next to its signals.
func (a *App) Done() <-chan error { return a.done }

// Close cancels the job workers, waits for them to stop, shuts
// the HTTP servers down and then the container. Safe to call more than once and after
// a failed Start; every call returns the first call's result.
func (a *App) Close(ctx context.Context) error {
	a.closeOnce.Do(func() { a.closeErr = a.close(ctx) })
	return a.closeErr
}

func (a *App) close(ctx context.Context) error {
	// Cancelling the context the job queue started on is river's soft stop, because
	// jobs.SoftStopTimeout is set (see newRiverConfig): running jobs get it to finish.
	if a.cancel != nil {
		a.cancel()
	}
	var errs []error
	// jobsStarted is read only once the deferred start has ended, which writes it.
	settled := true
	if a.deferred != nil && !closedBefore(ctx, a.deferred) {
		settled = false
		errs = append(errs, fmt.Errorf("the start after the migrations did not end: %w", ctx.Err()))
	}
	if settled && a.jobsStarted && !closedBefore(ctx, a.jobs.Stopped()) {
		errs = append(errs, fmt.Errorf("job workers did not stop: %w", ctx.Err()))
	}
	if a.providerPollDone != nil && !closedBefore(ctx, a.providerPollDone) {
		errs = append(errs, fmt.Errorf("provider catalog polling did not stop: %w", ctx.Err()))
	}
	errs = append(errs, a.stop(ctx))
	if report := a.Shutdown(ctx); !report.Succeed {
		errs = append(errs, fmt.Errorf("shutdown incomplete: %w", *report))
	}
	return errors.Join(errs...)
}

// closedBefore waits for ch to close and reports whether it did before ctx ended. A channel that
// is closed already counts even when ctx has ended too, which a single select would pick between
// at random.
func closedBefore(ctx context.Context, ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
	}
	select {
	case <-ch:
		return true
	case <-ctx.Done():
		return false
	}
}

// stop gracefully stops the listeners under one context and closes them, so a Start that failed
// before serving leaves none bound (a caller-provided listener included).
func (a *App) stop(ctx context.Context) error {
	return errors.Join(a.Server.Shutdown(ctx), a.Metrics.Shutdown(ctx), a.Internal.Shutdown(ctx))
}

// The modules and use cases the staff member commands call (internal/commandline/commands, a driver, ADR 0111), each
// built by the container only when a command asks for it, so a command constructs only what it
// uses.

// ConnectionWithdrawal reports the Connections affected by an operator's Provider change.
func (a *App) ConnectionWithdrawal() (*connections.Withdrawal, error) {
	return do.Invoke[*connections.Withdrawal](a.injector)
}

// ProvisionManaged is the operator entry point for creating a managed account and its first sender.
func (a *App) ProvisionManaged(ctx context.Context, workspaceID int64, in integrations.ManagedInput) (integrations.View, error) {
	client, err := do.Invoke[*ent.Unscoped](a.injector)
	if err != nil {
		return integrations.View{}, err
	}
	bus, err := a.Bus()
	if err != nil {
		return integrations.View{}, err
	}
	scope := bus.Act(client.Scoped(workspaceID), events.Actor{Kind: events.ActorSystem})
	w, err := scope.Workspace(ctx)
	if err != nil {
		return integrations.View{}, err
	}
	if w.DiscardedAt != nil {
		return integrations.View{}, workspaces.ErrNotFound
	}
	module, err := do.Invoke[*integrations.Module](a.injector)
	if err != nil {
		return integrations.View{}, err
	}
	return module.ProvisionManaged(ctx, scope, in)
}

// Suspender is the Workspace suspension from the DI container.
func (a *App) Suspender() (*suspension.Suspender, error) {
	return do.Invoke[*suspension.Suspender](a.injector)
}

// APITokens is the API tokens module from the DI container, for harnesses that mint a Workspace's
// token.
func (a *App) APITokens() (*apitokens.Module, error) {
	return do.Invoke[*apitokens.Module](a.injector)
}

// SecondFactors is the Second factor module from the DI container, which resets a User's Second
// factor.
func (a *App) SecondFactors() (*secondfactors.Module, error) {
	return do.Invoke[*secondfactors.Module](a.injector)
}

// SignUp is the Sign-up module from the DI container, which creates an Owner from a shell.
func (a *App) SignUp() (*signup.OwnerCreation, error) {
	return do.Invoke[*signup.OwnerCreation](a.injector)
}

// StaffMembers is the platform Staff members module from the DI container.
func (a *App) StaffMembers() (*staffmembers.Module, error) {
	return do.Invoke[*staffmembers.Module](a.injector)
}

// SecretReencryption is the re-encryption of every stored secret from the DI container.
func (a *App) SecretReencryption() (SecretReencryption, error) {
	return do.Invoke[SecretReencryption](a.injector)
}

// EncryptionKey is the check of the Encryption key against the database from the DI container.
func (a *App) EncryptionKey() (*instancestates.EncryptionKey, error) {
	return do.Invoke[*instancestates.EncryptionKey](a.injector)
}

// Users is the product's Users module from the DI container, for harnesses that
// arrange users and Workspaces through the same instance the HTTP surface runs on
// (the end-to-end suite), so they open no second connection pool.
func (a *App) Users() (*users.Module, error) {
	return do.Invoke[*users.Module](a.injector)
}

// WorkspaceView is the product's Workspace view use case from the DI container, for the
// same harnesses: they create a Workspace for a User they made through it.
func (a *App) WorkspaceView() (*workspaceview.UseCase, error) {
	return do.Invoke[*workspaceview.UseCase](a.injector)
}

// Memberships is the product's Memberships module from the DI container, for the same harnesses:
// they scope to a Workspace and change its Roles through it.
func (a *App) Memberships() (*memberships.Module, error) {
	return do.Invoke[*memberships.Module](a.injector)
}

// Bus is the event bus from the DI container, for harnesses that must change data
// inside a transaction (events.Bus.WithinScopedTx) like the product's own write paths.
func (a *App) Bus() (*events.Bus, error) {
	return do.Invoke[*events.Bus](a.injector)
}

// Workspaces is the Workspaces module from the DI container, which resolves the Workspace id an
// operator names (`sphericon events`).
func (a *App) Workspaces() (*workspaces.Module, error) {
	return do.Invoke[*workspaces.Module](a.injector)
}

// Shutdown shuts the container down, once: every later call returns the first report. It is how
// the command app ends; a server app ends with Close, which stops the job queue and the listeners
// first and then calls it, as the container must not close under a running worker.
func (a *App) Shutdown(ctx context.Context) *do.ShutdownReport {
	a.shutdownOnce.Do(func() {
		a.shutdownReport = a.injector.ShutdownWithContext(ctx)
	})
	return a.shutdownReport
}

// ReportShutdown logs any service failures reported by the container during shutdown.
func ReportShutdown(report *do.ShutdownReport) {
	if !report.Succeed {
		cleanup.Report("shut the container down", report)
	}
}
