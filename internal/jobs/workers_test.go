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

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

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
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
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
	mod := newMod(env, resolvingTo(fs.sender))
	client, err := jobs.NewClient(riverdatabasesql.New(pool), jobs.Deps{
		Ent: env.DB, Bus: env.Bus, Outbound: mod, SystemSender: env.SystemMail,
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

// clearQueue removes every job from the queue, for a test that checks what a second step queues
// on its own. It rolls back with the test.
func (e *riverEnv) clearQueue(t *testing.T) {
	t.Helper()
	_, err := e.queue.JobDeleteMany(t.Context(), river.NewJobDeleteManyParams().Queues(river.QueueDefault, broadcasts.Queue, jobs.QueueWebhooks, jobkind.QueueHTTPCalls))
	require.NoError(t, err)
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

func TestClientStartAndStop(t *testing.T) {
	e := newRiverEnv(t)
	ctx := t.Context()
	require.NoError(t, e.client.Start(ctx))
	require.NoError(t, e.client.Stop(ctx))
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

	require.Eventually(t, func() bool { return len(e.SystemMail.To("runtime@example.com")) > 0 }, 10*time.Second, 50*time.Millisecond)
}

func TestDispatchFansOutToMatchingEnabledEndpoints(t *testing.T) {
	e := newRiverEnv(t)

	// Endpoint 100 filters to three event types; 101 is disabled.
	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.AcmeID), emptyDelivery(systemevent.EmailOpened, "d-1")))
	kinds := e.queued(t)
	assert.Equal(t, []string{jobs.DeliverWebhookArgs{}.Kind()}, kinds)
	endpoints := e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID}, endpoints)

	// Filtered out: no endpoint of the workspace subscribes to it.
	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.AcmeID), emptyDelivery("segment.created", "d-2")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID}, endpoints)

	// An endpoint with no filter receives every event (Globex's, workspace 2).
	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), e.DB.Scoped(fixtures.GlobexID), emptyDelivery("segment.created", "d-3")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookCodebasicsID, fixtures.WebhookGlobexID}, endpoints)
}

// A dispatch retried after it failed midway queues no delivery twice: a delivery is unique on its
// endpoint and event, while another event still reaches the same endpoint.
func TestDispatchRetriedQueuesEachDeliveryOnce(t *testing.T) {
	e := newRiverEnv(t)
	initech := e.DB.Scoped(fixtures.InitechID)

	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-1")))
	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-1")))
	endpoints := e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID}, endpoints)

	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-2")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID, fixtures.WebhookInitechAuditID}, endpoints)
}

// queuedEndpoints returns the endpoints of the queued webhook deliveries, oldest first.
func (e *riverEnv) queuedEndpoints(t *testing.T) []int64 {
	t.Helper()
	res, err := e.queue.JobList(t.Context(), river.NewJobListParams().
		Kinds(jobs.DeliverWebhookArgs{}.Kind()).OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	return lo.Map(res.Jobs, func(j *rivertype.JobRow, _ int) int64 {
		var args jobs.DeliverWebhookArgs
		require.NoError(t, json.Unmarshal(j.EncodedArgs, &args))
		return args.EndpointID
	})
}

// An Audit entry reaches only an endpoint that selects it: an empty filter means every
// customer-facing event, never the Audit log (ADR 0022).
func TestDispatchSendsAuditEntriesOnlyToEndpointsThatSelectThem(t *testing.T) {
	e := newRiverEnv(t)
	initech := e.DB.Scoped(fixtures.InitechID)

	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(events.NameAuditEntry, "d-audit")))
	endpoints := e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID}, endpoints)

	e.clearQueue(t)
	require.NoError(t, jobs.NewWebhookDispatcher(time.Now).Dispatch(e.workCtx(), initech, emptyDelivery(systemevent.ContactCreated, "d-contact")))
	endpoints = e.queuedEndpoints(t)
	assert.Equal(t, []int64{fixtures.WebhookInitechID}, endpoints, "an empty filter still receives customer events")
}

// A Notice is sent through the System sender as it was queued.
func TestSendNoticeWorker(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, jobs.NewSendNoticeWorker(env.SystemMail, time.Now).Work(t.Context(),
		job(jobs.SendNoticeArgs{EventID: "01NOTICE", To: "w@example.com", Subject: "Welcome", Text: "Hello Wendy"})))
	msgs := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"w@example.com"}, recipients)
	assert.True(t, msgs[0].Unsigned)
	assert.Equal(t, "w@example.com", msgs[0].To)
	assert.Equal(t, "Hello Wendy", msgs[0].Text)

	err := jobs.NewSendNoticeWorker(nil, time.Now).Work(t.Context(), job(jobs.SendNoticeArgs{To: "w@example.com"}))
	require.Error(t, err, "no system sender configured")
}

func TestNoticeWithAnUnconfirmedSendIsCancelled(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(messaging.ErrAmbiguous)
	worker := jobs.NewSendNoticeWorker(env.SystemMail, time.Now)

	err := worker.Work(t.Context(), job(jobs.SendNoticeArgs{EventID: "01NOTICE", To: "w@example.com", Subject: "Welcome", Text: "Hello Wendy"}))

	require.ErrorAs(t, err, new(*rivertype.JobCancelError))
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
	args := func(id int64) jobs.DeliverWebhookArgs {
		return jobs.DeliverWebhookArgs{EndpointID: id, DeliveryID: "msg_1"}
	}
	// test writes: a delivery kept as the dispatcher keeps it before it queues the job under test; no fixture holds one for a test that picks its own delivery id
	env.KeepWebhookDelivery(t, fixtures.AcmeID, fixtures.WebhookCodebasicsID, "msg_1", systemevent.EmailOpened, []byte(`{"a":1}`))
	// test writes: a delivery kept as the dispatcher keeps it before it queues the job under test; no fixture holds one for a test that picks its own delivery id
	env.KeepWebhookDelivery(t, fixtures.AcmeID, fixtures.WebhookCodebasicsDisabledID, "msg_1", systemevent.EmailOpened, []byte(`{"a":1}`))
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
	require.Error(t, worker(rcv.allow).Work(ctx, job(args(fixtures.WebhookCodebasicsID))))
	received = rcv.receivedJSON(t)
	assert.Equal(t, []any{body, body}, received)

	// With the allowlist unset the loopback receiver is refused and gets nothing.
	require.Error(t, worker(webhook.Allowlist{}).Work(ctx, job(args(fixtures.WebhookCodebasicsID))))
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
	// test writes: a delivery kept as the dispatcher keeps it before it queues the job under test; no fixture holds one for a test that picks its own delivery id
	env.KeepWebhookDelivery(t, fixtures.AcmeID, fixtures.WebhookCodebasicsID, "msg_1", systemevent.EmailOpened, []byte(`{}`))

	clock := time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
	target := rcv.srv.URL // where the endpoint's deliveries go
	worker := func(allow webhook.Allowlist, timeout time.Duration) *jobs.DeliverWebhookWorker {
		return deliverWebhookWorker(env, toReceiver(target, webhook.NewClientAllowing(timeout, allow)), func() time.Time { return clock })
	}
	deliver := func(w *jobs.DeliverWebhookWorker) error {
		return w.Work(ctx, job(jobs.DeliverWebhookArgs{EndpointID: fixtures.WebhookCodebasicsID, DeliveryID: "msg_1"}))
	}
	state := func() *ent.WebhookEndpoint {
		return ws.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(ctx)
	}

	// A healthy endpoint carries no failure state.
	require.NoError(t, deliver(worker(rcv.allow, 2*time.Second)))
	assert.Nil(t, state().Edges.Health.ConsecutiveFailures)

	// A non-2xx answer: the run begins, with the status.
	rcv.setStatus(http.StatusServiceUnavailable)
	require.Error(t, deliver(worker(rcv.allow, 2*time.Second)))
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
	require.Error(t, deliver(worker(webhook.Allowlist{}, 2*time.Second)))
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
	require.Error(t, deliver(worker(slowAllow, 50*time.Millisecond)))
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

// disableHarness delivers to the WebhookCodebasics endpoint pointed at a receiver the test
// controls, with an injected clock, and reads back what a delivery left behind.
type disableHarness struct {
	t     *testing.T
	env   *testhelper.TestEnv
	rcv   *webhookReceiver
	clock time.Time
	w     *jobs.DeliverWebhookWorker
}

func newDisableHarness(t *testing.T) *disableHarness {
	t.Helper()
	env := testhelper.Setup(t)
	h := &disableHarness{t: t, env: env, rcv: newWebhookReceiver(t), clock: time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)}
	// test writes: a delivery kept as the dispatcher keeps it before it queues the job under test; no fixture holds one for a test that picks its own delivery id
	env.KeepWebhookDelivery(t, fixtures.AcmeID, fixtures.WebhookCodebasicsID, "msg_1", systemevent.EmailOpened, []byte(`{}`))
	h.w = deliverWebhookWorker(env, toReceiver(h.rcv.srv.URL, webhook.NewClientAllowing(2*time.Second, h.rcv.allow)), func() time.Time { return h.clock })
	return h
}

func (h *disableHarness) deliver() error {
	return h.w.Work(context.Background(), job(jobs.DeliverWebhookArgs{
		EndpointID: fixtures.WebhookCodebasicsID, DeliveryID: "msg_1",
	}))
}

func (h *disableHarness) endpoint() *ent.WebhookEndpoint {
	return h.env.DB.Scoped(fixtures.AcmeID).WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(context.Background())
}

// A 410 retires the endpoint on that delivery, whatever the run of failures so far.
func TestDeliverWebhookWorkerDisablesOnGone(t *testing.T) {
	h := newDisableHarness(t)
	ctx := t.Context()
	owners, err := h.env.DB.Scoped(fixtures.AcmeID).Membership().Query().Where(membership.RoleEQ(memberrole.Owner)).WithUser().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, owners)
	ownerEmails := lo.Map(owners, func(m *ent.Membership, _ int) string { return m.Edges.User.Email.String() })

	h.rcv.setStatus(http.StatusGone)
	require.Error(t, h.deliver(), "river still sees the failed delivery")

	e := h.endpoint()
	assert.NotNil(t, e.DisabledAt)
	require.NotNil(t, e.DisabledReason)
	assert.Equal(t, webhookdisabled.ReasonGone, *e.DisabledReason)

	// One mail to each owner, through the platform sender; the notice names the endpoint's origin only.
	msgs := h.env.SystemMail.Messages()
	notified := testhelper.MailRecipients(msgs)
	assert.ElementsMatch(t, ownerEmails, notified)
	for _, m := range msgs {
		assert.Contains(t, m.Subject, "webhook")
		assert.Contains(t, m.Text, "410")
		assert.Contains(t, m.Text, "https://codebasics.dev ", "the notice names the endpoint by its host")
	}

	// The Audit entry is the system actor's, and is the only one: the counter writes are not audited.
	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, h.env, events.NameAuditEntry), func(a *events.AuditEntry, _ int) bool {
		return a.Action == "webhook_endpoint.update"
	})
	targets := lo.Map(entries, func(a *events.AuditEntry, _ int) string { return a.TargetID })
	require.Equal(t, []string{testhelper.ID(fixtures.WebhookCodebasicsID)}, targets)
	assert.Equal(t, events.ActorSystem, entries[0].Actor.Kind)
	assert.Contains(t, entries[0].Diff, "disabled_at")

	// A delivery that was already enqueued finds the endpoint off: no request, no second mail.
	require.NoError(t, h.deliver())
	received := h.rcv.receivedJSON(t)
	assert.Equal(t, []any{map[string]any{}}, received, "only the delivery that met the 410")
	msgs = h.env.SystemMail.Messages()
	notified = testhelper.MailRecipients(msgs)
	assert.ElementsMatch(t, ownerEmails, notified)
}

func TestVerifySendingDomainWorker(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := dnstest.Resolver(t, nil).LookupTXT

	// Verified domain whose DNS vanished: flips, owner is emailed.
	w := jobs.NewVerifySendingDomainWorker(env.Unscoped, sendingdomains.New(env.Bus, nil, gone, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), time.Now))
	require.NoError(t, w.Work(ctx, job(jobs.VerifySendingDomainArgs{SendingDomainID: fixtures.SendingDomainVerifiedID})))
	msgs := env.SystemMail.Messages()
	alerted := testhelper.MailRecipients(msgs)
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, alerted)

	// A failing alert never fails the verification.
	env.SystemMail.SetErr(errors.New("smtp down"))
	require.NoError(t, jobs.NewVerifySendingDomainWorker(env.Unscoped, sendingdomains.New(env.Bus, nil, gone, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), time.Now)).
		Work(ctx, job(jobs.VerifySendingDomainArgs{SendingDomainID: fixtures.SendingDomainVerifiedID})))

	// Unknown domain id is an error.
	require.Error(t, w.Work(ctx, job(jobs.VerifySendingDomainArgs{SendingDomainID: 424242})))
}

// One tick queues a check of the domains due one, never-checked ones first: Acme's unverified
// domain, never checked, is queued with its Workspace, and its deleted one, never checked either,
// is not.
func TestRecheckSendingDomainsWorkerFansOut(t *testing.T) {
	e := newRiverEnv(t)

	require.NoError(t, jobs.NewRecheckSendingDomainsWorker(sendingdomains.NewRecheckSchedule(e.Unscoped)).Work(e.workCtx(), job(jobs.RecheckSendingDomainsArgs{})))

	checks := queuedArgs[jobs.VerifySendingDomainArgs](t, e.TestEnv, jobs.VerifySendingDomainArgs{}.Kind())
	checked := lo.Map(checks, func(args jobs.VerifySendingDomainArgs, _ int) int64 { return args.SendingDomainID })
	unverified, queued := lo.Find(checks, func(args jobs.VerifySendingDomainArgs) bool {
		return args.SendingDomainID == fixtures.SendingDomainUnverifiedID
	})
	require.True(t, queued, "the never-checked domain is queued")
	assert.Equal(t, int64(fixtures.AcmeID), unverified.WorkspaceID)
	assert.NotContains(t, checked, int64(fixtures.SendingDomainArchivedID), "a deleted domain is not checked")
	for _, k := range e.queued(t) {
		assert.Equal(t, "sending_domain_verify", k)
	}
}

func TestPurgeAuthAttemptsWorkerRemovesStaleRowsOnly(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()

	require.NoError(t, jobs.NewPruneWorker[jobs.PurgeAuthAttemptsArgs](jobs.Deps{Ent: e.DB, Clock: e.FixturesNow}).Work(ctx, job(jobs.PurgeAuthAttemptsArgs{})))

	_, err := e.DB.AuthAttempt.Get(ctx, fixtures.StaleLoginAttemptID)
	assert.True(t, ent.IsNotFound(err), "the stale row is purged")
	_, err = e.DB.AuthAttempt.Get(ctx, fixtures.FreshLoginAttemptID)
	assert.NoError(t, err, "the current row stays")
}

func TestEvaluateTriggerAndRunStepWorkers(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()

	c := e.Unscoped.Contact.GetX(ctx, fixtures.ContactLiamID)
	trigger := triggerOf(t, e.TestEnv, fixtures.AutomationJobsGreetingID)
	at := time.Now()
	// test writes: publish the Event to exercise the evaluation through the actual stored occurrence.
	require.NoError(t, e.Publisher().Publish(ctx, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, Action: trigger, OccurredAt: at, DedupID: "evt-liam-greeting",
	}))

	require.NoError(t, jobs.NewEvaluateTriggerWorker(e.Unscoped, testhelper.Module[*automations.StepExecution](e.TestEnv)).Work(ctx, job(jobs.EvaluateTriggerArgs{
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, Action: trigger, OccurredAt: at, SourceID: (events.Envelope{Name: events.NameCollected, DedupKey: "evt-liam-greeting"}).SourceID(),
	})))
	run := e.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID), automationrun.ContactID(c.ID)).OnlyX(ctx)
	first, wait, last := e.StepIDAt(t, run.ID, 0), e.StepIDAt(t, run.ID, 1), e.StepIDAt(t, run.ID, 2)
	steps := queuedRunSteps(t, e.TestEnv)
	require.Equal(t, []stepOfRun{{run.ID, first}}, steps, "the Enrollment is queued with its first step")

	// Step 1 sends and moves onto the wait, whose job is queued for its due moment; the wait,
	// past it, queues the last step; the last step completes the run without queueing more.
	w := jobs.NewRunStepWorker(e.Unscoped, stepperOf(e.TestEnv, resolvingTo(e.sender.sender)))
	require.NoError(t, w.Work(ctx, job(automations.RunStepArgs{RunID: run.ID, StepID: first})))
	sent := e.sender.recipients()
	assert.Equal(t, []string{lo.FromPtr(c.Email).String()}, sent)
	steps = queuedRunSteps(t, e.TestEnv)
	assert.Equal(t, []stepOfRun{{run.ID, first}, {run.ID, wait}}, steps, "reaching the wait queues its delayed job")
	require.NoError(t, w.Work(ctx, job(automations.RunStepArgs{RunID: run.ID, StepID: wait})))
	steps = queuedRunSteps(t, e.TestEnv)
	assert.Equal(t, []stepOfRun{{run.ID, first}, {run.ID, wait}, {run.ID, last}}, steps)
	require.NoError(t, w.Work(ctx, job(automations.RunStepArgs{RunID: run.ID, StepID: last})))
	sent = e.sender.recipients()
	assert.Equal(t, []string{lo.FromPtr(c.Email).String(), lo.FromPtr(c.Email).String()}, sent)
	assert.Equal(t, runstate.ProgressStateCompleted, e.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState)
	steps = queuedRunSteps(t, e.TestEnv)
	assert.Equal(t, []stepOfRun{{run.ID, first}, {run.ID, wait}, {run.ID, last}}, steps, "a finished run queues nothing")

	// An unknown run (erased with its Contact) is finished, not retried.
	require.NoError(t, w.Work(ctx, job(automations.RunStepArgs{RunID: 424242})))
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

// The Enrollment and the job that starts stepping it commit together: when the queue refuses the
// first step, no Enrollment is left behind, so the trigger's retry enrolls and queues it.
func TestEvaluateTriggerRetryAfterTheFirstStepFailedToQueueLeavesAQueuedEnrollment(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	args := jobs.EvaluateTriggerArgs{
		WorkspaceID: fixtures.AcmeID,
		ContactID:   fixtures.ContactLiamID,
		Action:      triggerOf(t, e.TestEnv, fixtures.AutomationJobsGreetingID),
		OccurredAt:  time.Now(),
		SourceID:    (events.Envelope{Name: events.NameCollected, DedupKey: "evt-liam-greeting"}).SourceID(),
	}
	// test writes: the retry must evaluate the same live Event already persisted.
	require.NoError(t, e.Publisher().Publish(ctx, &events.CollectedEvent{
		WorkspaceID: args.WorkspaceID, ContactID: args.ContactID, Action: args.Action, OccurredAt: args.OccurredAt, DedupID: "evt-liam-greeting",
	}))
	realQueue, err := jobs.NewInserter(e.SQLDB)
	require.NoError(t, err)
	w := jobs.NewEvaluateTriggerWorker(e.Unscoped, testhelper.Module[*automations.StepExecution](e.TestEnv))

	e.Bus.UseJobs(failingQueue{err: errors.New("queue is down")})
	require.Error(t, w.Work(ctx, job(args)), "the trigger fails when its first step cannot be queued")
	e.Bus.UseJobs(realQueue)
	require.NoError(t, w.Work(ctx, job(args)))

	run := e.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID), automationrun.ContactID(fixtures.ContactLiamID)).OnlyX(ctx)
	first := e.StepIDAt(t, run.ID, 0)
	steps := queuedRunSteps(t, e.TestEnv)
	require.Equal(t, []stepOfRun{{run.ID, first}}, steps, "the Enrollment has its first step queued")
}

func TestBroadcastWorkers(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	w := jobs.NewSendBroadcastWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, resolvingTo(e.sender.sender))))
	assert.Equal(t, 10*time.Minute, w.Timeout(nil))

	// Fan-out: one recipient job per eligible contact.
	require.NoError(t, w.Work(ctx, job(broadcasts.SendArgs{BroadcastID: fixtures.BroadcastPacedPlainID})))
	kinds := e.queued(t)
	require.NotEmpty(t, kinds)
	assert.Equal(t, []string{jobs.SendRecipientArgs{}.Kind()}, lo.Uniq(kinds), "the plan queued recipient jobs and nothing else")
	recs := e.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastPacedPlainID)).AllX(ctx)
	recipientIDs := lo.Map(recs, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	recipientJobs := queuedArgs[jobs.SendRecipientArgs](t, e.TestEnv, jobs.SendRecipientArgs{}.Kind())
	queuedRecipients := lo.Map(recipientJobs, func(args jobs.SendRecipientArgs, _ int) int64 { return args.RecipientID })
	require.ElementsMatch(t, recipientIDs, queuedRecipients)

	// Delivering every recipient finalizes the broadcast.
	rw := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, resolvingTo(e.sender.sender))))
	for _, r := range recs {
		require.NoError(t, rw.Work(ctx, job(jobs.SendRecipientArgs{RecipientID: r.ID, BroadcastID: fixtures.BroadcastPacedPlainID})))
	}
	audience := e.Unscoped.Contact.Query().Where(contact.IDIn(lo.Map(recs, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })...)).AllX(ctx)
	audienceEmails := lo.Map(audience, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.Email).String() })
	sent := e.sender.recipients()
	assert.ElementsMatch(t, audienceEmails, sent)
	assert.Equal(t, sendstate.Sent, e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedPlainID).SendState)

	// An empty audience finalizes in the plan phase and queues nothing more.
	require.NoError(t, w.Work(ctx, job(broadcasts.SendArgs{BroadcastID: fixtures.BroadcastPacedEmptyID})))
	recipientJobs = queuedArgs[jobs.SendRecipientArgs](t, e.TestEnv, jobs.SendRecipientArgs{}.Kind())
	emptyAudienceJobs := lo.Filter(recipientJobs, func(args jobs.SendRecipientArgs, _ int) bool {
		return args.BroadcastID == fixtures.BroadcastPacedEmptyID
	})
	assert.Empty(t, emptyAudienceJobs)

	// A resolver failure is a plain error: river retries it, spending an attempt.
	failing := jobs.NewSendBroadcastWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, failingResolver(errors.New("no integration")))))
	err := failing.Work(ctx, job(broadcasts.SendArgs{BroadcastID: fixtures.BroadcastPacedSecondID}))
	require.Error(t, err)
	var snooze *river.JobSnoozeError
	assert.NotErrorAs(t, err, &snooze, "a failure is not a snooze")

	// A suspended workspace holds: the job snoozes rather than fails. DmSuspended is suspended by the system in the fixtures and its Broadcast is sending.
	require.ErrorAs(t, w.Work(ctx, job(broadcasts.SendArgs{BroadcastID: fixtures.BroadcastDmSuspendedID})), &snooze)
	assert.Equal(t, sendpolicy.HoldBackoff, snooze.Duration, "a hold asks again after the hold backoff")
}

func TestSendRecipientWorkerRecordsTerminalFailure(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	ids := []int64{e.RecipientOf(ctx, fixtures.BroadcastDispatchAID, fixtures.ContactDispatchAliceID)}

	failing := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, resolvingTo(erroringSender()))))
	// Not the last attempt: the error surfaces for retry, row stays pending.
	err := failing.Work(ctx, job(jobs.SendRecipientArgs{RecipientID: ids[0], BroadcastID: fixtures.BroadcastDispatchAID}))
	require.Error(t, err)
	var snooze *river.JobSnoozeError
	assert.NotErrorAs(t, err, &snooze, "a failure spends an attempt: it is not a snooze")
	assert.True(t, stillPending(ctx, e.Unscoped, ids[0]))

	// Last attempt: the row is marked failed so the broadcast can finalize.
	last := job(jobs.SendRecipientArgs{RecipientID: ids[0], BroadcastID: fixtures.BroadcastDispatchAID})
	last.Attempt = last.MaxAttempts
	require.Error(t, failing.Work(ctx, last))
	assert.False(t, stillPending(ctx, e.Unscoped, ids[0]), "the last attempt fails the recipient so the broadcast can finalize")
}

// Every verified host is due, retired ones included: a retired host goes once its CNAME does.
func TestRecheckTrackingDomainsWorkerFansOutOneJobPerVerifiedHost(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	due := []int64{fixtures.TrackingDomainServingID, fixtures.TrackingDomainRetiredID, fixtures.TrackingDomainDNSVerifiedID}
	notDue := []int64{fixtures.TrackingDomainAcmeID, fixtures.TrackingDomainClaimID}

	mod := trackingdomains.New(e.Unscoped, e.Bus, trackingdomains.Config{Now: time.Now})
	require.NoError(t, jobs.NewRecheckTrackingDomainsWorker(mod).Work(ctx, job(jobs.RecheckTrackingDomainsArgs{})))

	checks := queuedArgs[jobs.VerifyTrackingDomainArgs](t, e.TestEnv, jobs.VerifyTrackingDomainArgs{}.Kind())
	checked := lo.Map(checks, func(args jobs.VerifyTrackingDomainArgs, _ int) int64 { return args.TrackingDomainID })
	assert.Subset(t, checked, due, "every verified host is checked, retired ones included")
	for _, id := range notDue {
		assert.NotContains(t, checked, id, "a host that is not verified is not checked")
	}
	kinds := e.queued(t)
	for _, k := range kinds {
		assert.Equal(t, "tracking_domain_verify", k)
	}
}

// emptyDelivery is a webhook delivery of name under id with an empty body.
func emptyDelivery(name, id string) events.WebhookDelivery {
	return events.WebhookDelivery{Name: name, Explicit: name == events.NameAuditEntry, ID: id, Body: func(context.Context) ([]byte, error) { return []byte(`{}`), nil }}
}
