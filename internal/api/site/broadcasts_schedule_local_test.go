package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The frontend schedules a draft at a local date and time, which the server reads on the Workspace's
// clock (ADR 0206): the person scheduling picks 9:30 in New York, whatever their browser's zone.
func TestSiteBroadcastsScheduleReadsTheTimeOnTheWorkspaceClock(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's time zone is the clock the schedule under test is read on
	_, err := testhelper.Module[*workspaces.Module](env).SetTimezone(t.Context(), env.DB.Scoped(fixtures.AcmeID), nil, "America/New_York")
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := scheduleForm("2027-01-15T09:30")

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	at := time.Time(scheduled.Schedule.Value.OneOf.MomentSchedule.At)
	assert.True(t, time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC).Equal(at), "got %v", at)
}

// A Workspace that has set no time zone keeps its clock in UTC (ADR 0057).
func TestSiteBroadcastsScheduleReadsTheTimeInUTCWhileTheWorkspaceHasNoTimeZone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := scheduleForm("2027-01-15T09:30")

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	at := time.Time(scheduled.Schedule.Value.OneOf.MomentSchedule.At)
	assert.True(t, time.Date(2027, time.January, 15, 9, 30, 0, 0, time.UTC).Equal(at), "got %v", at)
}

// A date its month does not have names no moment: the Schedule is refused at its field, and the
// draft stays a draft.
func TestSiteBroadcastsScheduleRefusesADayPastItsMonthsEndAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := scheduleForm("2027-02-30T09:30")

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "schedule.at")
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).SendState)
}

// The frontend schedules a draft for a local time in each Recipient's zone (ADR 0157): the draft reads
// back the union with the span, 10:00 at UTC+14 to 10:00 at UTC-12.
func TestSiteBroadcastsScheduleTakesALocalTimeAndReadsItsSpanBack(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{
		Revision: 1,
		Schedule: testhelper.SiteLocalTime(time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00"),
	}

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	local := scheduled.Schedule.Value.OneOf.LocalTimeSchedule
	starts, ends := time.Time(local.StartsAt), time.Time(local.EndsAt)
	assert.True(t, time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC).Equal(starts), "got %v", starts)
	assert.True(t, time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC).Equal(ends), "got %v", ends)
}

// Send now of a Broadcast scheduled by a local time (ADR 0157) sends at once whatever schedule it had,
// and drops it with the local date and time. BcZoned's Local is scheduled for 10:00 on 21 November.
func TestSiteBroadcastsSendOfAScheduledLocalTimeBroadcastSendsAtOnce(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	owner := env.SiteActor(t, fixtures.BcZonedOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.BcZonedID), BroadcastID: eid(fixtures.BroadcastBcZonedLocalID)}
	form := &siteapi.RevisionInput{Revision: 1}

	sent, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState, "it is sent, not waiting for the local time")
	assert.True(t, sent.Schedule.Null, "the local time is dropped with the schedule")
}

// A Broadcast sending under a Local-time schedule reports how it spread (ADR 0157): its first and
// last due moment, the Recipients not yet due, and the local time as what the estimate waits for.
// BcZoned's Backlog is sending with Bea and Nia due at 11:00 and Tomo at 18:00 on 4 March 2030.
func TestSiteBroadcastUnderALocalTimeReportsItsSpreadAndLimit(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcZonedOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.BcZonedID), BroadcastID: eid(fixtures.BroadcastBcZonedBacklogID)}

	sending, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	first, last := time.Date(2030, time.March, 4, 11, 0, 0, 0, time.UTC), time.Date(2030, time.March, 4, 18, 0, 0, 0, time.UTC)
	assert.True(t, first.Equal(time.Time(sending.Stats.FirstDueAt.Value)))
	assert.True(t, last.Equal(time.Time(sending.Stats.LastDueAt.Value)))
	assert.Equal(t, int32(3), sending.Stats.NotYetDueCount)
	progress := sending.Progress.Value
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitLocalTime), progress.LimitedBy)
	assert.WithinDuration(t, last, time.Time(progress.EstimatedCompletionAt.Value), time.Second, "Tomo's message goes as soon as it is due")
}

// Send now asks the share outside the Sending window without a time: it is now. Windowed's texters
// have Boston numbers and its window closes at 20:00; at 21:00 in New York all four wait.
func TestSiteOutsideWindowWithoutATimeIsAskedAboutNow(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	clock := testhelper.NewClock(time.Date(2027, time.January, 15, 21, 0, 0, 0, newYork))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	wendy := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.WindowedID)}
	form := &siteapi.SiteSendingWindowForecastInput{
		SegmentID:      eid(fixtures.SegmentWindowedAllID),
		SegmentVersion: siteapi.NewOptVersionNumber(1),
		Channel:        siteapi.BroadcastChannelSMS,
	}

	forecast, err := wendy.SiteSendingWindowForecastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(4), forecast.Held)
}

// scheduleAcmeDraftAt schedules Acme's draft at a local date and time, on the revision it holds.
func scheduleAcmeDraftAt(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, at siteapi.LocalDateTime) (*siteapi.SiteBroadcastSummary, error) {
	t.Helper()
	ctx := t.Context()
	// test writes: the local-time schedule is the operation under test: every caller asserts the Instance activity it records
	return c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)),
		Schedule: siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewSiteMomentScheduleInputSiteBroadcastScheduleInputSum(
			siteapi.SiteMomentScheduleInput{Kind: siteapi.SiteMomentScheduleInputKindMoment, At: at})},
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)})
}
