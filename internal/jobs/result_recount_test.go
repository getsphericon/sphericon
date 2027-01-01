package jobs_test

import (
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A new or changed Result is credited over the past (ADR 0404) by a run in the background, which
// gives what the live credit would have given.

// recount works the runs over the past that are queued, to their end.
func recount(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, workspaceresults.RecountArgs{})
}

// recountOneClick works one batch of one Event of the Workspace's only run, which then yields.
func recountOneClick(t *testing.T, env *testhelper.TestEnv, workspaceID int64) {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	run := s.ResultRecount().Query().OnlyIDX(t.Context())
	// test writes: the batch of the run is the operation under test
	out := testhelper.Module[*workspaceresults.Module](env).Recount(t.Context(), s,
		workspaceresults.RecountInput{RecountID: run, Until: env.FixturesNow(), Batch: 1})
	require.NoError(t, out.Err)
	require.True(t, out.Yield, "the run has more to walk")
}

// counting is how far the Workspace's Results are counted, as the list says: -1 for one that is
// counted whole.
func counting(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID int64) []float32 {
	t.Helper()
	list, err := env.SiteActor(t, owner).SiteWorkspaceResultsList(t.Context(),
		siteapi.SiteWorkspaceResultsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
	return lo.Map(list.Items, func(r siteapi.SiteWorkspaceResultResource, _ int) float32 {
		if v, ok := r.Counting.Get(); ok {
			return v
		}
		return -1
	})
}

// emporiumHistories are the message each Contact's Event is credited to, over the click histories
// of TestTheCreditGoesToTheMessageOfTheLastClickOnAnyChannel.
var emporiumHistories = map[int64][]int64{
	fixtures.ContactClickerSmsAfterEmailID: {fixtures.OutboundEmporiumSmsClickID},
	fixtures.ContactClickerEmailAfterSmsID: {fixtures.OutboundEmporiumEmailAfterSmsID},
	fixtures.ContactClickerSoftwareID:      {fixtures.OutboundEmporiumSoftwareAutomationID},
	fixtures.ContactClickerOutsideWindowID: {},
}

func emporiumEvents(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	emails := env.Unscoped.Contact.Query().Where(contact.IDIn(lo.Keys(emporiumHistories)...)).Select(contact.FieldEmail).StringsX(t.Context())
	// test writes: the Events whose credits are the subject
	env.ShopEmailEvents(t, fixtures.EmporiumID, emails, trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
}

// requireEmporiumCredits asserts each Contact's Event is credited as emporiumHistories says, the
// given number of times.
func requireEmporiumCredits(t *testing.T, env *testhelper.TestEnv, times int) {
	t.Helper()
	for contactID, messages := range emporiumHistories {
		// A report counts by Broadcast and Step, not by Contact and message, so the rows are read.
		credited, err := scoped.New(env.DB, fixtures.EmporiumID).ResultCredit().Query().Where(resultcredit.ContactID(contactID)).All(t.Context())
		require.NoError(t, err)
		ids := make([]int64, len(credited))
		for i, c := range credited {
			ids[i] = c.MessageID
		}
		want := []int64{}
		for range times {
			want = append(want, messages...)
		}
		assert.Equal(t, want, ids, "Contact %d", contactID)
	}
}

func TestANewResultIsCreditedForThePastAsIfItHadBeenThere(t *testing.T) {
	env := testhelper.Setup(t)
	env.FollowShortLink(t, "lmn996201s1")
	for range 3 {
		does(t, env, trialStarted)
	}

	id := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)

	before := counting(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	require.Equal(t, []float32{0}, before, "the run has not begun")
	partial := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	require.False(t, partial[0].Counting.Null, "the report says the figure is partial")
	now := env.FixturesNow()
	summary := summaryOf(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, id, now.AddDate(0, 0, -1), now)
	require.False(t, summary.Counting.Null, "and so does the Summary")

	recount(t, env)

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{3}, resultCounts(got))
	assert.Equal(t, []float32{1}, resultRates(got))
	assert.True(t, got[0].Counting.Null)
	after := counting(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	assert.Equal(t, []float32{-1}, after)
}

// A run goes on from its checkpoint, and an Event recorded while it is under way is counted once.
func TestARunStoppedMidwayEndsWithTheSameFigures(t *testing.T) {
	env := testhelper.Setup(t)
	emporiumEvents(t, env)
	addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)

	recountOneClick(t, env, fixtures.EmporiumID)
	midway := counting(t, env, "rita@revenue.test", fixtures.EmporiumID)
	require.Greater(t, midway[0], float32(0))
	require.Less(t, midway[0], float32(1))
	emporiumEvents(t, env)
	recountOneClick(t, env, fixtures.EmporiumID)
	further := counting(t, env, "rita@revenue.test", fixtures.EmporiumID)
	assert.Greater(t, further[0], midway[0])
	recount(t, env)

	requireEmporiumCredits(t, env, 2)
	whole := counting(t, env, "rita@revenue.test", fixtures.EmporiumID)
	assert.Equal(t, []float32{-1}, whole)
}

// A run whose job is gone is queued again by the hourly sweep, with nobody asking.
func TestTheSweepQueuesARunWhoseJobIsGone(t *testing.T) {
	env := testhelper.Setup(t)
	env.FollowShortLink(t, "lmn996201s1")
	does(t, env, trialStarted)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	env.DeleteJobs(t, workspaceresults.RecountArgs{})

	env.EnqueueJob(t, jobs.SweepResultRecountsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepResultRecountsArgs{}, workspaceresults.RecountArgs{})

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{1}, resultCounts(got))
}

func TestAMatcherChangedDuringItsRunShowsNothingOfTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	emporiumEvents(t, env)
	id := addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)
	recountOneClick(t, env, fixtures.EmporiumID)
	recountOneClick(t, env, fixtures.EmporiumID)
	rita := env.SiteActor(t, "rita@revenue.test")
	params := siteapi.SiteWorkspaceResultsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.EmporiumID), ResultID: id}

	// test writes: a new name starts no run
	require.NoError(t, rita.SiteWorkspaceResultsUpdate(t.Context(), resultOf("Trial", trialStarted), params))
	renamed := counting(t, env, "rita@revenue.test", fixtures.EmporiumID)
	assert.Greater(t, renamed[0], float32(0), "the run goes on")
	// test writes: the changed matcher is the write under test
	require.NoError(t, rita.SiteWorkspaceResultsUpdate(t.Context(), resultOf("Trial", "Call Booked"), params))
	restarted := counting(t, env, "rita@revenue.test", fixtures.EmporiumID)
	assert.Equal(t, []float32{0}, restarted, "another run starts")
	recount(t, env)

	broadcast, automation := emporiumCounts(t, env)
	assert.Equal(t, []int32{0}, broadcast)
	assert.Equal(t, []int32{0}, automation)
}

func TestAResultRemovedDuringItsRunLeavesNoCredit(t *testing.T) {
	env := testhelper.Setup(t)
	emporiumEvents(t, env)
	id := addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)
	recountOneClick(t, env, fixtures.EmporiumID)
	recountOneClick(t, env, fixtures.EmporiumID)

	rita := env.SiteActor(t, "rita@revenue.test")
	params := siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.EmporiumID), ResultID: id}

	// test writes: the removal is the write under test
	require.NoError(t, rita.SiteWorkspaceResultsDelete(t.Context(), params))
	recount(t, env)

	left, err := scoped.New(env.DB, fixtures.EmporiumID).ResultCredit().Query().IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

// The default turned to no tracking before the run: an Event recorded before that moment is counted
// and out of the rate, one recorded after it is credited to nothing, as live. An Order Completed
// takes its Order's credit, marked as the Order's is.
func TestARunOverAWithdrawnMessageGivesWhatTheLiveCreditGave(t *testing.T) {
	env := testhelper.Setup(t)
	env.FollowShortLink(t, "lmn996201s1")
	does(t, env, trialStarted)
	records(t, env, fixtures.LumenID, shopOrderInput(orders.ActionCompleted, "PAY-PAST"))
	// test writes: the default turned to no tracking is the write the run comes after
	env.TurnTrackingDefaultOff(t, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	does(t, env, trialStarted)

	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	recount(t, env)

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{1, 1}, resultCounts(got))
	assert.Equal(t, []float32{0, 0}, resultRates(got))
}

// A history Order Completed, and the one of a click, are counted on their Order's message.
func TestARunSendsOrderCompletedThroughItsOrder(t *testing.T) {
	env := testhelper.Setup(t)
	env.FollowShortLink(t, "lmn996201s1")
	records(t, env, fixtures.LumenID, shopOrderInput(orders.ActionCompleted, "PAY-1"))
	connectionOrder(t, env, fixtures.LumenID, &v1.Order{ExternalId: "PAY-3", Currency: "USD", Total: "20"}, connectionReport{
		at: env.FixturesNow().Add(-time.Hour), historical: true, phone: beaPhone,
	})

	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	recount(t, env)

	fresh, followed := creditsAndOrders(t, env)
	assert.Equal(t, fresh[1], fresh[0], "the Results are the Orders")
	assert.Equal(t, int32(1), followed[0])
}

// A Contact erased while the run waits leaves nothing of theirs to credit.
func TestARunCreditsNothingOfAnErasedPerson(t *testing.T) {
	env := testhelper.Setup(t)
	does(t, env, trialStarted)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)

	eraseIn(t, env, fixtures.LumenID, fixtures.ContactLumenBeaID)
	recount(t, env)

	figures := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(figures))
}
