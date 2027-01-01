package tracking_test

import (
	"testing"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A refusal reaches back (ADR 0120): once a Destination refuses tracking, the opens and clicks
// recorded of its earlier messages are gone from the reports and a Broadcast's figures, the
// messages count as untracked, and an Order credited through one of their clicks has no credit.

// readerBroadcast is the ReaderMail Broadcast's report, once the stamps' projection ran.
func readerBroadcast(t *testing.T, env *testhelper.TestEnv) broadcasts.Report {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	report, err := testhelper.Module[*broadcasts.Views](env).Report(t.Context(), scoped.New(env.DB, fixtures.ReaderMailID), fixtures.BroadcastReaderMailID)
	require.NoError(t, err)
	return report
}

// refuseReader records the reader's refusal of tracking through /api and works the reach-back it
// starts.
func refuseReader(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReaderMailID, apitokens.ScopeContactsWrite))
	// test writes: the refusal recorded through /api is the operation under test: its reach-back deletes the opens, clicks and credit of the reader's earlier email
	_, err := testhelper.RecordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactReaderMailReaderEmail,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// An email opened and clicked, and an Order credited through its click, then a refusal: the open
// and the click leave the analytics report and the Broadcast's figures, the message counts as
// untracked, and the Order is credited to nothing.
func TestARefusalDeletesTheOpensClicksAndCreditOfTheDestinationsEarlierEmail(t *testing.T) {
	env := testhelper.Setup(t)
	before := readerBroadcast(t, env)
	emailBefore := emailReportOf(t, env, fixtures.ReaderMailID).Current
	require.Equal(t, 1, *before.Opened, "the open was counted")
	require.Equal(t, 1, before.Clicked)
	require.Equal(t, 1, before.Revenue.Orders, "the Order was credited through the click")

	refuseReader(t, env)

	after := readerBroadcast(t, env)
	emailAfter := emailReportOf(t, env, fixtures.ReaderMailID).Current
	assert.Zero(t, *after.Opened, "the open is gone")
	assert.Zero(t, after.Clicked, "the click is gone")
	assert.Equal(t, before.Untracked+1, after.Untracked, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
	// opens, clicked, tracked and untracked: the refusal takes the reader's message out of all but the last.
	assert.Equal(t, []int{2, 1, 2, 0}, []int{emailBefore.Opened, emailBefore.Cohort.Clicked, emailBefore.Cohort.Tracked, emailBefore.Cohort.Untracked})
	assert.Equal(t, []int{1, 0, 1, 1}, []int{emailAfter.Opened, emailAfter.Cohort.Clicked, emailAfter.Cohort.Tracked, emailAfter.Cohort.Untracked})
}

// The reach-back is idempotent: working it a second time, as a retry or a repeated refusal does,
// changes nothing more.
func TestARefusalsReachBackTwiceChangesNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	refuseReader(t, env)
	once := readerBroadcast(t, env)
	emailOnce := emailReportOf(t, env, fixtures.ReaderMailID).Current

	env.EnqueueJob(t, jobs.TrackingWithdrawalArgs{
		WorkspaceID: fixtures.ReaderMailID, Channel: channels.Email, Destination: fixtures.ContactReaderMailReaderEmail,
	})
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	twice := readerBroadcast(t, env)
	emailTwice := emailReportOf(t, env, fixtures.ReaderMailID).Current
	assert.Equal(t, once, twice)
	assert.Equal(t, emailOnce, emailTwice)
}

// What the open did stays (ADR 0120): the Enrollment an open started in an Automation triggered by
// opens keeps its place in the Automation's results, while the open itself leaves the report. The
// open and the Enrollment are rows of ReaderMail.
func TestARefusalKeepsTheEnrollmentItsDestinationsOpenStarted(t *testing.T) {
	env := testhelper.Setup(t)
	before := automationReport(t, env, fixtures.ReaderMailID, fixtures.AutomationReaderMailOnOpenID)
	counted := automationEmailFigures(t, before)
	require.Equal(t, 1, counted.Opens, "the open is counted")
	require.Equal(t, 1, before.Results.Current.Entered, "the open enrolled the Contact")
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReaderMailID, apitokens.ScopeContactsWrite))

	// test writes: the refusal recorded through /api is the operation whose effect on the report the test asserts
	_, err := testhelper.RecordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: "enrolled@readermail.test",
	})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	after := automationReport(t, env, fixtures.ReaderMailID, fixtures.AutomationReaderMailOnOpenID)
	left := automationEmailFigures(t, after)
	assert.Zero(t, left.Opens, "the open is gone")
	assert.Equal(t, before.Results.Current.Entered, after.Results.Current.Entered, "the Enrollment stays")
}
