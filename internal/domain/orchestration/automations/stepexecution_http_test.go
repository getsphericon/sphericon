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
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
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

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionKeepsTemporaryFailuresActiveUntilRecovery(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Err)
	require.NoError(t, decision.Cancel)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)

	attempt := executionAttempt()
	attempt.Number = 2
	decision, err = automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: attempt})
	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err = s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the recovered call left the last Step")
	queued = env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionRecordsPermanentRefusalsAndCancels(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusNotFound, body: "gone"}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Cancel)
	require.NoError(t, decision.Err)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateFailed, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	require.NotNil(t, run.FailureKind)
	assert.Equal(t, automationrun.FailureKindHTTPStatus, *run.FailureKind)
	require.NotNil(t, run.FailureStatus)
	assert.Equal(t, http.StatusNotFound, *run.FailureStatus)
	require.NotNil(t, run.FailureExcerpt)
	assert.Equal(t, "gone", *run.FailureExcerpt)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
	read, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), s, run.AutomationID, runID)
	require.NoError(t, err)
	records := read.Edges.StepRecords
	recordedSteps := lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.ID { return r.StepID })
	require.Equal(t, []automationstep.ID{firstStep}, recordedSteps)
	assert.NotNil(t, records[0].LeftAt, "the HTTP step it failed on is left with the failure")
	assert.Nil(t, records[0].Outcome, "the Enrollment's end says why")
}

func TestHTTPExecutionRecordsTheExhaustedFailureAndReturnsItsRetry(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	attempt := executionAttempt()
	attempt.Number = attempt.Limit

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: attempt})

	require.NoError(t, err)
	require.Error(t, decision.Err)
	require.NoError(t, decision.Cancel)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateFailed, run.ProgressState)
	require.NotNil(t, run.FailureStatus)
	assert.Equal(t, http.StatusServiceUnavailable, *run.FailureStatus)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionRateLimitWaitsWithTheEnrollmentStillActive(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusTooManyRequests, retryAfter: "120"}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{Wait: 120 * time.Second}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionCancelsAnInvalidRenderedBody(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.OrScenariosID)
	runID := int64(fixtures.AutomationRunHTTPInvalidBodyPendingID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Cancel)
	require.NoError(t, decision.Err)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateFailed, run.ProgressState)
	require.NotNil(t, run.FailureKind)
	assert.Equal(t, automationrun.FailureKindInvalidBody, *run.FailureKind)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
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

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the original HTTP Step still ran")
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	assert.Equal(t, int64(fixtures.AutomationHTTPExecutionVersionID), run.VersionID)
}

func TestHTTPExecutionCannotAdvanceWithoutItsNextQueuedStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.Bus.UseJobs(nil)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.ErrorIs(t, err, events.ErrNoJobQueue)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID), "the move rolled back with its missing job")
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionIgnoresAnExitedEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPExitedID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusNotFound}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateExited, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionIgnoresAJobForAnotherStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusNotFound}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 1), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionIgnoresAnAlreadyAdvancedStep(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})
	require.NoError(t, err)

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusNotFound}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	run, err := s.AutomationRun().Get(t.Context(), runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the late attempt fails nothing")
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

// A queued attempt whose Enrollment is gone, as a Contact's Erasure leaves it (it deletes the Enrollment
// by its cascading foreign key), does nothing: erasedRunID names no Enrollment.
func TestHTTPExecutionIgnoresErasedWork(t *testing.T) {
	const erasedRunID = 938999
	env := testhelper.Setup(t)
	runID := int64(erasedRunID)
	s := env.DB.Scoped(fixtures.AcmeID)
	step := automationstep.MustParseID("01900000-0000-0000-0000-0000000e4a5e")

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, httpResponse{status: http.StatusNotFound}, executionNow).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: runID, StepID: step, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	_, err = s.AutomationRun().Get(t.Context(), runID)
	assert.True(t, ent.IsNotFound(err))
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestHTTPExecutionStopsWhenTheResponseCrossesTheRateLimitHorizon(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	attempt := executionAttempt()
	now := attempt.CreatedAt.Add(webhook.HookRetryHorizon - time.Second)
	response := httpResponse{status: http.StatusTooManyRequests, returned: func() { now = now.Add(2 * time.Second) }}

	decision, err := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, response, func() time.Time { return now }).ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: fixtures.AutomationRunHTTPPendingID, StepID: env.StepIDAt(t, fixtures.AutomationRunHTTPPendingID, 0), Attempt: attempt})

	require.NoError(t, err)
	require.Error(t, decision.Cancel)
	assert.Zero(t, decision.Wait)
	run, err := s.AutomationRun().Get(t.Context(), fixtures.AutomationRunHTTPPendingID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateFailed, run.ProgressState)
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
	exec := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, receiver, executionNow)

	_, err := exec.ExecuteHTTP(t.Context(), s, automations.ExecuteHTTPInput{RunID: fixtures.AutomationRunHTTPBelowAWaitID, StepID: env.StepIDAt(t, fixtures.AutomationRunHTTPBelowAWaitID, 1), Attempt: executionAttempt()})
	require.NoError(t, err)

	assert.Equal(t, []string{fmt.Sprintf("automation_%d_01900000-0000-0000-0000-000000000001", fixtures.AutomationRunHTTPBelowAWaitID)}, receiver.ids)
}
