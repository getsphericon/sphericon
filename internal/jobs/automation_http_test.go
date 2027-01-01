package jobs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// hookReceiver is a third party's endpoint: it records every call and answers as told.
type hookReceiver struct {
	srv   *httptest.Server
	addr  *url.URL
	allow webhook.Allowlist

	mu         sync.Mutex
	status     int
	retryAfter string
	answer     string
	calls      []hookCall
	// onCall runs when a call arrives, before the receiver answers: a test blocks it to hold
	// the call in flight.
	onCall func()
}

type hookCall struct {
	header http.Header
	body   string
}

func newHookReceiver(t *testing.T) *hookReceiver {
	t.Helper()
	r := &hookReceiver{status: http.StatusOK, onCall: func() {}}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		r.onCall()
		r.mu.Lock()
		defer r.mu.Unlock()
		r.calls = append(r.calls, hookCall{header: req.Header.Clone(), body: string(body)})
		if r.retryAfter != "" {
			w.Header().Set("Retry-After", r.retryAfter)
		}
		w.WriteHeader(r.status)
		_, _ = fmt.Fprint(w, r.answer)
	}))
	t.Cleanup(r.srv.Close)
	u, err := url.Parse(r.srv.URL)
	require.NoError(t, err)
	r.addr = u
	r.allow, err = webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)
	return r
}

// fixtureHookHost is the host the Quahog Rule and Automations call (fixtures/rule_versions.yml,
// fixtures/automation_versions.yml): http://hooks.quahog.test/notify.
const fixtureHookHost = "hooks.quahog.test"

// routed is client with the calls to the fixture hook host sent to the receiver: the request is
// the one the code made, only its address is the receiver's, and client's address checks judge
// that address. A .test host resolves nowhere, so a call it does not route fails.
func (r *hookReceiver) routed(client webhook.Doer) webhook.Doer {
	return routingDoer{to: r.addr, next: client}
}

type routingDoer struct {
	to   *url.URL
	next webhook.Doer
}

func (d routingDoer) Do(req *http.Request) (*http.Response, error) {
	if req.URL.Host == fixtureHookHost {
		req = req.Clone(req.Context())
		req.URL.Scheme, req.URL.Host, req.Host = d.to.Scheme, d.to.Host, ""
	}
	return d.next.Do(req)
}

func (r *hookReceiver) respond(status int, answer, retryAfter string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status, r.answer, r.retryAfter = status, answer, retryAfter
}

func (r *hookReceiver) received() []hookCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]hookCall(nil), r.calls...)
}

// callBodies is the body of each call, in the order they arrived.
func callBodies(calls []hookCall) []string {
	return lo.Map(calls, func(c hookCall, _ int) string { return c.body })
}

// decodedBodies is the JSON body of each call, decoded, in the order they arrived.
func decodedBodies(t *testing.T, calls []hookCall) []map[string]any {
	t.Helper()
	return lo.Map(calls, func(c hookCall, _ int) map[string]any {
		var body map[string]any
		require.NoError(t, json.Unmarshal([]byte(c.body), &body))
		return body
	})
}

// webhookIDs is the Standard Webhooks id a signed call carries, of each call in the order they
// arrived.
func webhookIDs(calls []hookCall) []string {
	return lo.Map(calls, func(c hookCall, _ int) string { return c.header.Get(standardwebhooks.HeaderWebhookID) })
}

// httpStepHarness works the HTTP step of Quinn's Enrollment in one of the Quahog HTTP
// Automations, whose steps are an HTTP step to the receiver and a tag step after it.
type httpStepHarness struct {
	*riverEnv

	rcv   *hookReceiver
	clock time.Time
}

func newHTTPStepHarness(t *testing.T) *httpStepHarness {
	t.Helper()
	return &httpStepHarness{riverEnv: newRiverEnv(t), rcv: newHookReceiver(t), clock: time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)}
}

// reachHTTPStep queues the step job of the Enrollment and runs it, which parks the Enrollment on
// the HTTP step's job of its own.
func (h *httpStepHarness) reachHTTPStep(t *testing.T, runID int64) {
	t.Helper()
	queueStep(t, h.TestEnv, runID)
	stepped := h.RunNextStep(t, h.stepper())
	require.True(t, stepped)
	httpJob := stepJob(t, h.TestEnv, runID, 0)
	httpJobs := h.JobsOf(t, automations.RunHTTPStepArgs{}.Kind())
	require.Equal(t, []map[string]any{httpJob}, httpJobs)
}

func (h *httpStepHarness) stepper() *automations.StepExecution {
	return stepperOf(h.TestEnv, resolvingTo(h.sender.sender))
}

func (h *httpStepHarness) worker(allow webhook.Allowlist) *jobs.RunHTTPStepWorker {
	steps := automations.NewHTTPStepExecution(automations.NewStepExecution(h.Bus, nil, nil, noFence, func() time.Time { return h.clock }), h.cipher, h.rcv.routed(webhook.NewClientAllowing(2*time.Second, allow)), httpcall.NewReceivers(func() time.Time { return h.clock }))
	return jobs.NewRunHTTPStepWorker(h.Unscoped, steps, lowestDraw)
}

// attempt works the HTTP step as river's attempt-th try; the last one is the job's MaxAttempts.
func (h *httpStepHarness) attempt(w *jobs.RunHTTPStepWorker, runID int64, attempt int) error {
	return h.attemptStep(w, runID, h.httpStepOf(runID), attempt)
}

// attemptStep is attempt on the job that names step, for an Enrollment whose Step can no longer
// be read.
func (h *httpStepHarness) attemptStep(w *jobs.RunHTTPStepWorker, runID int64, step automationstep.ID, attempt int) error {
	return w.Work(h.workCtx(), &river.Job[automations.RunHTTPStepArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts, CreatedAt: h.clock},
		Args:   automations.RunHTTPStepArgs{WorkspaceID: fixtures.QuahogID, RunID: runID, StepID: step},
	})
}

// httpStepOf is the id of the HTTP step of the Enrollment's version, its first Step in every
// Automation these tests run.
func (h *httpStepHarness) httpStepOf(runID int64) automationstep.ID {
	run := h.Unscoped.AutomationRun.GetX(context.Background(), runID)
	st, _ := automationstep.First(h.Unscoped.AutomationVersion.GetX(context.Background(), run.VersionID).Steps)
	return st.ID
}

func (h *httpStepHarness) run(runID int64) *automationrunView {
	r := h.Unscoped.AutomationRun.GetX(context.Background(), runID)
	return &automationrunView{status: r.ProgressState, step: lo.FromPtr(r.CurrentStepID), kind: r.FailureKind, httpStatus: r.FailureStatus, excerpt: r.FailureExcerpt}
}

type automationrunView struct {
	status     runstate.ProgressState
	step       automationstep.ID
	kind       *runstate.FailureKind
	httpStatus *int
	excerpt    *string
}

func TestHTTPStepContinuesAfterA2xxSigned(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookSignedID)

	require.NoError(t, h.attempt(h.worker(h.rcv.allow), runID, 1))

	calls := h.rcv.received()
	bodies := decodedBodies(t, calls)
	require.Equal(t, []map[string]any{{"email": fixtures.ContactQuahogQuinnEmail}}, bodies)
	assert.Equal(t, "Bearer slack-demo-token", calls[0].header.Get("Authorization"))
	wh, err := standardwebhooks.NewWebhook(webhookSecret)
	require.NoError(t, err)
	assert.NoError(t, wh.VerifyIgnoringTimestamp([]byte(calls[0].body), calls[0].header), "a step with a secret is signed")
	signedAt := strconv.FormatInt(h.clock.Unix(), 10)
	assert.Equal(t, signedAt, calls[0].header.Get("Webhook-Timestamp"), "dated by the Instance clock")

	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateActive, r.status)
	nextStep := h.StepIDAt(t, runID, 1)
	assert.Equal(t, nextStep, r.step, "the Enrollment moved past the HTTP step")
	nextJob := stepJob(t, h.TestEnv, runID, 1)
	queued := queuedSteps(t, h.TestEnv)
	assert.Equal(t, []map[string]any{nextJob}, queued, "and its next step is queued")
}

// The Instance works an HTTP step with its own workers: the Enrollment's step job parks it on the call,
// and the call's job makes one signed request and goes on to the next step.
func TestTheInstanceCallsAnHTTPStepAndGoesOn(t *testing.T) {
	rcv := newHookReceiver(t)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithWebhookReceiver(rcv.srv.URL))
	queueStep(t, env, fixtures.AutomationRunQuahogHookSignedID)

	env.PerformEnqueuedJobs(t, automations.RunStepArgs{}, automations.RunHTTPStepArgs{})

	calls := rcv.received()
	bodies := decodedBodies(t, calls)
	require.Equal(t, []map[string]any{{"email": fixtures.ContactQuahogQuinnEmail}}, bodies)
	wh, err := standardwebhooks.NewWebhook(webhookSecret)
	require.NoError(t, err)
	assert.NoError(t, wh.Verify([]byte(calls[0].body), calls[0].header))
	tags := tagNames(t, env, fixtures.ContactQuahogQuinnID)
	assert.Equal(t, []string{"notified"}, tags, "the step after the call ran")
}

// An HTTP step renders the Event that started the Enrollment as a Rule's http Action does (#752):
// `event.action` and `event.properties`, JSON-escaped, and a property the Event lacks empty.
func TestHTTPStepRendersTheTriggeringEventsProperties(t *testing.T) {
	// The Enrollment began on an http_demo Event; the body puts in its action, amount and plan and a
	// property it lacks.
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookEventID)

	require.NoError(t, h.attempt(h.worker(h.rcv.allow), runID, 1))

	calls := h.rcv.received()
	bodies := decodedBodies(t, calls)
	require.Equal(t, []map[string]any{{"action": "http_demo", "amount": "€49", "plan": `<b>Pro</b> "annual"`, "missing": ""}}, bodies)
}

func TestHTTPStepWithoutASecretIsUnsigned(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookUnsignedID)

	require.NoError(t, h.attempt(h.worker(h.rcv.allow), runID, 1))

	calls := h.rcv.received()
	bodies := decodedBodies(t, calls)
	require.Equal(t, []map[string]any{{"ok": true}}, bodies)
	assert.Empty(t, calls[0].header.Get(standardwebhooks.HeaderWebhookSignature))
	nextStep := h.StepIDAt(t, runID, 1)
	assert.Equal(t, nextStep, h.run(runID).step)
}

func TestHTTPStepDeliveredAgainAfterSuccessMakesNoNewCallOrNextJob(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	w := h.worker(h.rcv.allow)
	require.NoError(t, h.attempt(w, runID, 1))

	require.NoError(t, h.attempt(w, runID, 2))

	calls := h.rcv.received()
	callIDs := webhookIDs(calls)
	httpStep := h.httpStepOf(runID)
	assert.Equal(t, []string{fmt.Sprintf("automation_%d_%s", runID, httpStep)}, callIDs)
	r := h.run(runID)
	nextStep := h.StepIDAt(t, runID, 1)
	assert.Equal(t, nextStep, r.step)
	nextJob := stepJob(t, h.TestEnv, runID, 1)
	queued := queuedSteps(t, h.TestEnv)
	assert.Equal(t, []map[string]any{nextJob}, queued)
}

func TestHTTPStepFailsTheEnrollmentWhenRetriesAreSpent(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusServiceUnavailable, strings.Repeat("x", 3000), "")
	w := h.worker(h.rcv.allow)

	require.ErrorContains(t, h.attempt(w, runID, 1), "status 503")
	assert.Equal(t, runstate.ProgressStateActive, h.run(runID).status, "a retry is still to come")

	err := h.attempt(w, runID, automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts)
	require.ErrorContains(t, err, "status 503")
	var cancelled *rivertype.JobCancelError
	assert.NotErrorAs(t, err, &cancelled, "the spent attempt returns its retry to river")
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	httpStep := h.StepIDAt(t, runID, 0)
	assert.Equal(t, httpStep, r.step, "nothing is skipped")
	require.NotNil(t, r.kind)
	assert.Equal(t, runstate.FailureKindHTTPStatus, *r.kind)
	assert.Equal(t, http.StatusServiceUnavailable, *r.httpStatus)
	assert.Equal(t, strings.Repeat("x", webhook.ExcerptBytes), *r.excerpt)
	queued := queuedSteps(t, h.TestEnv)
	assert.Empty(t, queued, "a failed Enrollment queues no next step")
	calls := h.rcv.received()
	callIDs := webhookIDs(calls)
	wantID := fmt.Sprintf("automation_%d_01900000-0000-0000-0000-000000000001", runID) // the run and the HTTP Step's id
	assert.Equal(t, []string{wantID, wantID}, callIDs, "an ordinary retry retains the external request identity")
}

func TestHTTPStepAnsweredWithAClientErrorFailsAtOnce(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusNotFound, "gone", "")

	err := h.attempt(h.worker(h.rcv.allow), runID, 1)

	var cancelled *rivertype.JobCancelError
	require.ErrorAs(t, err, &cancelled)
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	assert.Equal(t, http.StatusNotFound, *r.httpStatus)
}

func TestHTTPStepToABlockedAddressFailsAtOnce(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)

	err := h.attempt(h.worker(webhook.Allowlist{}), runID, 1)

	var cancelled *rivertype.JobCancelError
	require.ErrorAs(t, err, &cancelled, "no retry opens a blocked address")
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	assert.Equal(t, runstate.FailureKindBlockedAddress, *r.kind)
	assert.Nil(t, r.httpStatus)
	assert.Empty(t, h.rcv.received())
}

func TestHTTPStepThatReachesNoListenerKeepsItsKindAndRetries(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.srv.Close()
	w := h.worker(h.rcv.allow)

	require.ErrorContains(t, h.attempt(w, runID, 1), "connection refused")
	assert.Equal(t, runstate.ProgressStateActive, h.run(runID).status, "a retry is still to come")

	require.ErrorContains(t, h.attempt(w, runID, automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts), "connection refused")
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	require.NotNil(t, r.kind)
	assert.Equal(t, runstate.FailureKindConnectionRefused, *r.kind)
	assert.Nil(t, r.httpStatus)
}

func TestHTTPStepWhoseBodyIsNotJSONFailsAtOnce(t *testing.T) {
	// Valid with no Contact at save time, not once a first name is put in unquoted.
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookNumberID)

	err := h.attempt(h.worker(h.rcv.allow), runID, 1)

	var cancelled *rivertype.JobCancelError
	require.ErrorAs(t, err, &cancelled)
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	assert.Equal(t, runstate.FailureKindInvalidBody, *r.kind)
	assert.Empty(t, h.rcv.received(), "nothing is sent")
	queued := queuedSteps(t, h.TestEnv)
	assert.Empty(t, queued)
}

func TestHTTPStepRateLimitSnoozesWithoutSpendingAnAttempt(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusTooManyRequests, "slow down", "120")

	// Even the last attempt is not failed by a 429: it snoozes.
	err := h.attempt(h.worker(h.rcv.allow), runID, automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts)

	var snooze *rivertype.JobSnoozeError
	require.ErrorAs(t, err, &snooze)
	assert.Equal(t, 120*time.Second, snooze.Duration)
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateActive, r.status)
	httpStep := h.StepIDAt(t, runID, 0)
	assert.Equal(t, httpStep, r.step)
	queued := queuedSteps(t, h.TestEnv)
	assert.Empty(t, queued)
}

func TestHTTPStepRateLimitEndsAtTheRetryHorizon(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusTooManyRequests, "", "")
	w := h.worker(h.rcv.allow)
	h.clock = h.clock.Add(webhook.HookRetryHorizon) // the job was created a horizon ago

	err := w.Work(h.workCtx(), &river.Job[automations.RunHTTPStepArgs]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3, CreatedAt: h.clock.Add(-webhook.HookRetryHorizon)},
		Args:   automations.RunHTTPStepArgs{WorkspaceID: fixtures.QuahogID, RunID: runID, StepID: h.StepIDAt(t, runID, 0)},
	})

	var cancelled *rivertype.JobCancelError
	require.ErrorAs(t, err, &cancelled)
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateFailed, r.status)
	assert.Equal(t, http.StatusTooManyRequests, *r.httpStatus)
	assert.Equal(t, runstate.FailureKindHTTPStatus, *r.kind)
}

// An HTTP step job whose Enrollment is gone (an Erasure of its Contact after the job was queued takes it
// with it) ends quietly and calls nothing: the queued job names a run no row holds.
func TestHTTPStepOfAMissingEnrollmentSendsNothing(t *testing.T) {
	h := newHTTPStepHarness(t)
	step := h.httpStepOf(fixtures.AutomationRunQuahogHookID)

	require.NoError(t, h.attemptStep(h.worker(h.rcv.allow), 424242, step, 1), "a missing run ends the job")

	assert.Empty(t, h.rcv.received())
	queued := queuedSteps(t, h.TestEnv)
	assert.Empty(t, queued)
}

func TestHTTPStepRunsOnAQueueOfItsOwn(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)

	// The RunStep job parks the Enrollment on the HTTP job, queued apart from the Webhook
	// deliveries, so a slow receiver can only hold its own workers.
	queueStep(t, h.TestEnv, runID)
	stepped := h.RunNextStep(t, h.stepper())
	require.True(t, stepped)

	httpJob := stepJob(t, h.TestEnv, runID, 0)
	httpJobs := h.JobsOf(t, automations.RunHTTPStepArgs{}.Kind())
	require.Equal(t, []map[string]any{httpJob}, httpJobs)
	listed := h.JobRowsOf(t, automations.RunHTTPStepArgs{}.Kind())
	queued := listed[0]
	assert.Equal(t, jobkind.QueueHTTPCalls, queued.Queue)
	assert.NotEqual(t, jobkind.QueueWebhooks, queued.Queue)
	assert.Equal(t, webhook.HookMaxAttempts(), queued.MaxAttempts)

	next := h.worker(h.rcv.allow).NextRetry(&river.Job[automations.RunHTTPStepArgs]{JobRow: &rivertype.JobRow{Attempt: 2, AttemptedAt: &h.clock}})
	want := h.clock.Add(54 * time.Second) // a minute less 10%
	assert.Equal(t, want, next)
}

func TestHTTPStepOnAnExitedRunCallsNothingAndQueuesNothing(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookExitedID)

	require.NoError(t, h.attempt(h.worker(h.rcv.allow), runID, 1))

	assert.Empty(t, h.rcv.received(), "no call after an exit")
	r := h.run(runID)
	assert.Equal(t, runstate.ProgressStateExited, r.status)
	httpStep := h.StepIDAt(t, runID, 0)
	assert.Equal(t, httpStep, r.step)
	queued := queuedSteps(t, h.TestEnv)
	assert.Empty(t, queued)
}

// A step job delivered again while its HTTP step is still in flight finds the Enrollment where it
// was (an HTTP step makes no move): the call is queued once, so the receiver is not called twice.
func TestAStepJobExecutedTwiceOnAnHTTPStepQueuesTheCallOnce(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.reachHTTPStep(t, runID)

	httpStep := h.StepIDAt(t, runID, 0)
	// test writes: the HTTP step job delivered a second time while the call is in flight is the operation under test: the call must be queued once
	require.NoError(t, h.stepper().Step(t.Context(), h.DB.Scoped(fixtures.QuahogID), runID, httpStep))

	httpJob := stepJob(t, h.TestEnv, runID, 0)
	httpJobs := h.JobsOf(t, automations.RunHTTPStepArgs{}.Kind())
	assert.Equal(t, []map[string]any{httpJob}, httpJobs)
}
