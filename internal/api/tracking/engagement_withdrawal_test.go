package tracking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A refusal reaches back (ADR 0120): once a Destination refuses tracking, the opens and clicks
// recorded of its earlier messages are gone from the reports and a Broadcast's figures, the
// messages count as untracked, and an Order credited through one of their clicks has no credit.

// readerBroadcast is the ReaderMail Broadcast's figures as its Owner reads them, once the stamps'
// projection ran.
func readerBroadcast(t *testing.T, env *testhelper.TestEnv) siteapi.SiteEmailBroadcastFigures {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	rhea := env.SiteActor(t, fixtures.ReaderMailOwnerEmail)
	b, err := rhea.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.ReaderMailID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastReaderMailID)})
	require.NoError(t, err)
	return b.Stats
}

// refuseReader records the reader's refusal of tracking through /api and works the reach-back it
// starts.
func refuseReader(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReaderMailID, apitokens.ScopeContactsWrite))
	// test writes: the refusal recorded through /api is the operation under test: its reach-back deletes the opens, clicks and credit of the reader's earlier email
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactReaderMailReaderEmail, State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// An email opened and clicked, and an Order credited through its click, then a refusal: the open
// and the click leave the analytics report and the Broadcast's figures, the message counts as
// untracked, and the Order is credited to nothing.
func TestARefusalDeletesTheOpensClicksAndCreditOfTheDestinationsEarlierEmail(t *testing.T) {
	env := testhelper.Setup(t)
	before := readerBroadcast(t, env)
	emailBefore := emailReportOf(t, env, fixtures.ReaderMailOwnerEmail, fixtures.ReaderMailID).Current
	require.Equal(t, int32(1), before.OpenedCount.Value, "the open was counted")
	require.Equal(t, int32(1), before.ClickedCount)
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through the click")

	refuseReader(t, env)

	after := readerBroadcast(t, env)
	emailAfter := emailReportOf(t, env, fixtures.ReaderMailOwnerEmail, fixtures.ReaderMailID).Current
	assert.Zero(t, after.OpenedCount.Value, "the open is gone")
	assert.Zero(t, after.ClickedCount, "the click is gone")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
	assert.Equal(t, emailBefore.Opened.Value-1, emailAfter.Opened.Value, "the report lost the open")
	assert.Equal(t, emailBefore.Cohort.Clicked-1, emailAfter.Cohort.Clicked, "and the click")
	assert.Equal(t, emailBefore.Cohort.Tracked-1, emailAfter.Cohort.Tracked, "the message left the rates' cohort")
	assert.Equal(t, emailBefore.Cohort.Untracked+1, emailAfter.Cohort.Untracked, "and is counted beside it")
}

// The reach-back is idempotent: working it a second time, as a retry or a repeated refusal does,
// changes nothing more.
func TestARefusalsReachBackTwiceChangesNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	refuseReader(t, env)
	once := readerBroadcast(t, env)
	emailOnce := emailReportOf(t, env, fixtures.ReaderMailOwnerEmail, fixtures.ReaderMailID).Current

	env.EnqueueJob(t, jobs.TrackingWithdrawalArgs{
		WorkspaceID: fixtures.ReaderMailID, Channel: channels.Email, Destination: fixtures.ContactReaderMailReaderEmail,
	})
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	twice := readerBroadcast(t, env)
	emailTwice := emailReportOf(t, env, fixtures.ReaderMailOwnerEmail, fixtures.ReaderMailID).Current
	assert.Equal(t, once, twice)
	assert.Equal(t, emailOnce, emailTwice)
}

// What the open did stays (ADR 0120): the Enrollment the open started in an Automation triggered by
// opens keeps its place in the Automation's results, while the open itself leaves the report.
func TestARefusalKeepsTheEnrollmentItsDestinationsOpenStarted(t *testing.T) {
	env := testhelper.Setup(t)
	const message = fixtures.OutboundMessageAutomationOnOpenID
	trackingGet(t, env, openPath(t, env, message))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	before := automationReport(t, env, fixtures.AutomationOnOpenID)
	emailBefore := automationEmailFigures(t, before)
	require.EqualValues(t, 1, emailBefore.Opens.Value, "the open was counted")
	require.EqualValues(t, 1, before.Results.Current.Entered, "the open enrolled the Contact")

	acme := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsWrite))
	// test writes: the refusal recorded through /api is the operation whose effect on the report the test asserts
	_, err := acme.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: "alice.automation@example.com",
		State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	after := automationReport(t, env, fixtures.AutomationOnOpenID)
	emailAfter := automationEmailFigures(t, after)
	assert.Zero(t, emailAfter.Opens.Value, "the open is gone")
	assert.Equal(t, before.Results.Current.Entered, after.Results.Current.Entered, "the Enrollment stays")
}
