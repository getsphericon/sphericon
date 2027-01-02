package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// assertHTTPFailure asserts the failure of the NotifySlack automation's failed Enrollment: its closed
// error kind, the receiver's status and the start of its answer.
func assertHTTPFailure(t *testing.T, failed *externalapi.EnrollmentResource) {
	t.Helper()
	assert.Equal(t, externalapi.EnrollmentProgressStateFailed, failed.ProgressState)
	f, ok := failed.Failure.Get()
	require.True(t, ok)
	assert.Equal(t, externalapi.EnrollmentFailureKindHTTPStatus, f.Kind)
	assert.Equal(t, int32(503), f.Status.Or(0))
	assert.Equal(t, "upstream unavailable, try again later", f.Excerpt.Or(""))
}

func TestExternalEnrollmentsListAFailedEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsListParams{
		AutomationID:  entityIDString(fixtures.AutomationNotifySlackID),
		ProgressState: externalapi.NewOptEnrollmentProgressState(externalapi.EnrollmentProgressStateFailed),
	}

	listed, err := c.EnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	failed, found := lo.Find(listed.Items, func(e externalapi.EnrollmentResource) bool {
		return e.ID == entityIDString(fixtures.AutomationRunHTTPFailedID)
	})
	require.True(t, found, "the failed Enrollment is listed")
	assertHTTPFailure(t, &failed)
}

func TestExternalEnrollmentsReadAFailedEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunHTTPFailedID)}

	one, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	assertHTTPFailure(t, one)
}

func TestExternalEnrollmentsAreFilteredByStatus(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsListParams{
		AutomationID:  entityIDString(fixtures.AutomationWelcomeSeriesID),
		ProgressState: externalapi.NewOptEnrollmentProgressState(externalapi.EnrollmentProgressStateCompleted),
	}

	listed, err := c.EnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	want := env.Unscoped.AutomationRun.Query().Where(
		automationrun.AutomationID(fixtures.AutomationWelcomeSeriesID),
		automationrun.ProgressStateEQ(runstate.ProgressStateCompleted),
	).IDsX(t.Context())
	require.NotEmpty(t, want)
	ids := lo.Map(listed.Items, func(e externalapi.EnrollmentResource, _ int) int64 { return testhelper.Key(e.ID) })
	assert.ElementsMatch(t, want, ids)
}

// Another Workspace's Automation, and another Workspace's Enrollment, are not found.
func TestExternalEnrollmentsAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	for name, read := range map[string]func(context.Context) error{
		"the list of another Workspace's Automation": func(ctx context.Context) error {
			_, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationGlobexID)})
			return err
		},
		"another Workspace's Enrollment": func(ctx context.Context) error {
			_, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunErasableID)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := read(t.Context())

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
		})
	}
}

// An Enrollment of a date Trigger carries the occurrence it was made for (ADR 0126): its
// anniversary year (fixture Birthday greeting: Alice's for 2026).
func TestExternalEnrollmentsShowTheAnniversaryYearOfADateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunBirthdayGreetingAliceID)}

	dated, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	occurrence := externalapi.NewYearlyEnrollmentOccurrenceEnrollmentOccurrenceSum(externalapi.YearlyEnrollmentOccurrence{
		Recurrence: externalapi.YearlyEnrollmentOccurrenceRecurrenceYearly, Year: 2026,
	})
	assert.Equal(t, externalapi.NewOptEnrollmentOccurrence(externalapi.EnrollmentOccurrence{OneOf: occurrence}), dated.Occurrence)
}

// An Enrollment an Event began carries no occurrence.
func TestExternalEnrollmentOfAnEventTriggerShowsNoOccurrence(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunWelcomeCompletedID)}

	evented, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, evented.Occurrence.IsSet())
}

// An Enrollment of a once date Trigger carries the once date's one occurrence, and no year
// (fixture Renewal notice: Alice's).
func TestExternalEnrollmentsShowTheOnceOccurrence(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)

	listed, err := c.EnrollmentsList(t.Context(), externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationRenewalNoticeID)})
	require.NoError(t, err)

	listedIDs := lo.Map(listed.Items, func(e externalapi.EnrollmentResource, _ int) externalapi.EntityID { return e.ID })
	require.Equal(t, []externalapi.EntityID{entityIDString(fixtures.AutomationRunRenewalNoticeAliceID)}, listedIDs)
	occurrence := externalapi.NewOnceEnrollmentOccurrenceEnrollmentOccurrenceSum(externalapi.OnceEnrollmentOccurrence{
		Recurrence: externalapi.OnceEnrollmentOccurrenceRecurrenceOnce,
	})
	assert.Equal(t, externalapi.NewOptEnrollmentOccurrence(externalapi.EnrollmentOccurrence{OneOf: occurrence}), listed.Items[0].Occurrence)
}

// unfencedSteps runs the steps with sends that are not fenced against an exit on a connection of
// their own: the test's database is one transaction on one connection.
func unfencedSteps(env *testhelper.TestEnv) *automations.StepExecution {
	unfenced := func(ctx context.Context, _ *scoped.Scoped, _ int64, effect automations.Effect) error {
		return effect(ctx, nil)
	}
	effects := automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil)
	return automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), effects, unfenced, time.Now)
}

// A text the Provider throttles is its own Deferral: the Enrollment records since when it waits, why,
// and when the queued retry runs (ADR 0178).
func TestAThrottledSendIsRecordedAsADeferral(t *testing.T) {
	env := testhelper.Setup(t)
	step := unfencedSteps(env)
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_THROTTLED, 0)
	firstStep := env.StepIDAt(t, runID, 0)
	deferredAt := time.Now()

	// test writes: the Step whose refused send defers the Enrollment is the operation under test
	err := step.Step(t.Context(), scoped.New(env.DB, fixtures.AcmeID), runID, firstStep)

	require.NoError(t, err)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.WithinDuration(t, deferredAt, lo.FromPtr(run.DeferredSince), time.Second)
	assert.Equal(t, deferralcause.SlowDown, lo.FromPtr(run.DeferralCause))
	rows := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
	retries := lo.Map(rows, func(j *rivertype.JobRow, _ int) automations.RunStepArgs {
		var args automations.RunStepArgs
		require.NoError(t, json.Unmarshal(j.EncodedArgs, &args))
		return args
	})
	require.Equal(t, []automations.RunStepArgs{{WorkspaceID: fixtures.AcmeID, RunID: runID, StepID: firstStep}}, retries)
	assert.WithinDuration(t, rows[0].ScheduledAt, lo.FromPtr(run.ResumeAt), time.Second)
}

// An Enrollment whose send waits at its step reads since when, why and until when. Fixtures:
// AutomationRunDeferringDee waits for the send cap.
func TestExternalEnrollmentsReadTheWaitOfADeferredSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DeferringID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunDeferringDeeID)}

	waiting, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	since, ok := waiting.DeferredSince.Get()
	require.True(t, ok, "since when it waits")
	assert.Equal(t, time.Date(2030, 3, 4, 10, 0, 0, 0, time.UTC), time.Time(since).UTC())
	assert.Equal(t, externalapi.NewOptDeferralCause(externalapi.DeferralCauseSendCap), waiting.DeferralCause, "why")
	until, ok := waiting.ResumeAt.Get()
	require.True(t, ok, "until when")
	assert.Equal(t, time.Date(2030, 3, 4, 10, 10, 0, 0, time.UTC), time.Time(until).UTC())
}

// Once the Enrollment moves on, it reads no wait.
func TestExternalEnrollmentsReadNoWaitOnceTheDeferredSendWentOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	const runID = int64(fixtures.AutomationRunJobsSMSHelloDeferredID)
	firstStep := env.StepIDAt(t, runID, 0)
	// test writes: the retried Step that ends the Deferral is the operation under test
	require.NoError(t, unfencedSteps(env).Step(t.Context(), scoped.New(env.DB, fixtures.AcmeID), runID, firstStep))

	moved, err := c.EnrollmentsGet(t.Context(), externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(runID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.EnrollmentProgressStateCompleted, moved.ProgressState)
	assert.False(t, moved.DeferredSince.Set)
	assert.False(t, moved.DeferralCause.Set)
	assert.False(t, moved.ResumeAt.Set)
}

func TestExternalEnrollmentTimelineShowsTheReachedStepAndItsDueMoment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	one, err := c.EnrollmentsGet(t.Context(), externalapi.EnrollmentsGetParams{
		EnrollmentID: entityIDString(fixtures.AutomationRunWelcomeWaitingID),
	})
	require.NoError(t, err)
	step, found := lo.Find(one.Timeline, func(step externalapi.EnrollmentTimelineStep) bool {
		return step.StepID == one.CurrentStepID.Or(externalapi.StepID{})
	})
	require.True(t, found)
	assert.Equal(t, externalapi.AutomationStepKindWait, step.Kind)
	require.True(t, step.DueAt.Set)
	assert.Equal(t, one.ResumeAt, step.DueAt)
}
