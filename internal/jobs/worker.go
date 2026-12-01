// Package jobs is the river-backed (Postgres) async job queue. It owns the
// worker registry, the typed enqueue API the HTTP handlers call, and river's own
// schema migration (kept out of the ent diff — see Migrate).
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertype"
	"github.com/riverqueue/rivercontrib/otelriver"
	"github.com/robfig/cron/v3"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// QueueWebhooks isolates outbound webhook delivery from the default queue.
// Webhook deliveries are external HTTP calls (up to webhook.DeliveryTimeout each),
// so a burst of them must not starve broadcast sends and automation steps.
const QueueWebhooks = "webhooks"

// Client is the river client that works the jobs: every worker registered, the periodic jobs
// scheduled. The modules queue work through a Queue, which needs none of what the workers drive.
type Client struct {
	river *river.Client[*sql.Tx]
}

// Retention groups the data-retention settings of the prune jobs.
type Retention struct {
	// Events is the age past which analytical Events are deleted (0 disables).
	Events time.Duration
	// UnverifiedUsers is the age past which an Unverified User with no Membership is
	// deleted (0 disables; ADR 0030).
	UnverifiedUsers time.Duration
	// CapturedMessages is the age past which a Test inbox's Captured message is deleted
	// (0 disables; ADR 0058).
	CapturedMessages time.Duration
}

// Deps are the services the workers drive, each the one the composition root built for the rest of
// the Instance: a worker builds no module of its own. A test leaves nil what the workers it runs do
// not reach.
type Deps struct {
	// Ent is the raw client of the job entry points (ADR 0017), which scope to a loaded row's
	// Workspace, and of the instance-wide prunes.
	Ent      *ent.Client
	Bus      *events.Bus
	Outbound *outboundmessages.Module
	// Broadcasts records an unsubscribe on the Broadcast that sent the message, and
	// BroadcastDelivery plans and sends a Broadcast, its sends scheduled as RecipientJobs.
	Broadcasts        *broadcasts.Module
	BroadcastDelivery *broadcasts.Delivery
	// ConfirmationRequests sends the email of a Confirmation request (ADR 0013).
	ConfirmationRequests *confirmationrequests.Module
	Cipher               *secrets.Cipher
	// SystemSender is the platform's own sender, which delivers the Notices (nil on an Instance
	// with no outbound mail).
	SystemSender messaging.EmailSender
	// Notices issues the Notices of the domain events (ADR 0105).
	Notices *noticedelivery.Module
	// Callbacks reads again a Delivery notice that came before its message (the late notice job).
	Callbacks *callbackinterpretation.Module
	Rules     *rules.Module
	Users     *users.Module
	// SecondFactor reminds the Users whose Two-factor grace ends soon (ADR 0020).
	SecondFactor *secondfactors.Module
	// Passkeys prunes the spent challenges of the Passkey ceremonies (ADR 0051).
	Passkeys *passkeys.Module
	Orders   *orderrecording.UseCase
	// Contacts changes a Contact's Tags for a Rule's tag Actions.
	Contacts *contacts.Module
	// ContactImports runs a CSV import of Contacts (ADR 0138).
	ContactImports *contactimports.Module
	// CapturedMessages prunes the Captured messages past the Test inbox's retention (ADR 0058).
	CapturedMessages *capturedmessages.Module
	Deletion         *workspacedeletion.UseCase
	// Workspaces tells the job runner that a job's Workspace is erased (WorkerConfig).
	Workspaces *workspaces.Module
	// MessageRetention deletes old Outbound messages, keeping their figures (ADR 0143).
	MessageRetention *messageretention.UseCase
	Attention        *needsattentionreport.UseCase
	Endpoints        *webhookendpoints.Module
	// TrackingWithdrawal reaches back from a refusal of tracking to its Destination's earlier
	// messages (ADR 0120).
	TrackingWithdrawal *trackingwithdrawal.UseCase
	// SendingDomains, JoinDomains and TrackingDomains re-check the published DNS of the domains
	// (ADR 0010, ADR 0071); verified is a live property.
	SendingDomains *sendingdomains.Module
	// StepExecution executes the steps of the Enrollments (the run_step and http_step jobs).
	StepExecution *automations.StepExecution
	// Automations prunes the skipped entries into Automations past the Events' window (ADR 0127)
	// and lists the Automations the date scheduler ticks (ADR 0126).
	Automations *automations.Module
	// FrequencyCaps prunes the Frequency cap's count rows past the longest period (ADR 0178).
	FrequencyCaps *frequencycap.Module
	JoinDomains   *joindomains.Module
	// Integrations reads an Integration's provider send quota (ADR 0023) and releases a deleted
	// Telegram bot's webhook (ADR 0145).
	Integrations *integrations.Module
	// Chats prunes the lapsed and used Start tokens (ADR 0076).
	Chats           *bindings.Chats
	TrackingDomains *trackingdomains.Module
	Machine         *privaterelayranges.Detector
	// MailboxProviders keeps the recipient domains' Mailbox providers (ADR 0185).
	MailboxProviders *mailboxproviders.Module
	// Clock is the Instance's clock (app.Clock), which every worker reads; NewClient refuses none.
	Clock func() time.Time
	// Delivery is the outbound HTTP client of the webhook deliveries, under the Instance's internal
	// allowlist (ADR 0039): the one the Rules' and the Automations' HTTP steps send through.
	Delivery  webhook.Doer
	Retention Retention
	// Webhooks, when set, wraps the dispatcher the webhooks consumer fans an event out with (the
	// Edition's license gate on Audit entries, ADR 0022).
	Webhooks func(next events.WebhookDispatcher) events.WebhookDispatcher
	// Instance is the Instance state, whose Release check and Telemetry report are the Instance's
	// own ticks (instance.go); nil schedules neither.
	Instance *instancestates.Module
}

// NewClient builds the river client with every worker registered over deps. ext plugs in the
// workers and periodic jobs of the Enterprise Edition and of the Instance. driver is river's database/sql driver over the
// job queue's pool; built with riverdatabasesql.NewWithPgxListener it carries the LISTEN
// connection that tells the client of a new job, a cancellation or a paused queue at once, and
// built with riverdatabasesql.New (tests on one transaction) the client only polls.
func NewClient(driver *riverdatabasesql.Driver, deps Deps, ext ...jobextension.Extension) (*Client, error) {
	entClient, mod, bus, cipher, systemSender := deps.Ent, deps.Outbound, deps.Bus, deps.Cipher, deps.SystemSender
	now := deps.Clock
	if now == nil {
		return nil, errors.New("jobs: Deps.Clock is required: the workers read the Instance clock")
	}
	if deps.Workspaces == nil {
		return nil, errors.New("jobs: Deps.Workspaces is required: the job runner cancels a job of an erased Workspace")
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, NewSendBroadcastWorker(entClient, deps.BroadcastDelivery))
	river.AddWorker(workers, NewSendRecipientWorker(entClient, deps.BroadcastDelivery))
	river.AddWorker(workers, NewSendConfirmationWorker(entClient, deps.ConfirmationRequests))
	stepper := deps.StepExecution
	river.AddWorker(workers, NewEvaluateTriggerWorker(entClient, stepper))
	river.AddWorker(workers, NewRunStepWorker(entClient, stepper))
	river.AddWorker(workers, NewLateNoticeWorker(entClient, deps.Callbacks))
	river.AddWorker(workers, NewEvaluateRulesWorker(entClient, deps.Rules))
	river.AddWorker(workers, NewRunRuleActionsWorker(entClient, deps.Rules, RuleActionRunners(mod, deps.Contacts, stepper)))
	river.AddWorker(workers, NewRunRuleHTTPWorker(entClient, deps.Rules, rand.Float64))
	river.AddWorker(workers, NewRunHTTPStepWorker(entClient, stepper, rand.Float64))
	river.AddWorker(workers, NewDeliverWebhookWorker(entClient, cipher, deps.Delivery, now, rand.Float64, bus))
	river.AddWorker(workers, NewNoticeEventWorker(deps.Notices, systemSender))
	river.AddWorker(workers, NewSendNoticeWorker(systemSender))
	river.AddWorker(workers, NewRemindSecondFactorWorker(deps.SecondFactor))
	river.AddWorker(workers, NewVerifySendingDomainWorker(entClient, deps.SendingDomains))
	river.AddWorker(workers, NewRunContactImportWorker(entClient, deps.ContactImports, now))
	river.AddWorker(workers, NewSweepContactImportsWorker(deps.ContactImports, entClient))
	river.AddWorker(workers, NewRecoverContactImportWorker(deps.ContactImports, entClient))
	river.AddWorker(workers, NewRecheckSendingDomainsWorker(deps.SendingDomains))
	river.AddWorker(workers, NewVerifyJoinDomainWorker(deps.JoinDomains))
	river.AddWorker(workers, NewRecheckJoinDomainsWorker(deps.JoinDomains))
	river.AddWorker(workers, NewVerifyTrackingDomainWorker(deps.TrackingDomains))
	river.AddWorker(workers, NewRecheckTrackingDomainsWorker(deps.TrackingDomains))
	// SES send quota discovery (ADR 0023): refreshed hourly because quotas grow as an
	// account matures, and on Integration save by the API handlers.
	river.AddWorker(workers, NewRefreshSendQuotasWorker(entClient, deps.Integrations))
	river.AddWorker(workers, NewRefreshIntegrationQuotaWorker(entClient, deps.Integrations))
	river.AddWorker(workers, NewReleaseWebhookWorker(entClient, deps.Integrations))
	river.AddWorker(workers, NewPurgeAuthAttemptsWorker(entClient, now))
	river.AddWorker(workers, NewRefreshPrivateRelayWorker(deps.Machine))
	river.AddWorker(workers, NewLookUpRecipientDomainsWorker(deps.MailboxProviders))
	river.AddWorker(workers, NewSweepRecipientDomainsWorker(deps.MailboxProviders))
	river.AddWorker(workers, NewPruneTrackingAttemptsWorker(entClient, now))
	river.AddWorker(workers, NewPruneEventsWorker(entClient, deps.Rules, deps.Retention.Events, now))
	river.AddWorker(workers, NewPruneSkippedEntriesWorker(deps.Automations, entClient, deps.Retention.Events))
	river.AddWorker(workers, NewPruneFrequencyCountsWorker(deps.FrequencyCaps, entClient))
	river.AddWorker(workers, NewDateTickWorker(entClient, deps.Automations))
	river.AddWorker(workers, NewDecideOccurrencesWorker(entClient, stepper))
	river.AddWorker(workers, NewObserveAttentionWorker(entClient, deps.Attention))
	river.AddWorker(workers, NewAttentionTickWorker(entClient, deps.Endpoints))
	river.AddWorker(workers, NewPruneMessagesWorker(deps.MessageRetention))
	river.AddWorker(workers, NewPruneWorkspaceMessagesWorker(deps.MessageRetention))
	// The withdrawal of tracking a default turned to dont_track queues (ADR 0120).
	river.AddWorker(workers, NewWithdrawUngrantedWorker(entClient, mod))
	river.AddWorker(workers, NewPruneCapturedMessagesWorker(deps.CapturedMessages, deps.Retention.CapturedMessages))
	river.AddWorker(workers, NewPruneUnverifiedUsersWorker(deps.Users, deps.Retention.UnverifiedUsers))
	river.AddWorker(workers, NewPrunePasskeyChallengesWorker(deps.Passkeys))
	river.AddWorker(workers, NewPrunePendingSignupsWorker(deps.Users))
	river.AddWorker(workers, NewPruneStartTokensWorker(entClient, deps.Chats))
	river.AddWorker(workers, NewEraseWorkspacesWorker(deps.Deletion))
	// The consumers of the domain events (EventConsumers). Those that queue the work an event
	// calls for queue it through the client itself, which exists once the workers are registered.
	river.AddWorker(workers, NewBroadcastUnsubscribeEventWorker(entClient, deps.Broadcasts))
	river.AddWorker(workers, NewMessageObservationWorker(entClient, mod))
	river.AddWorker(workers, NewOrderEventWorker(entClient, deps.Orders))
	river.AddWorker(workers, NewTrackingWithdrawalWorker(entClient, deps.TrackingWithdrawal))
	dispatcher := NewWebhookDispatcher()
	if deps.Webhooks != nil {
		dispatcher = deps.Webhooks(dispatcher)
	}

	extraPeriodic := instanceJobs(workers, deps)
	for _, e := range ext {
		if e.Workers != nil {
			e.Workers(workers)
		}
		for _, p := range e.Every {
			extraPeriodic = append(extraPeriodic, every(p.Interval, p.Args))
		}
	}
	river.AddWorker(workers, NewWebhookEventWorker(entClient, dispatcher))

	logger := slog.Default()
	cfg := newRiverConfig(deps.Workspaces, workers, logger, extraPeriodic...)
	if driver.SupportsListener() {
		// A notification brings every new job at once; the poll only catches one that was missed
		// (the listener reconnecting), so it can be slow.
		cfg.FetchPollInterval = listenerFallbackPoll
	}
	rc, err := river.NewClient(driver, cfg)
	if err != nil {
		return nil, err
	}
	return &Client{river: rc}, nil
}

// SoftStopTimeout is how long a stopping client lets its running jobs finish before it
// cancels them. Every job is idempotent or fenced, so a cancelled one is simply retried.
const SoftStopTimeout = 10 * time.Second

// StopTimeout bounds a whole stop of the client: SoftStopTimeout for the running jobs, then a
// margin for river to record each cancelled one as interrupted (available again, its attempt
// given back) and to stop its services. The budgets are ordered SoftStopTimeout < StopTimeout <
// app.StopTimeout: a caller that waits for the stop and then closes the pool or exits must wait
// longer than StopTimeout, or those writes are lost and the job stays running until the rescuer
// spends its attempt.
const StopTimeout = SoftStopTimeout + 5*time.Second

// listenerFallbackPoll is how often a client that LISTENs still polls for jobs, in case it missed
// a notification. A poll-only client (no listener) keeps river's default of a second.
const listenerFallbackPoll = 5 * time.Second

// River job retention, explicit rather than river's defaults: bounds the
// river_job table (Event retention is separate, ADR 0019). A job that ran out of attempts, an
// event consumer's included, stays discarded for discardedJobRetention: time to notice it, fix
// the cause and retry it from River UI (ADR 0101).
const (
	completedJobRetention = 24 * time.Hour
	cancelledJobRetention = 24 * time.Hour
	discardedJobRetention = 30 * 24 * time.Hour
)

// BaseConfig is the river configuration every client of the application shares, the worker
// client and the insert-only one alike, and the one a test works a job with, so that the job
// meets the plugins and middleware it meets in production.
//
// otelriver is a plugin, so it is both middleware (a span and metrics per job inserted and
// worked) and a hook (the metrics of each fetch), through the global providers telemetry.Setup
// sets (a no-op when telemetry is disabled, as in tests). With trace propagation a job carries
// the trace context it was inserted in, and the span of its work links to it. Plugins run
// outside the middleware, so the span covers what the middleware does.
//
// events.JobCorrelation carries the chain of the domain event being handled through the jobs
// queued while handling it, to the events they publish; logging.JobLogs keeps the lines each job
// logged on the job, shown on its page in the job queue UI; workspaceNamed refuses a job of a
// Workspace queued without its Workspace.
func BaseConfig() *river.Config {
	return &river.Config{
		Plugins:    []rivertype.Plugin{otelriver.NewMiddleware(&otelriver.MiddlewareConfig{EnableTracePropagation: true})},
		Middleware: []rivertype.Middleware{events.JobCorrelation(), logging.JobLogs(), &workspaceNamed{}},
	}
}

// WorkerConfig is BaseConfig for a client that works jobs, the worker client and the one a test
// works a job with: it also cancels a job of an erased Workspace before its worker runs
// (erasedWorkspace), which the Workspaces tell it.
func WorkerConfig(ws *workspaces.Module) *river.Config {
	cfg := BaseConfig()
	cfg.Middleware = append(cfg.Middleware, &erasedWorkspace{workspaces: ws}, &RefusalsEnd{})
	return cfg
}

// Queues are the queues the worker client works, each with its number of workers.
func Queues() map[string]river.QueueConfig {
	return map[string]river.QueueConfig{
		river.QueueDefault:     {MaxWorkers: 5},
		broadcasts.Queue:       {MaxWorkers: 10},
		QueueWebhooks:          {MaxWorkers: 5},
		jobkind.QueueHTTPCalls: {MaxWorkers: 5},
		// The domain events' consumers (ADR 0101): short jobs, most of which only queue more.
		events.QueueEvents: {MaxWorkers: 10},
	}
}

// newRiverConfig builds the river config; extra are the Edition's periodic jobs, added to
// core's.
func newRiverConfig(ws *workspaces.Module, workers *river.Workers, logger *slog.Logger, extra ...*river.PeriodicJob) *river.Config {
	cfg := WorkerConfig(ws)
	cfg.CompletedJobRetentionPeriod = completedJobRetention
	cfg.CancelledJobRetentionPeriod = cancelledJobRetention
	cfg.DiscardedJobRetentionPeriod = discardedJobRetention
	cfg.Queues = Queues()
	// Stop lets running jobs finish for SoftStopTimeout, then cancels their contexts.
	cfg.SoftStopTimeout = SoftStopTimeout
	cfg.Workers = workers
	cfg.Logger = logger
	cfg.ErrorHandler = NewErrorHandler(logger)
	cfg.PeriodicJobs = periodicJobs(extra)
	return cfg
}

// every is the periodic job of args every interval, which also runs at start.
func every(interval time.Duration, args river.JobArgs) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(interval),
		func() (river.JobArgs, *river.InsertOpts) { return args, nil },
		&river.PeriodicJobOpts{RunOnStart: true})
}

// dailyUTC is the periodic job of args once a day at hour:00 UTC, an off-peak hour, as river's
// docs schedule a periodic job at a time of day (robfig/cron). It does not run at start.
func dailyUTC(hour int, args river.JobArgs) *river.PeriodicJob {
	schedule, err := cron.ParseStandard(fmt.Sprintf("CRON_TZ=UTC 0 %d * * *", hour))
	if err != nil {
		panic(fmt.Sprintf("jobs: the daily schedule at %d: %v", hour, err))
	}
	return river.NewPeriodicJob(schedule,
		func() (river.JobArgs, *river.InsertOpts) { return args, nil }, nil)
}

// periodicJobs are core's periodic jobs, then extra, the Edition's.
func periodicJobs(extra []*river.PeriodicJob) []*river.PeriodicJob {
	return append([]*river.PeriodicJob{
		// Re-validate every Sending domain's DKIM DNS periodically so a record
		// that disappears flips the domain back to unverified (ADR 0010).
		every(15*time.Minute, RecheckSendingDomainsArgs{}),
		every(15*time.Minute, RecheckJoinDomainsArgs{}),
		// Tracking domains are re-checked on their own cadence (ADR 0038, ADR 0071).
		every(15*time.Minute, RecheckTrackingDomainsArgs{}),
		// Decide the occurrences of the date Triggers, within a minute of their local time (ADR 0126).
		every(time.Minute, DateTickArgs{}),
		every(5*time.Minute, AttentionTickArgs{}),
		every(time.Hour, RefreshSendQuotasArgs{}),
		// Drop failed-attempt rows past their window (ADR 0025).
		every(time.Hour, PurgeAuthAttemptsArgs{}),
		// Remind Users a day before their Two-factor grace ends (ADR 0020).
		every(secondFactorReminderInterval, RemindSecondFactorArgs{}),
		// Refresh the iCloud Private Relay egress ranges machine detection reads (ADR 0053).
		every(privateRelayRefreshInterval, RefreshPrivateRelayArgs{}),
		// Look up the Mailbox providers of the recipient domains due one, and sweep the domains
		// the delivery Events of the retention window name (ADR 0185).
		every(recipientDomainsLookupInterval, LookUpRecipientDomainsArgs{}),
		every(recipientDomainsSweepInterval, SweepRecipientDomainsArgs{}),
		// Delete expired analytical Events (ADR 0019).
		dailyUTC(3, PruneEventsArgs{}),
		every(time.Minute, PruneTrackingAttemptsArgs{}),
		// Delete the skipped entries into Automations past the same window (ADR 0127).
		dailyUTC(3, PruneSkippedEntriesArgs{}),
		// Delete the Frequency cap's count rows past the longest period (ADR 0178).
		dailyUTC(3, PruneFrequencyCountsArgs{}),
		// Delete expired Outbound messages, keeping their figures (ADR 0143).
		dailyUTC(5, PruneMessagesArgs{}),
		// Erase Workspaces whose 30-day deletion window has passed (ADR 0043).
		every(workspaceErasureInterval, EraseWorkspacesArgs{}),
		// Delete stale Unverified Users (ADR 0030).
		dailyUTC(4, PruneUnverifiedUsersArgs{}),
		// Delete Captured messages past the Test inbox's retention window (ADR 0058).
		dailyUTC(6, PruneCapturedMessagesArgs{}),
		// Delete spent Passkey challenges (ADR 0051).
		dailyUTC(5, PrunePasskeyChallengesArgs{}),
		// Delete the lapsed and used Start tokens (ADR 0076).
		dailyUTC(4, PruneStartTokensArgs{}),
		// Delete the CSV imports' abandoned uploads and expired reports, and queue again a run whose
		// job is gone (ADR 0138).
		every(time.Hour, SweepContactImportsArgs{}),
		// Delete the expired pending sign-ups of the Sign-in providers hourly (ADR 0062).
		every(pendingSignupsInterval, PrunePendingSignupsArgs{}),
	}, extra...)
}

// NewInserter is the insert-only river client over db, for the transactional enqueues of
// events.Bus.WithinScopedEnqueueTx: a job is inserted on the caller's *sql.Tx, so it exists
// iff that transaction commits. It runs no workers; the Client's own river client works the jobs.
// It has the worker client's plugins and middleware (BaseConfig), so a job it inserts carries
// the trace context and the chain it was inserted in.
func NewInserter(db *sql.DB) (*river.Client[*sql.Tx], error) {
	return river.NewClient(riverdatabasesql.New(db), BaseConfig())
}

// Start begins processing jobs (run in a goroutine; returns once started).
func (c *Client) Start(ctx context.Context) error { return c.river.Start(ctx) }

// Stopped is closed once the workers have stopped (after Stop, or when the context
// given to Start is cancelled).
func (c *Client) Stopped() <-chan struct{} { return c.river.Stopped() }

// Stop drains and stops the workers.
func (c *Client) Stop(ctx context.Context) error { return c.river.Stop(ctx) }
