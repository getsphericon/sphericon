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

// The editor asks, before Schedule, how many of an SMS Broadcast's recipients its Sending window
// would hold at the moment chosen (ADR 0134). Windowed's four texters have Boston numbers; its window
// is narrowed to 8:00 to 20:00, so at 21:00 in New York all of them wait until 8:00 there.
func TestSiteOutsideWindowHoldsTheRecipientsOutsideTheirWindowUntilItOpens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	newYork := lo.Must(time.LoadLocation("America/New_York"))

	got, err := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail).SiteSendingWindowForecastsCreate(ctx, &siteapi.SiteSendingWindowForecastInput{
		SegmentId:      testhelper.EID[siteapi.EntityId](fixtures.SegmentWindowedAllID),
		SegmentVersion: siteapi.NewOptVersionNumber(1),
		Channel:        siteapi.BroadcastChannelSMS,
		Schedule:       siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, newYork))),
	}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})
	require.NoError(t, err)

	assert.Equal(t, int32(4), got.Held)
	reached, ok := got.ReachedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), time.Time(reached), 0)
}

// No window holds email.
func TestSiteOutsideWindowHoldsNoneOfAnEmailBroadcast(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSendingWindowForecastsCreate(t.Context(), &siteapi.SiteSendingWindowForecastInput{
		SegmentId: testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID),
		Channel:   siteapi.BroadcastChannelEmail,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 16, 3, 0, 0, 0, time.UTC))),
	}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	assert.Zero(t, got.Held)
	assert.False(t, got.ReachedAt.Set)
}

// The audience is read from the Segment by the server: one whose Condition does not fit its fields
// (Cracked's names a custom field that is gone) cannot be counted, and is refused as the preview
// refuses it.
func TestSiteOutsideWindowRefusesASegmentWhoseConditionDoesNotCompile(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.CrackedOwnerEmail).SiteSendingWindowForecastsCreate(t.Context(), &siteapi.SiteSendingWindowForecastInput{
		SegmentId: testhelper.EID[siteapi.EntityId](fixtures.SegmentCrackedMissingFieldID),
		Channel:   siteapi.BroadcastChannelSMS,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, time.UTC))),
	}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.CrackedID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A draft follows its Segment's latest version, which the request gets by naming none; a Broadcast
// already armed names the version it pinned (ADR 0316). Windowed's Segment was edited from all of its
// four texters to Ada alone.
func TestSiteOutsideWindowReadsTheLatestVersionUnlessOneIsNamed(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	newYork := lo.Must(time.LoadLocation("America/New_York"))
	ask := func(version siteapi.OptVersionNumber) int32 {
		got, err := actor.SiteSendingWindowForecastsCreate(t.Context(), &siteapi.SiteSendingWindowForecastInput{
			SegmentId:      testhelper.EID[siteapi.EntityId](fixtures.SegmentWindowedAllID),
			SegmentVersion: version,
			Channel:        siteapi.BroadcastChannelSMS,
			Schedule:       siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, newYork))),
		}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})
		require.NoError(t, err)
		return got.Held
	}

	assert.Equal(t, int32(1), ask(siteapi.OptVersionNumber{}), "the latest version holds Ada alone")
	assert.Equal(t, int32(4), ask(siteapi.NewOptVersionNumber(1)), "the pinned first version holds all four")
}

// Under a Local-time schedule (ADR 0157) each recipient is judged at its own due moment: Windowed has
// no zone, so its texters are due at the time of day in UTC. 10:00 there is 05:00 in Boston, before
// the window opens at 8:00 (13:00 UTC); 14:00 there is 09:00 in Boston, inside it.
func TestSiteOutsideWindowJudgesEachRecipientAtItsDueMomentUnderALocalTime(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	ask := func(timeOfDay string) *siteapi.SiteSendingWindowForecast {
		got, err := actor.SiteSendingWindowForecastsCreate(t.Context(), &siteapi.SiteSendingWindowForecastInput{
			SegmentId:      testhelper.EID[siteapi.EntityId](fixtures.SegmentWindowedAllID),
			SegmentVersion: siteapi.NewOptVersionNumber(1),
			Channel:        siteapi.BroadcastChannelSMS,
			Schedule:       siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteLocalTime(time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC), timeOfDay)),
		}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WindowedID)})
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

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSendingWindowForecastsCreate(t.Context(), &siteapi.SiteSendingWindowForecastInput{
		SegmentId: testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID),
		Channel:   siteapi.BroadcastChannelEmail,
		Schedule:  siteapi.NewOptSiteBroadcastScheduleInput(testhelper.SiteLocalTime(time.Date(2020, time.January, 15, 0, 0, 0, 0, time.UTC), "10:00")),
	}, siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Zero(t, got.Held)
	local, ok := got.Schedule.Value.OneOf.GetLocalTimeSchedule()
	require.True(t, ok, "the schedule is the local-time form")
	assert.WithinDuration(t, time.Date(2020, time.January, 14, 20, 0, 0, 0, time.UTC), time.Time(local.StartsAt), 0)
	assert.WithinDuration(t, time.Date(2020, time.January, 15, 22, 0, 0, 0, time.UTC), time.Time(local.EndsAt), 0)
}
