package external_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A failed Enrollment of the NotifySlack automation carries its closed error kind, the
// receiver's status and the start of its answer.
func TestExternalEnrollmentsReadAFailedEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)

	listed, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{
		AutomationID:  entityIDString(fixtures.AutomationNotifySlackID),
		ProgressState: externalapi.NewOptEnrollmentProgressState(externalapi.EnrollmentProgressStateFailed),
	})
	require.NoError(t, err)
	failed, found := lo.Find(listed.Items, func(e externalapi.EnrollmentResource) bool {
		return e.ID == entityIDString(fixtures.AutomationRunHTTPFailedID)
	})
	require.True(t, found, "the failed Enrollment is listed")
	assert.Equal(t, externalapi.EnrollmentProgressStateFailed, failed.ProgressState)
	f, ok := failed.Failure.Get()
	require.True(t, ok)
	assert.Equal(t, externalapi.EnrollmentFailureKindHTTPStatus, f.Kind)
	assert.EqualValues(t, 503, f.Status.Or(0))
	assert.Equal(t, "upstream unavailable, try again later", f.Excerpt.Or(""))

	one, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{
		EnrollmentID: entityIDString(fixtures.AutomationRunHTTPFailedID),
	})
	require.NoError(t, err)
	assert.Equal(t, failed.Failure, one.Failure)
}

func TestExternalEnrollmentsAreFilteredByStatusAndScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)

	completed, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{
		AutomationID:  entityIDString(fixtures.AutomationWelcomeSeriesID),
		ProgressState: externalapi.NewOptEnrollmentProgressState(externalapi.EnrollmentProgressStateCompleted),
	})
	require.NoError(t, err)
	items := completed.Items
	require.NotEmpty(t, items)
	for _, e := range items {
		assert.Equal(t, externalapi.EnrollmentProgressStateCompleted, e.ProgressState)
		assert.Equal(t, entityIDString(fixtures.AutomationWelcomeSeriesID), e.AutomationID)
	}

	// Another Workspace's Automation, and another Workspace's Enrollment, are not found.
	_, err = c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{
		EnrollmentID: entityIDString(fixtures.AutomationRunErasableID),
	})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// An Enrollment of a date Trigger carries the occurrence it was made for (ADR 0126): its
// anniversary year (fixture Birthday greeting: Alice's for 2026). One an Event began carries none.
func TestExternalEnrollmentsShowTheAnniversaryYearOfADateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)

	dated, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{
		EnrollmentID: entityIDString(fixtures.AutomationRunBirthdayGreetingAliceID),
	})
	require.NoError(t, err)
	evented, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{
		EnrollmentID: entityIDString(fixtures.AutomationRunWelcomeCompletedID),
	})
	require.NoError(t, err)

	occurrence, ok := dated.Occurrence.Get()
	require.True(t, ok)
	occurrenceJSON := testhelper.JSONOf(t, &occurrence)
	assert.JSONEq(t, `{"recurrence":"yearly","year":2026}`, occurrenceJSON)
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
	occurrence, ok := listed.Items[0].Occurrence.Get()
	require.True(t, ok)
	occurrenceJSON := testhelper.JSONOf(t, &occurrence)
	assert.JSONEq(t, `{"recurrence":"once"}`, occurrenceJSON)
}

// unfencedSteps runs the steps with sends that are not fenced against an exit on a connection of
// their own: the test's database is one transaction on one connection.
func unfencedSteps(env *testhelper.TestEnv) *automations.StepExecution {
	unfenced := func(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
		return effect(ctx)
	}
	effects := automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil)
	return automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), effects, unfenced, time.Now)
}

// An Enrollment whose send waits at its step reads since when, why and until when (ADR 0178); once
// it moves on, it reads none. The Provider throttles the first text: its own Deferral.
func TestExternalEnrollmentsReadTheWaitOfADeferredSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	step := unfencedSteps(env)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(runID)}
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_THROTTLED, 0)

	deferredAt := time.Now()
	firstStep := env.StepIDAt(t, runID, 0)
	// test writes: the Step runs the send that the provider's refusal defers, which the test asserts
	err := step.Step(ctx, s, runID, firstStep)
	require.NoError(t, err)
	retry := env.JobSchedules(t, automations.RunStepArgs{}.Kind())[0]
	waiting, err := c.EnrollmentsGet(ctx, params)
	require.NoError(t, err)
	since, ok := waiting.DeferredSince.Get()
	require.True(t, ok, "since when it waits")
	assert.WithinDuration(t, deferredAt, time.Time(since), time.Second)
	assert.Equal(t, externalapi.NewOptDeferralCause(externalapi.DeferralCauseProvider), waiting.DeferralCause, "why")
	until, ok := waiting.ResumeAt.Get()
	require.True(t, ok, "until when")
	assert.WithinDuration(t, retry, time.Time(until), time.Second)

	env.RunQueuedSteps(t, step)
	moved, err := c.EnrollmentsGet(ctx, params)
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
