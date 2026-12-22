package automations_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

type httpResponse struct {
	status     int
	body       string
	retryAfter string
	returned   func()
}

func (r httpResponse) Do(*http.Request) (*http.Response, error) {
	if r.returned != nil {
		r.returned()
	}
	return &http.Response{StatusCode: r.status, Body: io.NopCloser(strings.NewReader(r.body)), Header: http.Header{"Retry-After": []string{r.retryAfter}}}, nil
}

func noFence(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
	return effect(ctx)
}

func httpExecution(env *testhelper.TestEnv, cipher *secrets.Cipher, now func() time.Time, client webhook.Doer) *automations.HTTPStepExecution {
	steps := automations.NewStepExecution(env.Bus, nil, nil, noFence, now)
	return automations.NewHTTPStepExecution(steps, cipher, client)
}

func executionNow() time.Time {
	return time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
}

func executionAttempt() jobrun.Attempt {
	now := executionNow()
	return jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: now}
}

// The fixture HTTP step is its version's last: a call that succeeds leaves it and completes the
// Enrollment in the same move, on that Step, with nothing queued after it.
func TestHTTPExecutionOnTheLastStepCompletesTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionKeepsTemporaryFailuresActiveUntilRecovery(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusServiceUnavailable}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Err)
	require.NoError(t, decision.Cancel)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)

	attempt := executionAttempt()
	attempt.Number = 2
	decision, err = httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: attempt})
	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err = s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "the recovered call left the last Step")
	queued = env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionRecordsPermanentRefusalsAndCancels(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusNotFound, body: "gone"}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Cancel)
	require.NoError(t, decision.Err)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateFailed, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	require.NotNil(t, run.FailureKind)
	assert.Equal(t, runstate.FailureKindHTTPStatus, *run.FailureKind)
	require.NotNil(t, run.FailureStatus)
	assert.Equal(t, http.StatusNotFound, *run.FailureStatus)
	require.NotNil(t, run.FailureExcerpt)
	assert.Equal(t, "gone", *run.FailureExcerpt)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
	read, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), s, runID)
	require.NoError(t, err)
	records := read.Edges.StepRecords
	recordedSteps := lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.ID { return r.StepID })
	require.Equal(t, []automationstep.ID{firstStep}, recordedSteps)
	assert.NotNil(t, records[0].LeftAt, "the HTTP step it failed on is left with the failure")
	assert.Nil(t, records[0].Outcome, "the Enrollment's end says why")
}

func TestHTTPExecutionKeepsTheEnrollmentsPinnedVersionAfterPublish(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	a := testhelper.Module[*automations.Module](env)
	replaced := steps(automationstep.ApplyTag{Tag: "replaced-http"})
	_, err := a.Update(t.Context(), s, fixtures.AutomationHTTPExecutionID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHTTPExecutionID)), Steps: replaced})
	require.NoError(t, err)
	_, err = a.Publish(t.Context(), s, fixtures.AutomationHTTPExecutionID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHTTPExecutionID))
	require.NoError(t, err)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "the original HTTP Step still ran")
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	assert.Equal(t, int64(fixtures.AutomationHTTPExecutionVersionID), run.VersionID)
}

func TestHTTPExecutionCannotAdvanceWithoutItsNextQueuedStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.Bus.UseJobs(nil)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.ErrorIs(t, err, events.ErrNoJobQueue)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID), "the move rolled back with its missing job")
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionIgnoresAJobForAnotherStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusNotFound}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 1), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionIgnoresAnAlreadyAdvancedStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})
	require.NoError(t, err)

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusNotFound}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "the late attempt fails nothing")
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

// A failure of ours on the last attempt has no retry to repair it, so it ends the Enrollment as the
// receiver's would: here the call's sealed URL does not open.
func TestHTTPExecutionThatFailsBeforeTheCallOnItsLastAttemptFailsTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	otherKey, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	last := jobrun.Attempt{Number: 3, Limit: 3, CreatedAt: executionNow()}

	_, err = httpExecution(env, otherKey, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: last})

	require.Error(t, err)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateFailed, run.ProgressState)
	assert.Equal(t, runstate.FailureKindExecution, lo.FromPtr(run.FailureKind))
}

// A give-up that cannot be written, here for want of the job queue its Event needs, is tried again:
// ending the job would leave the Enrollment on its Step for good.
func TestHTTPExecutionWhoseGiveUpFailsWaitsToTryAgain(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.Bus.UseJobs(nil)
	last := jobrun.Attempt{Number: 3, Limit: 3, CreatedAt: executionNow()}

	decision, err := httpExecution(env, env.Cipher, executionNow, httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: last})

	require.NoError(t, err)
	assert.Positive(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
}

// A final failure of a Step the Enrollment left meanwhile does not end it on the Step it stands on now.
func TestHTTPExecutionThatFailsLateLeavesAMovedEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPBelowAWaitID)
	s := env.DB.Scoped(fixtures.AcmeID)
	response := httpResponse{status: http.StatusNotFound, returned: func() {
		// test writes: another writer moving the Enrollment while the call is in flight is the race under test
		env.Unscoped.AutomationRun.UpdateOneID(runID).SetCurrentStepID(env.StepIDAt(t, runID, 0)).ExecX(t.Context())
	}}

	_, err := httpExecution(env, env.Cipher, executionNow, response).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 1), Attempt: executionAttempt()})

	require.NoError(t, err)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
}

func TestHTTPExecutionStopsWhenTheResponseCrossesTheRateLimitHorizon(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	attempt := executionAttempt()
	now := attempt.CreatedAt.Add(webhook.HookRetryHorizon - time.Second)
	response := httpResponse{status: http.StatusTooManyRequests, returned: func() { now = now.Add(2 * time.Second) }}

	decision, err := httpExecution(env, env.Cipher, func() time.Time { return now }, response).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: fixtures.AutomationRunHTTPPendingID, StepID: env.StepIDAt(t, fixtures.AutomationRunHTTPPendingID, 0), Attempt: attempt})

	require.NoError(t, err)
	require.Error(t, decision.Cancel)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), fixtures.AutomationRunHTTPPendingID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateFailed, run.ProgressState)
	require.NotNil(t, run.FailureStatus)
	assert.Equal(t, http.StatusTooManyRequests, *run.FailureStatus)
}

// callIDs is a receiver that answers 200 and keeps the webhook id of each call.
type callIDs struct{ ids []string }

func (c *callIDs) Do(r *http.Request) (*http.Response, error) {
	c.ids = append(c.ids, r.Header.Get("Webhook-Id"))
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
}

// An HTTP call's id names the run and the Step id, not where the Step stands (ADR 0122): the
// HTTP step below a wait is called under the id it has first in another Automation's version.
func TestHTTPCallIDNamesTheRunAndTheStepWhereverItStands(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	receiver := &callIDs{}
	exec := httpExecution(env, env.Cipher, executionNow, receiver)

	_, err := exec.ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: fixtures.AutomationRunHTTPBelowAWaitID, StepID: env.StepIDAt(t, fixtures.AutomationRunHTTPBelowAWaitID, 1), Attempt: executionAttempt()})
	require.NoError(t, err)

	assert.Equal(t, []string{fmt.Sprintf("automation_%d_01900000-0000-0000-0000-000000000001", fixtures.AutomationRunHTTPBelowAWaitID)}, receiver.ids)
}
