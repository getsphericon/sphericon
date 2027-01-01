package jobs_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// recoverAfterFirstCall makes the receiver answer 503 to the first call and 200 to every one after.
func recoverAfterFirstCall(rcv *hookReceiver) {
	rcv.respond(http.StatusServiceUnavailable, "try later", "")
	rcv.onCall = func() {
		if len(rcv.received()) == 1 {
			rcv.respond(http.StatusOK, "", "")
		}
	}
}

func ruleEnroller(env *testhelper.TestEnv) rules.Enroller {
	return jobs.RuleEnroller(testhelper.Module[*automations.StepExecution](env))
}

func ruleOptOuter(env *testhelper.TestEnv) rules.OptOuter {
	return jobs.RuleOptOuter(testhelper.Module[*unsubscriberecording.Hand](env))
}

// httpRuleHarness works the pending call of a fixture Firing of RuleQuahogHook, whose Actions
// call the receiver and then apply a tag, the way river would.
type httpRuleHarness struct {
	env      *testhelper.TestEnv
	rcv      *hookReceiver
	firingID int64
	clock    time.Time
}

// pendingHTTPRule is the harness of the Firing, whose Actions job has run: the call is Pending on
// a job of its own.
func pendingHTTPRule(t *testing.T, env *testhelper.TestEnv, firingID int64) *httpRuleHarness {
	t.Helper()
	return &httpRuleHarness{env: env, rcv: newHookReceiver(t), firingID: firingID, clock: time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)}
}

func (h *httpRuleHarness) reload() *ent.RuleFiring {
	return h.env.Unscoped.RuleFiring.GetX(context.Background(), h.firingID)
}

func (h *httpRuleHarness) worker(client webhook.Doer) *jobs.RunRuleHTTPWorker {
	return jobs.NewRunRuleHTTPWorker(h.env.Unscoped, rules.NewHTTPExecution(rules.New(h.env.Cipher, h.env.Bus, testhelper.Module[*contacts.Module](h.env), testhelper.Module[*knownhosts.Module](h.env), testhelper.Module[*notifies.Module](h.env), func() time.Time { return h.clock }), client, httpcall.NewReceivers(func() time.Time { return h.clock })), lowestDraw)
}

func (h *httpRuleHarness) allowing() *jobs.RunRuleHTTPWorker {
	return h.worker(h.rcv.routed(webhook.NewClientAllowing(2*time.Second, h.rcv.allow)))
}

// attempt works the call's job as river's attempt-th try; the last one is the job's MaxAttempts.
func (h *httpRuleHarness) attempt(w *jobs.RunRuleHTTPWorker, attempt int) error {
	return w.Work(context.Background(), &river.Job[rules.HTTPArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: rules.HTTPArgs{}.InsertOpts().MaxAttempts, CreatedAt: h.clock},
		Args:   rules.HTTPArgs{WorkspaceID: fixtures.QuahogID, FiringID: h.firingID},
	})
}

func (h *httpRuleHarness) lastAttempt() int { return rules.HTTPArgs{}.InsertOpts().MaxAttempts }

// quahogHookActionID is the id of the http Action of every version of RuleQuahogHook (fixtures/rule_versions.yml).
const quahogHookActionID = "01J00000000000000000000001"

// callID is the webhook-id a receiver is handed for the Firing's call: the same on every try.
func (h *httpRuleHarness) callID() string {
	return fmt.Sprintf("rule_%d_%s", h.firingID, quahogHookActionID)
}

// callIDs are the webhook-id of each call the receiver got, in order.
func callIDs(calls []hookCall) []string {
	return lo.Map(calls, func(c hookCall, _ int) string { return c.header.Get(standardwebhooks.HeaderWebhookID) })
}

func TestAnHTTPActionIsPendingWhileTheActionsAfterItRun(t *testing.T) {
	env := testhelper.Setup(t)
	rcv := newHookReceiver(t)
	quahog := env.DB.Scoped(fixtures.QuahogID)

	// test writes: running the firing's actions is the operation under test: the HTTP action stays pending while the actions after it run
	require.NoError(t, rules.NewRunner(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now), ruleEnroller(env), ruleOptOuter(env)).Run(t.Context(), quahog, fixtures.RuleFiringQuahogHookToRunID))

	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringQuahogHookToRunID)
	results := f.Results
	require.Equal(t, []ruleaction.Outcome{ruleaction.Pending, ruleaction.Succeeded}, resultOutcomes(results), "the next Action does not wait for the call")
	assert.Equal(t, ruleaction.Result{Type: ruleaction.HTTP, Status: ruleaction.Pending}, results[0])
	assert.Nil(t, f.CompletedAt, "the Firing finishes when the call is recorded")
	tags := tagNames(t, env, fixtures.ContactQuahogQuinnID)
	assert.Equal(t, []string{"after-hook"}, tags)
	assert.Empty(t, rcv.received(), "the Actions job makes no call")
	httpJobs := env.JobsOf(t, rules.HTTPArgs{}.Kind())
	assert.Equal(t, []map[string]any{{"firing_id": float64(fixtures.RuleFiringQuahogHookToRunID), "index": float64(0), jobkind.WorkspaceArg: float64(fixtures.QuahogID)}}, httpJobs)
}

// The Instance works a Rule's HTTP Action with its own workers, from the Actions of a Firing to the call's
// recorded result.
func TestTheInstanceCallsTheHTTPActionOfAFiring(t *testing.T) {
	rcv := newHookReceiver(t)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithWebhookReceiver(rcv.srv.URL))
	env.EnqueueJob(t, rules.ActionsArgs{WorkspaceID: fixtures.QuahogID, FiringID: fixtures.RuleFiringQuahogHookToRunID})

	env.PerformEnqueuedJobs(t, rules.ActionsArgs{}, rules.HTTPArgs{})

	calls := rcv.received()
	ids := callIDs(calls)
	require.Equal(t, []string{fmt.Sprintf("rule_%d_%s", fixtures.RuleFiringQuahogHookToRunID, quahogHookActionID)}, ids)
	assert.Equal(t, "Bearer hunter2", calls[0].header.Get("Authorization"))
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringQuahogHookToRunID)
	assert.Equal(t, []ruleaction.Outcome{ruleaction.Succeeded, ruleaction.Succeeded}, resultOutcomes(f.Results))
	assert.NotNil(t, f.CompletedAt)
}

func TestAnHTTPActionPostsTheContactAndTheEventAndFinishesTheFiring(t *testing.T) {
	env := testhelper.Setup(t)
	// The body puts in the Contact's email, the Event's action, its plan and a property it lacks.
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookEventPendingID)

	require.NoError(t, h.attempt(h.allowing(), 1))

	calls := h.rcv.received()
	require.Equal(t, []string{h.callID()}, callIDs(calls))
	bodies := decodedBodies(t, calls)
	assert.Equal(t, []map[string]any{{"email": fixtures.ContactQuahogQuinnEmail, "event": "rule_http", "plan": `pro "plus"`, "missing": "[]"}}, bodies)
	assert.Equal(t, "Bearer hunter2", calls[0].header.Get("Authorization"))
	assert.NotEmpty(t, calls[0].header.Get(standardwebhooks.HeaderWebhookSignature), "a secret signs the call")
	f := h.reload()
	results := f.Results
	require.Equal(t, []ruleaction.Outcome{ruleaction.Succeeded, ruleaction.Succeeded}, resultOutcomes(results))
	assert.Equal(t, ruleaction.Result{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}, results[0])
	assert.NotNil(t, f.CompletedAt)
}

func TestAnHTTPActionRetriesAServerErrorWithoutRecordingIt(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	recoverAfterFirstCall(h.rcv)
	w := h.allowing()

	require.ErrorContains(t, h.attempt(w, 1), "status 503", "river retries the job")
	retrying := h.reload().Results
	assert.Equal(t, ruleaction.Pending, retrying[0].Status)

	require.NoError(t, h.attempt(w, 2))
	calls := h.rcv.received()
	assert.Equal(t, []string{h.callID(), h.callID()}, callIDs(calls), "a receiver recognizes retries of the same Action")
	f := h.reload()
	results := f.Results
	assert.Equal(t, ruleaction.Succeeded, results[0].Status)
	assert.NotNil(t, f.CompletedAt)
}

func TestAnHTTPActionThatKeepsFailingIsRecordedFailedWithTheStatusAndTheAnswerOnItsLastAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	h.rcv.respond(http.StatusInternalServerError, "boom", "")
	w := h.allowing()

	require.ErrorContains(t, h.attempt(w, h.lastAttempt()-1), "status 500")
	require.NoError(t, h.attempt(w, h.lastAttempt()))

	f := h.reload()
	results := f.Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Equal(t, "http_status 500: boom", results[0].Detail)
	assert.Equal(t, ruleaction.Succeeded, results[1].Status, "a failed Action does not cancel the others")
	assert.NotNil(t, f.CompletedAt)
}

func TestAnHTTPActionIsNotRetriedOnAClientError(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	h.rcv.respond(http.StatusNotFound, "gone", "")

	require.NoError(t, h.attempt(h.allowing(), 1), "a 404 would answer the same: the job ends")

	assert.Equal(t, []string{h.callID()}, callIDs(h.rcv.received()))
	results := h.reload().Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Equal(t, "http_status 404: gone", results[0].Detail)
}

func TestAnHTTPActionKeepsOnlyTheFirstKiBOfTheAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	h.rcv.respond(http.StatusBadRequest, strings.Repeat("x", 5000), "")

	require.NoError(t, h.attempt(h.allowing(), h.lastAttempt()))

	results := h.reload().Results
	assert.Equal(t, "http_status 400: "+strings.Repeat("x", webhook.ExcerptBytes), results[0].Detail)
}

func TestAnHTTPActionDoesNotCallABlockedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)

	// The Instance allowlist does not name the receiver's loopback address, and no retry opens it.
	require.NoError(t, h.attempt(h.worker(h.rcv.routed(webhook.NewClient(2*time.Second))), 1))

	assert.Empty(t, h.rcv.received())
	results := h.reload().Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Equal(t, string(webhookerror.BlockedAddress), results[0].Detail)
	assert.NotContains(t, results[0].Detail, fixtureHookHost, "the URL is a secret")
	assert.NotContains(t, results[0].Detail, h.rcv.srv.URL)
}

func TestAnHTTPActionWithABodyThatDoesNotRenderFailsWithoutCalling(t *testing.T) {
	env := testhelper.Setup(t)
	// Valid as saved (no Contact, no Event), invalid once the property is not a number.
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookNumberPendingID)

	require.NoError(t, h.attempt(h.allowing(), 1))

	assert.Empty(t, h.rcv.received())
	results := h.reload().Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Contains(t, results[0].Detail, "invalid_body: ")
	assert.NotNil(t, h.reload().CompletedAt)
}

func TestAnHTTPActionRateLimitSnoozesWithoutSpendingAnAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	h.rcv.respond(http.StatusTooManyRequests, "slow down", "120")

	// Even the last attempt is not failed by a 429: it snoozes.
	err := h.attempt(h.allowing(), h.lastAttempt())

	var snooze *rivertype.JobSnoozeError
	require.ErrorAs(t, err, &snooze)
	assert.Equal(t, 120*time.Second, snooze.Duration)
	results := h.reload().Results
	assert.Equal(t, ruleaction.Pending, results[0].Status)
}

func TestAnHTTPActionRateLimitEndsAtTheRetryHorizon(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	h.rcv.respond(http.StatusTooManyRequests, "", "")
	w := h.allowing()
	h.clock = h.clock.Add(webhook.HookRetryHorizon) // the job was created a horizon ago

	err := w.Work(t.Context(), &river.Job[rules.HTTPArgs]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3, CreatedAt: h.clock.Add(-webhook.HookRetryHorizon)},
		Args:   rules.HTTPArgs{WorkspaceID: fixtures.QuahogID, FiringID: h.firingID},
	})

	require.NoError(t, err)
	results := h.reload().Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Equal(t, "http_status 429", results[0].Detail)
}

func TestAnHTTPActionAlreadyRecordedIsNotCalledAgain(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)
	w := h.allowing()
	require.NoError(t, h.attempt(w, 1))

	require.NoError(t, h.attempt(w, 2), "a redelivered job")

	assert.Equal(t, []string{h.callID()}, callIDs(h.rcv.received()))
}

func TestAnHTTPActionOfAnErasedFiringCallsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, 999999) // a Firing that is gone: no row holds this id

	require.NoError(t, h.attempt(h.allowing(), 1))

	assert.Empty(t, h.rcv.received())
}

func TestAnHTTPActionRunsOnAQueueOfItsOwnWithTheRetryHorizonOfAHook(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookPendingID)

	// The Actions job queues the call with the options its args declare.
	opts := rules.HTTPArgs{}.InsertOpts()
	assert.Equal(t, jobkind.QueueHTTPCalls, opts.Queue)
	assert.NotEqual(t, jobkind.QueueWebhooks, opts.Queue)
	assert.Equal(t, webhook.HookMaxAttempts(), opts.MaxAttempts)
	assert.True(t, opts.UniqueOpts.ByArgs, "a redelivered Actions job does not queue the call twice")

	next := h.allowing().NextRetry(&river.Job[rules.HTTPArgs]{JobRow: &rivertype.JobRow{Attempt: 2, AttemptedAt: &h.clock}})
	want := h.clock.Add(54 * time.Second) // a minute less 10%
	assert.Equal(t, want, next)
}
