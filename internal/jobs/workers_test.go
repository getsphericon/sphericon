package jobs_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// riverEnv is a real river client over the env's database. The workers read and write through the
// env's ent client, and river queues on the same database: on a rolled-back env the queue rolls
// back with the test, on a committed one it is committed.
type riverEnv struct {
	*testhelper.TestEnv

	pool   *sql.DB
	client *jobs.Client
	// queue is a river client over the same pool for what the test inserts, lists and clears.
	queue  *river.Client[*sql.Tx]
	cipher *secrets.Cipher
	cfg    *config.Config
	sender *mailbox
}

func newRiverEnv(t *testing.T) *riverEnv {
	t.Helper()
	// river rides the test's own connection, so what it queues rolls back with the test.
	return riverEnvOf(t, testhelper.Setup(t))
}

// newRiverEnvWithRealQueue is newRiverEnv for a test that needs the queue really committed: a
// river runtime working it from connections of its own, or a reader of the table that goes by
// the database's clock (a transaction's now() stays at its start, so a job river stamps later
// is not yet due in it). It runs on a committed env, whose database holds the queue too.
func newRiverEnvWithRealQueue(t *testing.T) *riverEnv {
	t.Helper()
	return riverEnvOf(t, testhelper.Setup(t, testhelper.Committed()))
}

// The job runner refuses to start without the Instance clock rather than fall back to the wall
// clock: every worker reads the clock it is given (#1172).
func TestTheJobRunnerRefusesToStartWithoutTheInstanceClock(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := jobs.NewClient(riverdatabasesql.New(env.SQLDB), jobs.Deps{Ent: env.DB})

	require.ErrorContains(t, err, "Deps.Clock is required")
}

// The job runner refuses to start without the Workspaces, which tell it a job's Workspace is
// erased: a job of an erased Workspace is cancelled before its worker runs.
func TestTheJobRunnerRefusesToStartWithoutTheWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := jobs.NewClient(riverdatabasesql.New(env.SQLDB), jobs.Deps{Ent: env.DB, Clock: time.Now})

	require.ErrorContains(t, err, "Deps.Workspaces is required")
}

// riverEnvOf is a river client over env's database, with the workers' senders of its own.
func riverEnvOf(t *testing.T, env *testhelper.TestEnv) *riverEnv {
	t.Helper()
	pool := env.SQLDB
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cipher := env.Cipher
	fs := newMailbox()
	client, err := jobs.NewClient(riverdatabasesql.New(pool), jobs.Deps{
		Ent: env.DB, Bus: env.Bus, Notices: testhelper.Module[*noticedelivery.Module](env),
		Clock: time.Now, Workspaces: testhelper.Module[*workspaces.Module](env),
		Retention: jobs.Retention{UnverifiedUsers: cfg.UnverifiedUserRetention},
	})
	require.NoError(t, err)
	queue, err := jobs.NewInserter(pool)
	require.NoError(t, err)
	e := &riverEnv{TestEnv: env, pool: pool, client: client, queue: queue, cipher: cipher, cfg: cfg, sender: fs}
	return e
}

// insert queues one job of args through the test's river client.
func (e *riverEnv) insert(t *testing.T, args river.JobArgs) {
	t.Helper()
	_, err := e.queue.Insert(t.Context(), args, nil)
	require.NoError(t, err)
}

// workCtx is the context river hands a worker: it carries the client the fan-out
// workers insert follow-up jobs with.
func (e *riverEnv) workCtx() context.Context {
	return rivertest.WorkContext(context.Background(), e.queue)
}

// queued returns the kinds of the jobs currently in the queue, oldest first.
func (e *riverEnv) queued(t *testing.T) []string {
	t.Helper()
	res, err := e.queue.JobList(t.Context(),
		river.NewJobListParams().OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	kinds := make([]string, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		kinds = append(kinds, j.Kind)
	}
	return kinds
}

// stepOfRun is a queued step job: the Enrollment and the step it runs.
type stepOfRun struct {
	RunID  int64
	StepID automationstep.ID
}

// queuedRunSteps are the step jobs on the queue, oldest first.
func queuedRunSteps(t *testing.T, env *testhelper.TestEnv) []stepOfRun {
	t.Helper()
	queued := queuedArgs[automations.RunStepArgs](t, env, automations.RunStepArgs{}.Kind())
	return lo.Map(queued, func(args automations.RunStepArgs, _ int) stepOfRun {
		return stepOfRun{RunID: args.RunID, StepID: args.StepID}
	})
}

func job[T river.JobArgs](args T) *river.Job[T] {
	return &river.Job[T]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}, Args: args}
}

// A real river runtime picks the job up and runs the registered worker.
func TestClientRunsAnEnqueuedWelcomeJob(t *testing.T) {
	e := newRiverEnvWithRealQueue(t)
	// The job client is stopped by a cleanup, which runs after t.Context() is done.
	ctx := context.WithoutCancel(t.Context())
	// Queued before the start, so the runtime's first fetch takes it: without a listener, a job
	// inserted later waits for the next poll.
	e.insert(t, jobs.SendNoticeArgs{EventID: "01RUNTIME", To: "runtime@example.com", Subject: "Welcome", Text: "Run"})
	require.NoError(t, e.client.Start(ctx))
	t.Cleanup(func() { cleanup.Report("stop the job client", e.client.Stop(context.WithoutCancel(t.Context()))) })

	// The runtime's own word that it worked the job: a read of SystemMail works the waiting Notices
	// itself, so reading it earlier would race the runtime for this one.
	require.Eventually(t, func() bool {
		res, err := e.queue.JobList(ctx, river.NewJobListParams().Kinds(jobs.SendNoticeArgs{}.Kind()).States(rivertype.JobStateCompleted))
		return err == nil && len(res.Jobs) == 1
	}, 10*time.Second, 50*time.Millisecond)
	subjects := lo.Map(e.SystemMail.To("runtime@example.com"), func(m messaging.EmailMessage, _ int) string { return m.Subject })
	assert.Equal(t, []string{"Welcome"}, subjects)
}

func TestDispatchFansOutToMatchingEnabledEndpoints(t *testing.T) {
	e := newRiverEnv(t)

	// Endpoint 100 filters to three event types; 101 is disabled.
	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.AcmeID), emptyDelivery(systemevent.EmailOpened, "d-1")))
	kinds := e.queued(t)
	assert.Equal(t, []string{webhookendpoints.DeliverArgs{}.Kind()}, kinds)
	endpoints := e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID}, endpoints)

	// Filtered out: no endpoint of the workspace subscribes to it.
	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.AcmeID), emptyDelivery("segment.created", "d-2")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID}, endpoints)

	// An endpoint with no filter receives every event (Globex's, workspace 2).
	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.GlobexID), emptyDelivery("segment.created", "d-3")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID, fixtures.WebhookGlobexID}, endpoints)
}

// A dispatch retried after it failed midway queues no delivery twice: a delivery is unique on its
// endpoint and event, while another event still reaches the same endpoint.
func TestDispatchRetriedQueuesEachDeliveryOnce(t *testing.T) {
	e := newRiverEnv(t)
	initech := e.DB.Scoped(fixtures.InitechID)

	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-1")))
	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-1")))
	endpoints := e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID}, endpoints)

	require.NoError(t, jobs.NewWebhookDispatcher(e.Bus, time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-2")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID, fixtures.WebhookInitechAuditID}, endpoints)
}

// queuedEndpoints returns the endpoints of the queued webhook deliveries, oldest first.
func (e *riverEnv) queuedEndpoints(t *testing.T) []int64 {
	t.Helper()
	res, err := e.queue.JobList(t.Context(), river.NewJobListParams().
		Kinds(webhookendpoints.DeliverArgs{}.Kind()).OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	return lo.Map(res.Jobs, func(j *rivertype.JobRow, _ int) int64 {
		var args webhookendpoints.DeliverArgs
		require.NoError(t, json.Unmarshal(j.EncodedArgs, &args))
		return args.EndpointID
	})
}

// webhookReceiver is an httptest server the Instance allowlist permits: the real hardened
// client reaches it, and it records what it got and answers with the status set.
type webhookReceiver struct {
	srv    *httptest.Server
	allow  webhook.Allowlist
	mu     sync.Mutex
	status int
	bodies []string
	verify []error
}

func newWebhookReceiver(t *testing.T) *webhookReceiver {
	t.Helper()
	r := &webhookReceiver{status: http.StatusOK}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wh, err := standardwebhooks.NewWebhook(webhookSecret)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.bodies = append(r.bodies, string(body))
		r.verify = append(r.verify, wh.Verify(body, req.Header))
		w.WriteHeader(r.status)
	}))
	t.Cleanup(r.srv.Close)
	u, err := url.Parse(r.srv.URL)
	require.NoError(t, err)
	r.allow, err = webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)
	return r
}

// toReceiver makes every call of the delivery that the fixture endpoint's URL names go to the
// receiver at base instead, through next: the fixture endpoints stay as committed, and the client
// that checks addresses and the allowlist (next) still sees the receiver's host and port.
func toReceiver(base string, next webhook.Doer) webhook.Doer {
	u, err := url.Parse(base)
	if err != nil {
		panic(err)
	}
	return redirected{to: u, next: next}
}

type redirected struct {
	to   *url.URL
	next webhook.Doer
}

func (d redirected) Do(req *http.Request) (*http.Response, error) {
	moved := req.Clone(req.Context())
	moved.URL.Scheme, moved.URL.Host, moved.Host = d.to.Scheme, d.to.Host, d.to.Host
	return d.next.Do(moved)
}

func (r *webhookReceiver) setStatus(status int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status = status
}

func (r *webhookReceiver) received() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.bodies)
}

// receivedJSON is the bodies the receiver got, each decoded from its JSON, in their order.
func (r *webhookReceiver) receivedJSON(t *testing.T) []any {
	t.Helper()
	return lo.Map(r.received(), func(body string, _ int) any { return decodedJSON(t, body) })
}

// webhookSecret is the signing secret of the WebhookCodebasics fixture.
const webhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func TestDeliverWebhookWorker(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	args := func(id int64) webhookendpoints.DeliverArgs {
		return webhookendpoints.DeliverArgs{WorkspaceID: fixtures.AcmeID, EndpointID: id, DeliveryID: "msg_1"}
	}
	rcv := newWebhookReceiver(t)
	worker := func(allow webhook.Allowlist) *jobs.DeliverWebhookWorker {
		return deliverWebhookWorker(env, toReceiver(rcv.srv.URL, webhook.NewClientAllowing(2*time.Second, allow)), time.Now)
	}

	// A delivery reaches the receiver, which verifies the signature with the endpoint secret.
	body := decodedJSON(t, `{"a":1}`)
	require.NoError(t, worker(rcv.allow).Work(ctx, job(args(fixtures.WebhookCodebasicsID))))
	received := rcv.receivedJSON(t)
	require.Equal(t, []any{body}, received)
	assert.NoError(t, rcv.verify[0])

	// Deleted or disabled since enqueue: dropped without a request.
	require.NoError(t, worker(rcv.allow).Work(ctx, job(args(424242))))
	require.NoError(t, worker(rcv.allow).Work(ctx, job(args(fixtures.WebhookCodebasicsDisabledID))))
	received = rcv.receivedJSON(t)
	assert.Equal(t, []any{body}, received)

	// A non-2xx answer surfaces so river retries.
	rcv.mu.Lock()
	rcv.status = http.StatusInternalServerError
	rcv.mu.Unlock()
	require.ErrorContains(t, worker(rcv.allow).Work(ctx, job(args(fixtures.WebhookCodebasicsID))), "status 500")
	received = rcv.receivedJSON(t)
	assert.Equal(t, []any{body, body}, received)

	// With the allowlist unset the loopback receiver is refused and gets nothing.
	require.ErrorContains(t, worker(webhook.Allowlist{}).Work(ctx, job(args(fixtures.WebhookCodebasicsID))), "not found in allowlist")
	received = rcv.receivedJSON(t)
	assert.Equal(t, []any{body, body}, received)
}

// A failed delivery is remembered on the endpoint with a closed error kind, the run of
// failures keeps its start, and a 2xx clears it all. The clock is injected.
func TestDeliverWebhookWorkerRemembersFailures(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	rcv := newWebhookReceiver(t)
	ws := env.DB.Scoped(fixtures.AcmeID)

	clock := time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
	target := rcv.srv.URL // where the endpoint's deliveries go
	worker := func(allow webhook.Allowlist, timeout time.Duration) *jobs.DeliverWebhookWorker {
		return deliverWebhookWorker(env, toReceiver(target, webhook.NewClientAllowing(timeout, allow)), func() time.Time { return clock })
	}
	deliver := func(w *jobs.DeliverWebhookWorker) error {
		return w.Work(ctx, job(webhookendpoints.DeliverArgs{WorkspaceID: fixtures.AcmeID, EndpointID: fixtures.WebhookCodebasicsID, DeliveryID: "msg_1"}))
	}
	state := func() *ent.WebhookEndpoint {
		return ws.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(ctx)
	}

	// A healthy endpoint carries no failure state.
	require.NoError(t, deliver(worker(rcv.allow, 2*time.Second)))
	assert.Nil(t, state().Edges.Health.ConsecutiveFailures)

	// A non-2xx answer: the run begins, with the status.
	rcv.setStatus(http.StatusServiceUnavailable)
	require.ErrorContains(t, deliver(worker(rcv.allow, 2*time.Second)), "status 503")
	e := state()
	require.NotNil(t, e.Edges.Health.ConsecutiveFailures)
	assert.Equal(t, 1, *e.Edges.Health.ConsecutiveFailures)
	assert.True(t, clock.Equal(*e.Edges.Health.FailingSince))
	assert.True(t, clock.Equal(*e.Edges.Health.LastFailureAt))
	assert.Equal(t, webhookerror.HTTPStatus, *e.Edges.Health.LastErrorKind)
	assert.Equal(t, http.StatusServiceUnavailable, *e.Edges.Health.LastErrorStatus)
	assert.Nil(t, e.DisabledAt, "a failure alone does not disable (that is the disable rule's job)")

	// A later failure of another kind extends the run, which keeps its start.
	began := clock
	clock = clock.Add(90 * time.Minute)
	require.ErrorContains(t, deliver(worker(webhook.Allowlist{}, 2*time.Second)), "not found in allowlist")
	e = state()
	assert.Equal(t, 2, *e.Edges.Health.ConsecutiveFailures)
	assert.True(t, began.Equal(*e.Edges.Health.FailingSince))
	assert.True(t, clock.Equal(*e.Edges.Health.LastFailureAt))
	assert.Equal(t, webhookerror.BlockedAddress, *e.Edges.Health.LastErrorKind)
	assert.Nil(t, e.Edges.Health.LastErrorStatus)

	// A receiver that does not answer in time is a timeout.
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })
	target = slow.URL
	slowURL, err := url.Parse(slow.URL)
	require.NoError(t, err)
	slowAllow, err := webhook.ParseAllowlist(slowURL.Host)
	require.NoError(t, err)
	require.ErrorIs(t, deliver(worker(slowAllow, 50*time.Millisecond)), context.DeadlineExceeded)
	assert.Equal(t, webhookerror.Timeout, *state().Edges.Health.LastErrorKind)

	// A 2xx resets the state.
	target = rcv.srv.URL
	rcv.setStatus(http.StatusOK)
	require.NoError(t, deliver(worker(rcv.allow, 2*time.Second)))
	e = state()
	assert.Nil(t, e.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, e.Edges.Health.FailingSince)
	assert.Nil(t, e.Edges.Health.LastErrorKind)
	assert.Nil(t, e.Edges.Health.LastErrorStatus)
	assert.Nil(t, e.Edges.Health.LastFailureAt)

	attempts, err := ws.WebhookAttempt().Query().Where(webhookattempt.DeliveryID("msg_1")).
		Order(ent.Desc(webhookattempt.FieldID)).All(ctx)
	require.NoError(t, err)
	outcomes := lo.Map(attempts, func(a *ent.WebhookAttempt, _ int) string {
		if a.HTTPStatus != nil {
			return strconv.Itoa(*a.HTTPStatus)
		}
		return string(lo.FromPtr(a.ErrorKind))
	})
	require.Equal(t, []string{"200", string(webhookerror.Timeout), string(webhookerror.BlockedAddress), "503", "200"}, outcomes)
	assert.Equal(t, new(http.StatusOK), attempts[0].HTTPStatus)
	assert.Equal(t, new(webhookerror.Timeout), attempts[1].ErrorKind)
	assert.Equal(t, new(webhookerror.BlockedAddress), attempts[2].ErrorKind)
	assert.Equal(t, new(http.StatusServiceUnavailable), attempts[3].HTTPStatus)
}

// A receiver nothing listens for is named as such, on the endpoint and on the attempt, and is retried.
func TestDeliverWebhookWorkerNamesARefusedConnection(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	rcv := newWebhookReceiver(t)
	rcv.srv.Close()
	ws := env.DB.Scoped(fixtures.AcmeID)
	w := deliverWebhookWorker(env, toReceiver(rcv.srv.URL, webhook.NewClientAllowing(2*time.Second, rcv.allow)), time.Now)

	err := w.Work(ctx, job(webhookendpoints.DeliverArgs{WorkspaceID: fixtures.AcmeID, EndpointID: fixtures.WebhookCodebasicsID, DeliveryID: "msg_1"}))

	require.ErrorContains(t, err, "connection refused")
	var cancelled *rivertype.JobCancelError
	assert.NotErrorAs(t, err, &cancelled, "the delivery is retried")
	e := ws.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(ctx)
	require.NotNil(t, e.Edges.Health.LastErrorKind)
	assert.Equal(t, webhookerror.ConnectionRefused, *e.Edges.Health.LastErrorKind)
	attempt := ws.WebhookAttempt().Query().Where(webhookattempt.DeliveryID("msg_1")).Order(ent.Desc(webhookattempt.FieldID)).FirstX(ctx)
	assert.Equal(t, new(webhookerror.ConnectionRefused), attempt.ErrorKind)
}

// One tick queues a check of the domains due one, never-checked ones first: Acme's unverified
// domain, never checked, is queued with its Workspace, and its deleted one, never checked either,
// is not.
func TestRecheckSendingDomainsWorkerFansOut(t *testing.T) {
	e := newRiverEnv(t)

	e.EnqueueJob(t, jobs.RecheckSendingDomainsArgs{})
	e.PerformEnqueuedJobs(t, jobs.RecheckSendingDomainsArgs{})

	checks := queuedArgs[jobs.VerifySendingDomainArgs](t, e.TestEnv, jobs.VerifySendingDomainArgs{}.Kind())
	checked := lo.Map(checks, func(args jobs.VerifySendingDomainArgs, _ int) int64 { return args.SendingDomainID })
	unverified, queued := lo.Find(checks, func(args jobs.VerifySendingDomainArgs) bool {
		return args.SendingDomainID == fixtures.SendingDomainUnverifiedID
	})
	require.True(t, queued, "the never-checked domain is queued")
	assert.Equal(t, int64(fixtures.AcmeID), unverified.WorkspaceID)
	assert.NotContains(t, checked, int64(fixtures.SendingDomainArchivedID), "a deleted domain is not checked")
	for _, k := range lo.Without(e.queued(t), jobs.RecheckSendingDomainsArgs{}.Kind()) {
		assert.Equal(t, "sending_domain_verify", k)
	}
}

// A check of a domain queues a read of its envelope at each email Integration whose provider keeps
// one: Globex's SES Integration, not its SMTP relay nor its Test inbox.
func TestVerifySendingDomainWorkerQueuesAReadPerEnvelope(t *testing.T) {
	e := newRiverEnv(t)
	e.EnqueueJob(t, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.GlobexID, SendingDomainID: fixtures.SendingDomainGlobexID})

	e.PerformEnqueuedJobs(t, jobs.VerifySendingDomainArgs{})

	reads := queuedArgs[jobs.ReadSendingDomainEnvelopeArgs](t, e.TestEnv, jobs.ReadSendingDomainEnvelopeArgs{}.Kind())
	assert.Equal(t, []jobs.ReadSendingDomainEnvelopeArgs{{
		WorkspaceID: fixtures.GlobexID, SendingDomainID: fixtures.SendingDomainGlobexID, IntegrationID: fixtures.IntegrationGlobexSesNoTopicID,
	}}, reads)
}

func TestPurgeAuthAttemptsWorkerRemovesStaleRowsOnly(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()

	// By hand: the purge counts from the fixtures' instant, not from the Instance's clock.
	require.NoError(t, jobs.NewPeriodicWorker[jobs.PurgeAuthAttemptsArgs](jobs.Deps{Ent: e.DB, Clock: e.FixturesNow}).Work(ctx, job(jobs.PurgeAuthAttemptsArgs{})))

	_, err := e.DB.AuthAttempt.Get(ctx, fixtures.StaleLoginAttemptID)
	assert.True(t, ent.IsNotFound(err), "the stale row is purged")
	_, err = e.DB.AuthAttempt.Get(ctx, fixtures.FreshLoginAttemptID)
	assert.NoError(t, err, "the current row stays")
}

// failingQueue is a job queue that cannot take a job.
type failingQueue struct {
	events.JobQueue // only the inserts are called

	err error
}

func (q failingQueue) InsertTx(context.Context, *sql.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	return nil, q.err
}

func (q failingQueue) InsertManyTx(context.Context, *sql.Tx, []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	return nil, q.err
}

func (q failingQueue) JobRetryTx(context.Context, *sql.Tx, int64) (*rivertype.JobRow, error) {
	return nil, q.err
}

// The Enrollment and the job that starts stepping it commit together: when the queue refuses the
// first step, no Enrollment is left behind, so the trigger's retry enrolls and queues it.
func TestEvaluateTriggerRetryAfterTheFirstStepFailedToQueueLeavesAQueuedEnrollment(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	// test writes: the retry must evaluate the same live Event already persisted.
	trigger := triggerOf(t, e.TestEnv, fixtures.AutomationJobsGreetingID)
	require.NoError(t, e.Bus.Publish(ctx, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, Action: trigger, OccurredAt: time.Now(),
	}))
	realQueue, err := jobs.NewInserter(e.SQLDB)
	require.NoError(t, err)

	e.Bus.UseJobs(failingQueue{err: errors.New("queue is down")})
	e.TryPerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	failed := e.JobRowsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	require.NotEmpty(t, failed)
	require.NotEmpty(t, failed[0].Errors, "the trigger fails when its first step cannot be queued")
	failure := failed[0].Errors[0].Error
	require.Contains(t, failure, "queue is down")
	e.Bus.UseJobs(realQueue)
	e.RetryJobs(t, jobs.EvaluateTriggerArgs{})
	e.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	run := e.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID), automationrun.ContactID(fixtures.ContactLiamID)).OnlyX(ctx)
	first := e.StepIDAt(t, run.ID, 0)
	steps := queuedRunSteps(t, e.TestEnv)
	require.Equal(t, []stepOfRun{{run.ID, first}}, steps, "the Enrollment has its first step queued")
}

// Every verified host is due, retired ones included: a retired host goes once its CNAME does.
func TestRecheckTrackingDomainsWorkerFansOutOneJobPerVerifiedHost(t *testing.T) {
	e := newRiverEnv(t)
	due := []int64{fixtures.TrackingDomainServingID, fixtures.TrackingDomainRetiredID, fixtures.TrackingDomainDNSVerifiedID}
	notDue := []int64{fixtures.TrackingDomainAcmeID, fixtures.TrackingDomainClaimID}

	e.EnqueueJob(t, jobs.RecheckTrackingDomainsArgs{})
	e.PerformEnqueuedJobs(t, jobs.RecheckTrackingDomainsArgs{})

	checks := queuedArgs[jobs.VerifyTrackingDomainArgs](t, e.TestEnv, jobs.VerifyTrackingDomainArgs{}.Kind())
	checked := lo.Map(checks, func(args jobs.VerifyTrackingDomainArgs, _ int) int64 { return args.TrackingDomainID })
	assert.Subset(t, checked, due, "every verified host is checked, retired ones included")
	for _, id := range notDue {
		assert.NotContains(t, checked, id, "a host that is not verified is not checked")
	}
	kinds := lo.Without(e.queued(t), jobs.RecheckTrackingDomainsArgs{}.Kind())
	for _, k := range kinds {
		assert.Equal(t, "tracking_domain_verify", k)
	}
}

// emptyDelivery is a webhook delivery of name under id with an empty body.
func emptyDelivery(name, id string) events.WebhookDelivery {
	return events.WebhookDelivery{Name: name, Explicit: name == events.NameAuditEntry, ID: id, Body: func(context.Context) ([]byte, error) { return []byte(`{}`), nil }}
}
