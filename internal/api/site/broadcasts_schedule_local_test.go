package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The console schedules a draft at a local date and time, which the server reads on the Workspace's
// clock (ADR 0206): the person scheduling picks 9:30 in New York, whatever their browser's zone.
func TestSiteScheduleReadsTheTimeOnTheWorkspaceClock(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	_, err := john.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{Timezone: "America/New_York"},
		siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	scheduled, err := scheduleAcmeDraftAt(t, env, john, "2027-01-15T09:30")

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC), time.Time(scheduled.Schedule.Value.OneOf.MomentSchedule.At), 0)
}

// The console schedules a draft for a local time in each Recipient's zone (ADR 0157): the draft reads
// back the union with the span, 10:00 at UTC+14 to 10:00 at UTC-12.
func TestSiteScheduleTakesALocalTimeAndReadsItsSpanBack(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	ctx := t.Context()
	// test writes: the local-time schedule is the operation under test, and its answer is what is asserted
	scheduled, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)),
		Schedule: siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewLocalTimeScheduleInputSiteBroadcastScheduleInputSum(
			siteapi.LocalTimeScheduleInput{Kind: siteapi.LocalTimeScheduleInputKindLocalTime, Date: time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), Time: "10:00"})},
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastDraftID)})

	require.NoError(t, err)
	local := scheduled.Schedule.Value.OneOf.LocalTimeSchedule
	assert.WithinDuration(t, time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC), time.Time(local.StartsAt), 0)
	assert.WithinDuration(t, time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC), time.Time(local.EndsAt), 0)
}

// A Workspace that has set no time zone keeps its clock in UTC (ADR 0057).
func TestSiteScheduleReadsTheTimeInUTCWhileTheWorkspaceHasNoTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	scheduled, err := scheduleAcmeDraftAt(t, env, env.SiteActor(t, fixtures.OwnerJohnEmail), "2027-01-15T09:30")

	require.NoError(t, err)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 9, 30, 0, 0, time.UTC), time.Time(scheduled.Schedule.Value.OneOf.MomentSchedule.At), 0)
}

// scheduleAcmeDraftAt schedules Acme's draft at a local date and time, on the revision it holds.
func scheduleAcmeDraftAt(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, at siteapi.LocalDateTime) (*siteapi.SiteBroadcastSummary, error) {
	t.Helper()
	ctx := t.Context()
	// test writes: the local-time schedule is the operation under test: every caller asserts the instant it stores, its refusal or the Instance activity it records
	return c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)),
		Schedule: siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewSiteMomentScheduleInputSiteBroadcastScheduleInputSum(
			siteapi.SiteMomentScheduleInput{Kind: siteapi.SiteMomentScheduleInputKindMoment, At: at})},
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastDraftID)})
}

// A date its month does not have names no moment: the Schedule is refused at its field, and the
// draft stays a draft.
func TestSiteScheduleRefusesADayPastItsMonthsEndAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := scheduleAcmeDraftAt(t, env, env.SiteActor(t, fixtures.OwnerJohnEmail), "2027-02-30T09:30")

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/schedule/at")
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}

// Send now asks the share outside the Sending window without a time: it is now. Windowed's texters
// have Boston numbers and its window closes at 20:00; at 21:00 in New York all four wait.
func TestSiteOutsideWindowWithoutATimeIsAskedAboutNow(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	clock := testhelper.NewClock(time.Date(2027, time.January, 15, 21, 0, 0, 0, newYork))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))

	got, err := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail).SiteBroadcastsOutsideWindow(t.Context(), &siteapi.SiteBroadcastOutsideWindowInput{
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyone),
		Channel:   siteapi.BroadcastChannelSMS,
	}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})

	require.NoError(t, err)
	assert.Equal(t, int32(4), got.Held)
}

// Send now of a Broadcast scheduled by a local time (ADR 0157) sends at once whatever schedule it had,
// and drops it with the local date and time.
func TestSiteSendNowOfAScheduledLocalTimeBroadcastSendsAtOnce(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	ctx := t.Context()
	// test writes: the local-time schedule is the state Send now starts from, which the /site contract cannot arm
	_, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend).BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalLocalTime(time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00")},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)), ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	sent, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastDraftID)})

	require.NoError(t, err)
	assert.NotEqual(t, siteapi.BroadcastSendStateScheduled, sent.SendState, "it is sent, not waiting for the local time")
	assert.True(t, sent.Schedule.Null, "the local time is dropped with the schedule")
}
