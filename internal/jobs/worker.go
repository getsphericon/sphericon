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
	"slices"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertype"
	"github.com/riverqueue/rivercontrib/otelriver"
	"github.com/robfig/cron/v3"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/connectionresuming"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/deliverabilitywarning"
	"github.com/getsphericon/sphericon/internal/usecase/instanceactivity"
	"github.com/getsphericon/sphericon/internal/usecase/messageobservation"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// Client is the river client that works the jobs: every worker registered, the periodic jobs
// scheduled. The modules queue work through a Queue, which needs none of what the workers drive.
type Client struct {
	river *river.Client[*sql.Tx]
}

// Retention groups the data-retention settings of the prune jobs.
type Retention struct {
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
	// Ent is the raw client of the job entry points (ADR 0017), which scope to the Workspace their
	// args name, and of the instance-wide prunes.
	Ent *ent.Client
	// Unscoped is the access across Workspaces the wiring builds once: the workers that scope to the
	// Workspace their args name and the instance-wide prunes take it (ADR 0242).
	Unscoped *scoped.Unscoped
	// Broadcasts records an unsubscribe on the Broadcast that sent the message, and
	// BroadcastDelivery plans and sends a Broadcast, its sends scheduled as RecipientJobs.
	Broadcasts        *broadcasts.Module
	BroadcastDelivery *broadcasts.Delivery
	// ConfirmationRequests sends the email of a Confirmation request (ADR 0013).
	ConfirmationRequests *confirmationrequests.Module
	PreferenceRequests   *preferencerequests.Module
	// Images deletes the stored files of the Images a Workspace's erase removed.
	Images *images.Module
	// Notices issues the Notices of the domain events (ADR 0105).
	Notices *noticedelivery.Module
	Staff   *staffmembers.Module
	// Callbacks reads again a Delivery notice that came before its message (the late notice job).
	Callbacks         *callbackinterpretation.Module
	Rules             *rules.Module
	RuleHTTPExecution *rules.HTTPExecution
	// Unsubscribes records the opt-out of a Rule's Record opt-out Action (ADR 0277).
	Unsubscribes *unsubscriberecording.Hand
	Users        *users.Module
	// UnverifiedPrune deletes the Unverified Users past their retention (ADR 0030).
	UnverifiedPrune *unverifieduserprune.UseCase
	// SecondFactor reminds the Users whose Two-factor grace ends soon (ADR 0020).
	SecondFactor *secondfactors.WorkspaceFactors
	// Idempotency prunes the Idempotency-Keys of the external API past their lifetime (ADR 0222).
	Idempotency *idempotencykeys.Module
	// Passkeys prunes the spent challenges of the Passkey ceremonies (ADR 0051).
	Passkeys *passkeys.Module
	Orders   *orderrecording.UseCase
	// Results credits a recorded Event to the Results it matches (ADR 0404).
	Results *workspaceresults.Module
	// ContactSources finds the Sources of the Contacts again (ADR 0425).
	ContactSources *contactsources.Module
	// BusinessEvents records the operations of a kept delivery, and EventDeliveries prunes the settled ones.
	BusinessEvents  *businesseventintake.Module
	EventDeliveries *businesseventdeliveries.Module
	// Connections reads the due Import streams and prunes their Sync runs.
	Connections *connections.Module
	// ConnectionSubscribers verifies the subscribers of the Connections somebody vouches for (ADR 0428).
	ConnectionSubscribers *connectionsubscribers.Module
	// AdAudiences makes the calls of the Ad platforms (ADR 0402).
	AdAudiences *adaudiences.Module
	// WarehouseFeeds loads the tables of the Warehouse feeds (ADR 0417).
	WarehouseFeeds *warehousefeeds.Module
	// AdSpendReadings reads the ad spend of Connections (ADR 0427).
	AdSpendReadings *adspendreadings.Module
	// ConnectionResuming has the uses of a Connection that was authorized again go on.
	ConnectionResuming *connectionresuming.UseCase
	// MessageObservations records what a provider reported of a message and holds a Broadcast that bounces too much (ADR 0269).
	MessageObservations *messageobservation.UseCase
	// Bus is what jobs are queued through, and its registry reads the events they carry.
	Bus *events.Bus
	// InstanceActivity records the facts of the Instance activity (ADR 0231).
	InstanceActivity *instanceactivity.UseCase
	// Contacts writes the batches of a bulk application or removal of a Tag.
	Contacts *contacts.Module
	// ContactImports runs a CSV import of Contacts (ADR 0138).
	ContactImports *contactimports.Module
	// BulkErasure recovers a Bulk erasure (ADR 0283), whose batches ContactErasure runs.
	BulkErasure    *bulkerasure.Module
	ContactErasure *contacterasure.UseCase
	// CapturedMessages prunes the Captured messages past the Test inbox's retention (ADR 0058).
	CapturedMessages *capturedmessages.Module
	// EventSources prunes expired replay protection for Identify.
	EventSources *eventsources.Module
	Deletion     *workspacedeletion.UseCase
	// Workspaces tells the job runner that a job's Workspace is erased (WorkerConfig).
	Workspaces *workspaces.Module
	Attention  *needsattentionreport.UseCase
	// DeliverabilityWarning warns the Owners once per episode of the deliverability warning (ADR 0273).
	DeliverabilityWarning *deliverabilitywarning.UseCase
	// Endpoints delivers the queued webhook deliveries (the one module the test sends use too) and
	// lists the Workspaces whose endpoints ask for a Needs attention transition.
	Endpoints *webhookendpoints.Module
	// TrackingWithdrawal reaches back from a refusal of tracking to its Destination's earlier
	// messages, and withdraws the tracking a default turned to dont_track takes (ADR 0120).
	TrackingWithdrawal *trackingwithdrawal.UseCase
	// SendingDomains, JoinDomains and TrackingDomains re-check the published DNS of the domains
	// (ADR 0010, ADR 0071); verified is a live property.
	SendingDomains        *sendingdomains.Module
	SendingDomainRechecks *sendingdomains.RecheckSchedule
	// StepExecution executes the steps of the Enrollments (the run_step jobs).
	StepExecution     *automations.StepExecution
	HTTPStepExecution *automations.HTTPStepExecution
	// Automations lists the Automations the date scheduler ticks (ADR 0126).
	Automations *automations.Module
	// Series decides the occurrences of the Broadcast series (ADR 0135).
	Series *series.Module
	// FrequencyCaps prunes the Frequency cap's count rows past the longest period (ADR 0178).
	FrequencyCaps *frequencycap.Module
	// AnalyticsStore prunes the removals the Analytics store has applied (ADR 0347).
	AnalyticsStore *analyticsstore.Pruner
	JoinDomains    *joindomains.Module
	// Integrations reads an Integration's provider send quota (ADR 0023) and releases a deleted
	// Telegram bot's webhook (ADR 0145).
	Integrations  *integrations.Module
	EmailProvider *integrations.EmailProvider
	// Chats prunes the lapsed and used Start tokens (ADR 0254).
	Chats           *bindings.Chats
	TrackingDomains *trackingdomains.Module
	Machine         *privaterelayranges.Detector
	// MailboxProviders keeps the recipient domains' Mailbox providers (ADR 0185).
	MailboxProviders *mailboxproviders.Module
	// Organizations places the Workspaces that have no Organization (ADR 0411).
	Organizations *organizations.Module
	// Clock is the Instance's clock (app.Clock), which every worker reads; NewClient refuses none.
	Clock     func() time.Time
	Retention Retention
	// Webhooks, when set, wraps the dispatcher the webhooks consumer fans an event out with (the
	// Audit log's license gate on its entries, auditlog.Forwarder, ADR 0022).
	Webhooks func(next events.WebhookDispatcher) events.WebhookDispatcher
}

// Registrations is every job the runner works: the core's over deps, its periodic ones with their
// schedules, and more, those of the Instance's ticks, of the Visitor retention and of the Edition. It is the one list: a job
// is added here, and the worker client and the test harness both know it.
func Registrations(deps *Deps, more ...jobextension.Registration) []jobextension.Registration {
	entClient, unscoped := deps.Ent, deps.Unscoped
	now, stepper := deps.Clock, deps.StepExecution
	dispatcher := NewWebhookDispatcher(deps.Bus, now)
	if deps.Webhooks != nil {
		dispatcher = deps.Webhooks(dispatcher)
	}
	registrations := []jobextension.Registration{
		jobextension.OfWorkspace(NewSendBroadcastWorker(unscoped, deps.BroadcastDelivery)),
		jobextension.OfWorkspace(NewSendRecipientWorker(unscoped, deps.BroadcastDelivery)),
		jobextension.OfWorkspace(NewPickWinnerWorker(unscoped, deps.Broadcasts)),
		jobextension.OfWorkspace(NewSendConfirmationWorker(entClient, deps.ConfirmationRequests)),
		jobextension.OfWorkspace(NewSendPreferenceWorker(entClient, deps.PreferenceRequests)),
		jobextension.OfInstance(NewDeleteImageFilesWorker(deps.Images)),
		jobextension.OfWorkspace(NewEvaluateTriggerWorker(unscoped, stepper)),
		jobextension.OfWorkspace(NewRunStepWorker(unscoped, stepper)),
		jobextension.OfWorkspace(NewLateNoticeWorker(unscoped, deps.Callbacks)),
		jobextension.OfWorkspace(NewEvaluateRulesWorker(unscoped, deps.Rules)),
		jobextension.OfWorkspace(NewRunRuleActionsWorker(unscoped, deps.Rules, stepper, deps.Unsubscribes)),
		jobextension.OfWorkspace(NewRunRuleHTTPWorker(unscoped, deps.RuleHTTPExecution, rand.Float64)),
		jobextension.OfWorkspace(NewRunHTTPStepWorker(unscoped, deps.HTTPStepExecution, rand.Float64)),
		jobextension.OfWorkspace(NewDeliverWebhookWorker(unscoped, deps.Endpoints, rand.Float64)),
		jobextension.OfWorkspace(NewRedeliverWebhookWorker(unscoped, deps.Endpoints)),
		jobextension.OfWorkspace(NewRequeueWebhooksWorker(unscoped, deps.Endpoints)),
		jobextension.OfWorkspace(NewNoticeEventWorker(deps.Notices, deps.Bus)),
		jobextension.OfInstance(NewSendNoticeWorker(deps.Notices)),
		jobextension.OfWorkspace(NewSendNotifyNoticeWorker(deps.Notices)),
		jobextension.OfInstance(NewDeliverStaffInvitationWorker(deps.Staff)),
		jobextension.OfWorkspace(NewVerifySendingDomainWorker(unscoped, deps.SendingDomains)),
		jobextension.OfWorkspace(NewReadSendingDomainEnvelopeWorker(unscoped, deps.SendingDomains)),
		jobextension.OfWorkspace(NewRunBulkErasureWorker(unscoped, deps.ContactErasure)),
		jobextension.OfWorkspace(NewRecoverBulkErasureWorker(unscoped, deps.BulkErasure)),
		jobextension.OfWorkspace(NewRunContactImportWorker(unscoped, deps.ContactImports, now)),
		jobextension.OfWorkspace(NewTagBatchWorker(unscoped, deps.Contacts)),
		jobextension.OfWorkspace(NewRecoverContactImportWorker(deps.ContactImports, unscoped)),
		jobextension.OfWorkspace(NewVerifyJoinDomainWorker(unscoped, deps.JoinDomains)),
		jobextension.OfWorkspace(NewVerifyTrackingDomainWorker(unscoped, deps.TrackingDomains)),
		// An Integration's send quota, refreshed on its save by the API handlers (ADR 0023).
		jobextension.OfWorkspace(NewRefreshConnectionQuotaWorker(unscoped, deps.EmailProvider)),
		jobextension.OfWorkspace(NewSettleSubscribersWorker(unscoped, deps.ConnectionSubscribers)),
		jobextension.OfWorkspace(NewSettleSilenceWorker(unscoped, deps.Connections)),
		jobextension.OfWorkspace(NewReleaseWebhookWorker(unscoped, deps.Integrations)),
		jobextension.OfWorkspace(NewReleaseAccountCallbackWorker(unscoped, deps.Integrations)),
		jobextension.OfWorkspace(NewDecideOccurrencesWorker(unscoped, stepper)),
		jobextension.OfWorkspace(NewDecideSeriesWorker(unscoped, deps.Series)),
		jobextension.OfWorkspace(NewObserveAttentionWorker(entClient, deps.Attention)),
		jobextension.OfWorkspace(NewWorkspaceDeliverabilityWarningWorker(deps.DeliverabilityWarning)),
		// The withdrawal of tracking a default turned to dont_track queues (ADR 0120).
		jobextension.OfWorkspace(NewWithdrawUngrantedWorker(entClient, deps.TrackingWithdrawal)),
		// The consumers of the domain events (EventConsumers). Those that queue the work an event
		// calls for queue it through the client itself, which exists once the workers are registered.
		jobextension.OfWorkspace(NewBroadcastUnsubscribeEventWorker(entClient, deps.Broadcasts)),
		jobextension.OfWorkspace(NewMessageObservationWorker(entClient, deps.MessageObservations)),
		jobextension.OfWorkspace(NewOrderEventWorker(entClient, deps.Orders, deps.Bus)),
		jobextension.OfWorkspace(NewResultCreditWorker(entClient, deps.Results)),
		jobextension.OfWorkspace(NewVisitorResultCreditWorker(entClient, deps.Results)),
		jobextension.OfWorkspace(NewContactSourcesWorker(entClient, deps.ContactSources)),
		jobextension.OfWorkspace(NewAllContactSourcesWorker(entClient, deps.ContactSources, now)),
		jobextension.OfWorkspace(NewRecountResultWorker(unscoped, deps.Results, now)),
		jobextension.OfWorkspace(NewProcessBusinessEventDeliveryWorker(unscoped, deps.BusinessEvents)),
		jobextension.OfWorkspace(&QueueStreamReconciliationWorker{}),
		jobextension.OfWorkspace(NewReapplyTopicSubscriptionWorker(deps.Unscoped, deps.Connections)),
		jobextension.OfWorkspace(NewSyncAdAudienceWorker(deps.Unscoped, deps.AdAudiences)),
		jobextension.OfWorkspace(NewReadAdSpendWorker(deps.Unscoped, deps.AdSpendReadings)),
		jobextension.OfWorkspace(NewLoadWarehouseTableWorker(deps.Unscoped, deps.WarehouseFeeds)),
		jobextension.OfWorkspace(NewConnectionAuthorizedWorker(deps.Unscoped, deps.ConnectionResuming)),
		jobextension.OfWorkspace(NewStreamReadWorker(deps.Unscoped, deps.Connections, deps.Clock)),
		jobextension.OfWorkspace(NewInstanceActivityEventWorker(deps.InstanceActivity)),
		jobextension.OfWorkspace(NewInstanceActivityContactWorker(deps.InstanceActivity)),
		jobextension.OfWorkspace(NewTrackingWithdrawalWorker(entClient, deps.TrackingWithdrawal)),
		jobextension.OfWorkspace(NewWebhookEventWorker(unscoped, dispatcher, deps.Bus.Registry())),
	}
	return slices.Concat(registrations, corePeriodic(deps), more)
}

// NewClient builds the river client with every job of Registrations(deps, more...) registered and
// its periodic ones scheduled. driver is river's database/sql driver over the
// job queue's pool; built with riverdatabasesql.NewWithPgxListener it carries the LISTEN
// connection that tells the client of a new job, a cancellation or a paused queue at once, and
// built with riverdatabasesql.New (tests on one transaction) the client only polls.
func NewClient(driver *riverdatabasesql.Driver, deps *Deps, more ...jobextension.Registration) (*Client, error) {
	if deps.Clock == nil {
		return nil, errors.New("jobs: Deps.Clock is required: the workers read the Instance clock")
	}
	if deps.Workspaces == nil {
		return nil, errors.New("jobs: Deps.Workspaces is required: the job runner cancels a job of an erased Workspace")
	}
	workers := river.NewWorkers()
	var periodicJobs []*river.PeriodicJob
	periodicKinds := make(map[string]bool)
	for _, r := range Registrations(deps, more...) {
		r.Add(workers)
		if r.Periodic != nil {
			periodicJobs = append(periodicJobs, r.Periodic)
			periodicKinds[r.Kind] = true
		}
	}

	logger := slog.Default()
	cfg := newRiverConfig(deps.Workspaces, workers, logger, periodicJobs)
	lastSuccess, err := periodicSuccessGauge(periodicKinds, deps.Clock)
	if err != nil {
		return nil, err
	}
	cfg.Middleware = append(cfg.Middleware, lastSuccess)
	if driver.SupportsListener() {
		// A notification brings every new job at once. The poll finds the job no notification tells
		// of: one snoozed or retried for less than the scheduler's interval, which therefore waits
		// up to a poll longer, and one that was missed (the listener reconnecting). So it can be
		// slow.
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

// River job retention, explicit rather than river's defaults: bounds the river_job table. A job
// that ran out of attempts, an event consumer's included, stays discarded for
// discardedJobRetention: time to notice it, fix the cause and retry it from River UI (ADR 0101).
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
	cfg.Middleware = append(cfg.Middleware, &erasedWorkspace{workspaces: ws}, &RefusalsEnd{}, &providerShare{})
	return cfg
}

// Queues are the queues the worker client works, each with its number of workers.
func Queues() map[string]river.QueueConfig {
	return map[string]river.QueueConfig{
		river.QueueDefault: {MaxWorkers: 5},
		// A send waits for its slot under a Provider limit in its worker, and its job is queued as
		// another ends (ADR 0409): more workers than the rest, and a poll ten times as often as
		// river's default, since river announces inserted jobs at most once in 100 ms. The floor of a send
		// that found no place (sendpolicy.NoPlaceFloor) is chosen for this poll.
		broadcasts.Queue: {MaxWorkers: 50, FetchPollInterval: 500 * time.Millisecond},
		// A send holds a connection of the main pool for its Enrollment's fence and needs a second for its
		// own statements (one that waits for its slot holds none); an HTTP Step holds one for its fence
		// alone. The fences of 8 sends and 5 HTTP calls leave 2 of the default pool's 15 for those second
		// ones: with more workers the fences could take the whole pool, and the sends wait for each other.
		automations.QueueSends: {MaxWorkers: 8},
		// One receiver takes half of these (ADR 0416). A delivery holds no connection while the receiver
		// answers, so their number is not bound by the pool. A delivery held for want of a worker may
		// come back within a second, which no notification tells of: hence the poll.
		jobkind.QueueWebhooks:    {MaxWorkers: 20, FetchPollInterval: 500 * time.Millisecond},
		jobkind.QueueHTTPCalls:   {MaxWorkers: 5},
		jobkind.QueueStreamReads: {MaxWorkers: 5},
		jobkind.QueueAdAudiences: {MaxWorkers: 2},
		// A customer's database that hangs holds its worker for a whole call, so there are more of these
		// than a few such databases. A load holds no connection while the database works: it takes one for
		// each page it reads. A load of several calls, and a table that waited for its turn, go on with a job
		// put back in the queue, which no notification tells of: hence the poll.
		jobkind.QueueWarehouseFeeds: {MaxWorkers: 8, FetchPollInterval: time.Second},
		contacts.QueueTags:          {MaxWorkers: 2},
		// The runs that credit a Result over the past (ADR 0404): few, so they hold up nothing else.
		workspaceresults.QueueRecounts: {MaxWorkers: 2},
		// The jobs that find the Sources of all of a Workspace's Contacts (ADR 0425): few, as those above.
		contactsources.QueueAll: {MaxWorkers: 2},
		// The domain events' consumers (ADR 0101): short jobs, most of which only queue more.
		events.QueueEvents: {MaxWorkers: 10},
	}
}

// newRiverConfig builds the river config with periodic, the core's periodic jobs and then the
// extensions'.
func newRiverConfig(ws *workspaces.Module, workers *river.Workers, logger *slog.Logger, periodic []*river.PeriodicJob) *river.Config {
	cfg := WorkerConfig(ws)
	cfg.CompletedJobRetentionPeriod = completedJobRetention
	cfg.CancelledJobRetentionPeriod = cancelledJobRetention
	cfg.DiscardedJobRetentionPeriod = discardedJobRetention
	cfg.Queues = Queues()
	// Stop lets running jobs finish for SoftStopTimeout, then cancels their contexts. Cancelling the
	// context given to Start does the same only while SoftStopTimeout is set: without it, river
	// treats that cancellation as StopAndCancel, and App.Close, which stops the queue that way,
	// would cancel every running job at once.
	cfg.SoftStopTimeout = SoftStopTimeout
	cfg.Workers = workers
	LogTo(cfg, logger)
	cfg.PeriodicJobs = periodic
	return cfg
}

func dailyUTC(hour int) jobextension.Schedule {
	return cronUTC(fmt.Sprintf("0 %d * * *", hour))
}

// cronUTC follows the clock across restarts. Starting the scheduler does not queue a job.
func cronUTC(expression string) jobextension.Schedule {
	when, err := cron.ParseStandard("CRON_TZ=UTC " + expression)
	if err != nil {
		panic(fmt.Sprintf("jobs: invalid UTC schedule %q: %v", expression, err))
	}
	return func(args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(when,
			func() (river.JobArgs, *river.InsertOpts) { return args, nil }, nil)
	}
}

// corePeriodic are the core's periodic jobs over deps, each worker with its schedule: a periodic
// job is added here and nowhere else.
func corePeriodic(deps *Deps) []jobextension.Registration {
	unscoped := deps.Unscoped
	return []jobextension.Registration{
		// Rewrite the stored settings of an older version row by row and stop the Connections whose
		// settings cannot be used (ADR 0349): a release starts as fast with many accounts as with few.
		// A judgment changes with the release or the key set, which restart the app, so the pass the
		// next leader queues at start sees them, or with the manifest of a remote executor, which an
		// hour is soon enough for: nothing waits for the rewrite, since an adapter reads older
		// settings, and a send holds an account it cannot open without it.
		jobextension.Scheduled[SweepConnectionSettingsArgs](jobextension.Every(time.Hour), NewSweepConnectionSettingsWorker(unscoped, deps.Integrations)),
		jobextension.Scheduled[SweepStreamReconciliationsArgs](jobextension.Every(reconciliationSweep), NewSweepStreamReconciliationsWorker(unscoped, deps.Connections, deps.Clock)),
		jobextension.Scheduled(jobextension.Every(time.Minute), NewPeriodicWorker[SweepStreamImportsArgs](deps)),
		jobextension.Scheduled(jobextension.Every(placingInterval), NewPeriodicWorker[PlaceWorkspacesArgs](deps)),
		// Fill the places of the sending Broadcasts that no ending job filled (ADR 0398).
		jobextension.Scheduled(jobextension.Every(broadcasts.TopUpInterval), NewPeriodicWorker[TopUpBroadcastsArgs](deps)),
		// Fill the places of the Enrollments that wait to send that no ending job filled (ADR 0419).
		jobextension.Scheduled(jobextension.Every(automations.TopUpInterval), NewPeriodicWorker[TopUpAutomationsArgs](deps)),
		// Queue the call due for each Ad audience: a new list, a reading of its state or its deletion (ADR 0402).
		jobextension.Scheduled[SweepAdAudiencesArgs](jobextension.Every(adAudienceSweep), NewSweepAdAudiencesWorker(unscoped, deps.AdAudiences, deps.Clock)),
		// Queue the page due of each Connection's ad spend (ADR 0427).
		jobextension.Scheduled[SweepAdSpendReadingsArgs](jobextension.Every(adSpendSweep), NewSweepAdSpendReadingsWorker(unscoped, deps.AdSpendReadings, deps.Clock)),
		// Queue the load due for each table of a Warehouse feed (ADR 0417).
		jobextension.Scheduled[SweepWarehouseFeedsArgs](jobextension.Every(warehouseFeedSweep), NewSweepWarehouseFeedsWorker(deps.WarehouseFeeds)),
		// Apply the confirmed topic subscriptions again, so that one a service removed comes back.
		jobextension.Scheduled[SweepTopicSubscriptionsArgs](jobextension.Every(topicSweep), NewSweepTopicSubscriptionsWorker(unscoped, deps.Connections, deps.Clock)),
		// Re-validate every Sending domain's DKIM DNS periodically so a record
		// that disappears flips the domain back to unverified (ADR 0010).
		jobextension.Scheduled(jobextension.Every(15*time.Minute), NewPeriodicWorker[RecheckSendingDomainsArgs](deps)),
		jobextension.Scheduled(jobextension.Every(15*time.Minute), NewPeriodicWorker[RecheckJoinDomainsArgs](deps)),
		// Tracking domains are re-checked on their own cadence (ADR 0038, ADR 0071).
		jobextension.Scheduled(jobextension.Every(15*time.Minute), NewPeriodicWorker[RecheckTrackingDomainsArgs](deps)),
		// Decide the occurrences of the date Triggers, within a minute of their local time (ADR 0126).
		jobextension.Scheduled(jobextension.Every(time.Minute), NewPeriodicWorker[DateTickArgs](deps)),
		jobextension.Scheduled(jobextension.Every(time.Minute), NewPeriodicWorker[SeriesTickArgs](deps)),
		jobextension.Scheduled(jobextension.Every(5*time.Minute), NewPeriodicWorker[AttentionTickArgs](deps)),
		// Warn the Owners of a Sending domain over a limit of the deliverability warning, once per
		// episode (ADR 0273).
		jobextension.Scheduled(jobextension.Every(deliverabilitywarning.Interval), NewPeriodicWorker[DeliverabilityWarningArgs](deps)),
		// Refresh provider quotas hourly (ADR 0023). A restart must neither contact
		// providers nor postpone the next refresh by another hour.
		jobextension.Scheduled(cronUTC("0 * * * *"), NewPeriodicWorker[RefreshSendQuotasArgs](deps)),
		// Tell the Owners of an account its provider has not answered for an hour (ADR 0327).
		jobextension.Scheduled(jobextension.Every(time.Minute), NewPeriodicWorker[SweepSilentAccountsArgs](deps)),
		// Drop failed-attempt rows past their window (ADR 0025).
		jobextension.Scheduled(jobextension.Every(time.Hour), NewPeriodicWorker[PurgeAuthAttemptsArgs](deps)),
		// Remind Users a day before their Two-factor grace ends (ADR 0020).
		jobextension.Scheduled(jobextension.Every(secondFactorReminderInterval), NewPeriodicWorker[RemindSecondFactorArgs](deps)),
		// Refresh the iCloud Private Relay egress ranges machine detection reads (ADR 0053).
		jobextension.Scheduled[RefreshPrivateRelayArgs](jobextension.Every(privateRelayRefreshInterval), NewRefreshPrivateRelayWorker(deps.Machine)),
		// Look up the Mailbox providers of the recipient domains new delivery Events name and of
		// those due a refresh (ADR 0185); no record is ever deleted (ADR 0215).
		jobextension.Scheduled[LookUpRecipientDomainsArgs](jobextension.Every(recipientDomainsLookupInterval), NewLookUpRecipientDomainsWorker(deps.MailboxProviders)),
		// Delete the receipts of external facts past their 30 days (ADR 0215).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneReceiptsArgs](deps)),
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneSyncRunsArgs](deps)),
		// Delete the Business event deliveries settled more than 30 days ago (ADR 0324).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneBusinessEventDeliveriesArgs](deps)),
		jobextension.Scheduled(jobextension.Every(time.Minute), NewPeriodicWorker[PruneTrackingAttemptsArgs](deps)),
		// Delete the Webhook attempts past their 30 days (ADR 0345).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneWebhookAttemptsArgs](deps)),
		// Delete the Webhook deliveries past their 30 days (ADR 0345).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneWebhookDeliveriesArgs](deps)),
		// Delete the Frequency cap's count rows past the longest period (ADR 0178).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneFrequencyCountsArgs](deps)),
		// Delete the Analytics store's removals past their 30 days (ADR 0347).
		jobextension.Scheduled(dailyUTC(3), NewPeriodicWorker[PruneAnalyticsRemovalsArgs](deps)),
		// Erase Workspaces whose 30-day deletion window has passed (ADR 0043).
		jobextension.Scheduled(jobextension.Every(workspaceErasureInterval), NewPeriodicWorker[EraseWorkspacesArgs](deps)),
		// Delete stale Unverified Users (ADR 0030).
		jobextension.Scheduled(dailyUTC(4), NewPeriodicWorker[PruneUnverifiedUsersArgs](deps)),
		// Delete Captured messages past the Test inbox's retention window (ADR 0058).
		jobextension.Scheduled(dailyUTC(6), NewPeriodicWorker[PruneCapturedMessagesArgs](deps)),
		jobextension.Scheduled(dailyUTC(6), NewPeriodicWorker[PruneEventSourceIdentifiesArgs](deps)),
		// Delete the Idempotency-Keys past their 24 hours (ADR 0222).
		jobextension.Scheduled(dailyUTC(5), NewPeriodicWorker[PruneIdempotencyKeysArgs](deps)),
		// Delete spent Passkey challenges (ADR 0051).
		jobextension.Scheduled(dailyUTC(5), NewPeriodicWorker[PrunePasskeyChallengesArgs](deps)),
		// Delete the lapsed and used Start tokens (ADR 0254).
		jobextension.Scheduled(dailyUTC(4), NewPeriodicWorker[PruneStartTokensArgs](deps)),
		// Delete the CSV imports' abandoned uploads and expired reports, and queue again a run whose
		// job is gone (ADR 0138).
		jobextension.Scheduled[SweepContactImportsArgs](jobextension.Every(time.Hour), NewSweepContactImportsWorker(deps.ContactImports, unscoped)),
		jobextension.Scheduled(jobextension.Every(time.Hour), NewPeriodicWorker[RecoverBulkErasuresArgs](deps)),
		// Queue again a run that credits a Result over the past whose job is gone (ADR 0404).
		jobextension.Scheduled[SweepResultRecountsArgs](jobextension.Every(time.Hour), NewSweepResultRecountsWorker(deps.Results, unscoped)),
		// Delete the expired pending sign-ups of the Sign-in providers hourly (ADR 0062).
		jobextension.Scheduled(jobextension.Every(pendingSignupsInterval), NewPeriodicWorker[PrunePendingSignupsArgs](deps)),
	}
}

// NewInserter is the insert-only river client over db, for the transactional enqueues of
// events.Bus.EnqueueIn: a job is inserted on the caller's *sql.Tx, so it exists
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
