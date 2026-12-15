package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The condition of a Segment with no conditions, which every Contact matches.
const everyone = `{"kind":"group","combinator":"and","entries":[]}`

// The editor asks, before Schedule, how many of an SMS Broadcast's recipients its Sending window
// would hold at the moment chosen (ADR 0134). Windowed's four texters have Boston numbers; its window
// is narrowed to 8:00 to 20:00, so at 21:00 in New York all of them wait until 8:00 there.
func TestSiteOutsideWindowHoldsTheRecipientsOutsideTheirWindowUntilItOpens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	newYork := lo.Must(time.LoadLocation("America/New_York"))

	got, err := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail).SiteBroadcastsOutsideWindow(ctx, &siteapi.SiteBroadcastOutsideWindowInput{
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyone),
		Channel:   siteapi.BroadcastChannelSMS,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, newYork))),
	}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})
	require.NoError(t, err)

	assert.Equal(t, int32(4), got.Held)
	reached, ok := got.ReachedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), time.Time(reached), 0)
}

// No window holds email.
func TestSiteOutsideWindowHoldsNoneOfAnEmailBroadcast(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsOutsideWindow(t.Context(), &siteapi.SiteBroadcastOutsideWindowInput{
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyone),
		Channel:   siteapi.BroadcastChannelEmail,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 16, 3, 0, 0, 0, time.UTC))),
	}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	assert.Zero(t, got.Held)
	assert.False(t, got.ReachedAt.Set)
}

// The audience is the segment preview's: a condition that does not fit its field (a text test on
// Dunder's number field seats) cannot be counted, and is refused as the preview refuses it.
func TestSiteOutsideWindowRefusesAConditionThatDoesNotCompile(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.DunderOwnerDwightEmail).SiteBroadcastsOutsideWindow(t.Context(), &siteapi.SiteBroadcastOutsideWindowInput{
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"seats","test":{"kind":"text","operator":"contains","value":"1"}}]}`),
		Channel:  siteapi.BroadcastChannelSMS,
		Schedule: siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, time.UTC))),
	}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Under a Local-time schedule (ADR 0157) each recipient is judged at its own due moment: Windowed has
// no zone, so its texters are due at the time of day in UTC. 10:00 there is 05:00 in Boston, before
// the window opens at 8:00 (13:00 UTC); 14:00 there is 09:00 in Boston, inside it.
func TestSiteOutsideWindowJudgesEachRecipientAtItsDueMomentUnderALocalTime(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	ask := func(timeOfDay string) *siteapi.SiteBroadcastOutsideWindowResult {
		got, err := actor.SiteBroadcastsOutsideWindow(t.Context(), &siteapi.SiteBroadcastOutsideWindowInput{
			Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyone),
			Channel:   siteapi.BroadcastChannelSMS,
			Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteLocalTime(time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC), timeOfDay)),
		}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})
		require.NoError(t, err)
		return got
	}

	early := ask("10:00")
	inside := ask("14:00")

	assert.Equal(t, int32(4), early.Held)
	reached, ok := early.ReachedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 13, 0, 0, 0, time.UTC), time.Time(reached), 0)
	assert.Zero(t, inside.Held)
}

// The answer carries the schedule it read (ADR 0157), so the dialog shows when a local time's send
// starts and ends from the server, on any Channel and when nobody is held: 10:00 reaches UTC+14 at
// 20:00 UTC the day before and UTC-12 at 22:00 UTC. A time that has passed is answered too, for
// Schedule is what refuses it.
func TestSiteOutsideWindowAnswersTheSpanOfALocalTimeOnEmail(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsOutsideWindow(t.Context(), &siteapi.SiteBroadcastOutsideWindowInput{
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyone),
		Channel:   siteapi.BroadcastChannelEmail,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteLocalTime(time.Date(2020, time.January, 15, 0, 0, 0, 0, time.UTC), "10:00")),
	}, siteapi.SiteBroadcastsOutsideWindowParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Zero(t, got.Held)
	local, ok := got.Schedule.Value.OneOf.GetLocalTimeSchedule()
	require.True(t, ok, "the schedule is the local-time form")
	assert.WithinDuration(t, time.Date(2020, time.January, 14, 20, 0, 0, 0, time.UTC), time.Time(local.StartsAt), 0)
	assert.WithinDuration(t, time.Date(2020, time.January, 15, 22, 0, 0, 0, time.UTC), time.Time(local.EndsAt), 0)
}
