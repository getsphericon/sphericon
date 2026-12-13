package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteEnrollmentsShowWhyAnEnrollmentFailed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	listed, err := c.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceId:   testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		AutomationId:  testhelper.EID[siteapi.EntityId](fixtures.AutomationNotifySlackID),
		ProgressState: siteapi.NewOptEnrollmentProgressState(siteapi.EnrollmentProgressStateFailed),
		WithFailure:   siteapi.NewOptBool(true),
	})
	require.NoError(t, err)
	failedRun, found := lo.Find(listed.Items, func(e siteapi.EnrollmentResource) bool {
		return e.ID == testhelper.EID[siteapi.EntityId](fixtures.AutomationRunHTTPFailedID)
	})
	require.True(t, found)
	other, err := c.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationNotifySlackID),
		WithFailure: siteapi.NewOptBool(true), Search: siteapi.NewOptString(testhelper.ID(fixtures.ContactEmmaID)),
	})
	require.NoError(t, err)
	assert.Empty(t, other.Items)
	f, ok := failedRun.Failure.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.EnrollmentFailureKindHTTPStatus, f.Kind)
	assert.EqualValues(t, 503, f.Status.Or(0))
	assert.Equal(t, "upstream unavailable, try again later", f.Excerpt.Or(""))

	_, err = c.SiteEnrollmentsGet(ctx, siteapi.SiteEnrollmentsGetParams{
		WorkspaceId:  testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationNotifySlackID),
		EnrollmentId: testhelper.EID[siteapi.EntityId](fixtures.AutomationRunHTTPFailedID),
	})
	require.NoError(t, err)

	_, err = c.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationGlobexID),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The console reads an Automation's skipped entries, filtered by Contact (ADR 0127).
func TestSiteSkippedEntriesOfAContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	listed, err := c.SiteSkippedEntriesList(ctx, siteapi.SiteSkippedEntriesListParams{
		WorkspaceId:  testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationWelcomeSeriesID),
		ContactId:    siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactEmmaID)),
	})
	require.NoError(t, err)
	skippedIDs := lo.Map(listed.Items, func(e siteapi.SkippedEntryResource, _ int) siteapi.EntityId { return e.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.SkippedEntryWelcomeEmmaID)}, skippedIDs)
	assert.Equal(t, siteapi.SkippedEntryReasonActiveEnrollment, listed.Items[0].Reason)

	_, err = c.SiteSkippedEntriesList(ctx, siteapi.SiteSkippedEntriesListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationGlobexID),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An Enrollment of a date Trigger carries the occurrence it was made for (ADR 0126): its
// anniversary year (fixture Birthday greeting: Alice's for 2026).
func TestSiteEnrollmentsShowTheAnniversaryYearOfADateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	dated, err := c.SiteEnrollmentsGet(t.Context(), siteapi.SiteEnrollmentsGetParams{
		WorkspaceId:  testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationBirthdayGreetingID),
		EnrollmentId: testhelper.EID[siteapi.EntityId](fixtures.AutomationRunBirthdayGreetingAliceID),
	})
	require.NoError(t, err)

	occurrence, ok := dated.Occurrence.Get()
	require.True(t, ok)
	occurrenceJSON := testhelper.JSONOf(t, &occurrence)
	assert.JSONEq(t, `{"recurrence":"yearly","year":2026}`, occurrenceJSON)
}

// An Enrollment of a once date Trigger carries the once date's one occurrence, and no year
// (fixture Renewal notice: Alice's).
func TestSiteEnrollmentsShowTheOnceOccurrence(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	listed, err := c.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationRenewalNoticeID),
	})
	require.NoError(t, err)

	enrollmentIDs := lo.Map(listed.Items, func(e siteapi.EnrollmentResource, _ int) siteapi.EntityId { return e.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.AutomationRunRenewalNoticeAliceID)}, enrollmentIDs)
	occurrence, ok := listed.Items[0].Occurrence.Get()
	require.True(t, ok)
	occurrenceJSON := testhelper.JSONOf(t, &occurrence)
	assert.JSONEq(t, `{"recurrence":"once"}`, occurrenceJSON)
}
