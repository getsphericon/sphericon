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

// Fixtures: the one failed Enrollment of Acme's Automation "Notify Slack" got a 503 from its receiver.
func TestSiteEnrollmentsShowWhyAnEnrollmentFailed(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{
		WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationNotifySlackID),
		ProgressState: siteapi.NewOptEnrollmentProgressState(siteapi.EnrollmentProgressStateFailed), WithFailure: siteapi.NewOptBool(true),
	}

	failed, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(failed.Items, func(e siteapi.EnrollmentResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationRunHTTPFailedID)}, ids)
	assert.Equal(t, siteapi.NewOptEnrollmentFailure(siteapi.EnrollmentFailure{
		Kind: siteapi.EnrollmentFailureKindHTTPStatus, Status: siteapi.NewOptInt32(503), Excerpt: siteapi.NewOptString("upstream unavailable, try again later"),
	}), failed.Items[0].Failure)
}

// WithFailure keeps the Enrollments that failed: Emma's Enrollment in "Notify Slack" completed.
func TestSiteEnrollmentsWithAFailureLeaveOutTheRest(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{
		WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationNotifySlackID), WithFailure: siteapi.NewOptBool(true),
	}

	failed, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(failed.Items, func(e siteapi.EnrollmentResource, _ int) siteapi.EntityID { return e.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationRunHTTPFailedID)}, ids)
}

// The search keeps the Enrollments of the Contact it names, and leaves out Emma's.
func TestSiteEnrollmentsAreSearchedByContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{
		WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationNotifySlackID),
		Search: siteapi.NewOptString(testhelper.ID(fixtures.ContactIsabellaID)),
	}

	found, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(found.Items, func(e siteapi.EnrollmentResource, _ int) siteapi.EntityID { return e.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationRunHTTPFailedID)}, ids)
}

func TestSiteEnrollmentsOfAnotherWorkspacesAutomationAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationGlobexID)}

	_, err := john.SiteEnrollmentsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The frontend reads an Automation's skipped entries, filtered by Contact (ADR 0127).
func TestSiteSkippedEntriesOfAContact(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSkippedEntriesListParams{
		WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID), ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactEmmaID)),
	}

	skipped, err := mary.SiteSkippedEntriesList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(skipped.Items, func(e siteapi.SkippedEntryResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.SkippedEntryWelcomeEmmaID)}, ids)
	assert.Equal(t, siteapi.SkippedEntryReasonActiveEnrollment, skipped.Items[0].Reason)
}

func TestSiteSkippedEntriesOfAnotherWorkspacesAutomationAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSkippedEntriesListParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationGlobexID)}

	_, err := mary.SiteSkippedEntriesList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An Enrollment of a date Trigger carries the occurrence it was made for (ADR 0126): its
// anniversary year (fixture Birthday greeting: Alice's for 2026).
func TestSiteEnrollmentsShowTheAnniversaryYearOfADateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsGetParams{WorkspaceID: eid(fixtures.AcmeID), EnrollmentID: eid(fixtures.AutomationRunBirthdayGreetingAliceID)}

	dated, err := john.SiteEnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	occurrence := siteapi.NewYearlyEnrollmentOccurrenceEnrollmentOccurrenceSum(siteapi.YearlyEnrollmentOccurrence{
		Recurrence: siteapi.YearlyEnrollmentOccurrenceRecurrenceYearly, Year: 2026,
	})
	assert.Equal(t, siteapi.NewOptEnrollmentOccurrence(siteapi.EnrollmentOccurrence{OneOf: occurrence}), dated.Occurrence)
}

// An Enrollment of a once date Trigger carries the once date's one occurrence, and no year
// (fixture Renewal notice: Alice's).
func TestSiteEnrollmentsShowTheOnceOccurrence(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationRenewalNoticeID)}

	dated, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(dated.Items, func(e siteapi.EnrollmentResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationRunRenewalNoticeAliceID)}, ids)
	occurrence := siteapi.NewOnceEnrollmentOccurrenceEnrollmentOccurrenceSum(siteapi.OnceEnrollmentOccurrence{
		Recurrence: siteapi.OnceEnrollmentOccurrenceRecurrenceOnce,
	})
	assert.Equal(t, siteapi.NewOptEnrollmentOccurrence(siteapi.EnrollmentOccurrence{OneOf: occurrence}), dated.Items[0].Occurrence)
}
