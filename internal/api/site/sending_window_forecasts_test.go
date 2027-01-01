package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The editor asks, before Schedule, how many of an SMS Broadcast's recipients its Sending window
// would hold at the moment chosen (ADR 0134). Windowed's four texters have Boston numbers; its window
// is narrowed to 8:00 to 20:00, so at 21:00 in New York all of them wait until 8:00 there. Under a
// Local-time schedule (ADR 0157) each recipient is judged at its own due moment: Windowed has no
// zone, so its texters are due at the time of day in UTC. 10:00 there is 05:00 in Boston, before the
// window opens at 8:00 (13:00 UTC).
func TestSiteOutsideWindowHoldsTheRecipientsOutsideTheirWindowUntilItOpens(t *testing.T) {
	evening := time.Date(2027, time.January, 16, 2, 0, 0, 0, time.UTC)
	date := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		schedule siteapi.SiteBroadcastScheduleInput
		opens    time.Time
	}{
		"at one moment":     {testhelper.SiteMoment(evening), time.Date(2027, time.January, 16, 13, 0, 0, 0, time.UTC)},
		"at the local time": {testhelper.SiteLocalTime(date, "10:00"), time.Date(2027, time.January, 15, 13, 0, 0, 0, time.UTC)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			wendy := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
			params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.WindowedID)}
			form := windowForecastForm(tc.schedule)

			forecast, err := wendy.SiteSendingWindowForecastsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, int32(4), forecast.Held)
			reached, holds := forecast.ReachedAt.Get()
			require.True(t, holds)
			assert.WithinDuration(t, tc.opens, time.Time(reached), 0)
		})
	}
}

// 14:00 in UTC, when a Local-time schedule of Windowed is due, is 09:00 in Boston, inside the window.
func TestSiteOutsideWindowHoldsNobodyWhoIsDueInsideTheirWindow(t *testing.T) {
	env := testhelper.Setup(t)
	wendy := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.WindowedID)}
	form := windowForecastForm(testhelper.SiteLocalTime(time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC), "14:00"))

	forecast, err := wendy.SiteSendingWindowForecastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(0), forecast.Held)
	assert.False(t, forecast.ReachedAt.Set)
}

// A draft follows its Segment's latest version, which the request gets by naming none; a Broadcast
// already armed names the version it pinned (ADR 0316: the tests above name the first version, of all
// four). Windowed's Segment was edited since to Ada alone.
func TestSiteOutsideWindowReadsTheLatestVersionWhenNoneIsNamed(t *testing.T) {
	env := testhelper.Setup(t)
	wendy := env.SiteActor(t, fixtures.WindowedOwnerWendyEmail)
	params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.WindowedID)}
	form := windowForecastForm(testhelper.SiteMoment(time.Date(2027, time.January, 16, 2, 0, 0, 0, time.UTC)))
	form.SegmentVersion = siteapi.OptVersionNumber{}

	forecast, err := wendy.SiteSendingWindowForecastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), forecast.Held)
}

// No window holds email. The answer carries the schedule it read (ADR 0157), so the dialog shows
// when a local time's send starts and ends from the server, on any Channel and when nobody is held:
// 10:00 reaches UTC+14 at 20:00 UTC the day before and UTC-12 at 22:00 UTC. A time that has passed is
// answered too, for Schedule is what refuses it.
func TestSiteOutsideWindowAnswersTheSpanOfALocalTimeOnEmailAndHoldsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := windowForecastForm(testhelper.SiteLocalTime(time.Date(2020, time.January, 15, 0, 0, 0, 0, time.UTC), "10:00"))
	form.SegmentID, form.SegmentVersion = eid(fixtures.SegmentAllContactsAcmeID), siteapi.OptVersionNumber{}
	form.Channel = siteapi.BroadcastChannelEmail

	forecast, err := john.SiteSendingWindowForecastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(0), forecast.Held)
	assert.False(t, forecast.ReachedAt.Set)
	local, isLocal := forecast.Schedule.Value.OneOf.GetLocalTimeSchedule()
	require.True(t, isLocal, "the schedule is the local-time form")
	assert.WithinDuration(t, time.Date(2020, time.January, 14, 20, 0, 0, 0, time.UTC), time.Time(local.StartsAt), 0)
	assert.WithinDuration(t, time.Date(2020, time.January, 15, 22, 0, 0, 0, time.UTC), time.Time(local.EndsAt), 0)
}

// The audience is read from the Segment by the server: one whose Condition does not fit its fields
// (Cracked's names a custom field that is gone) cannot be counted, and is refused as the preview
// refuses it.
func TestSiteOutsideWindowRefusesASegmentWhoseConditionDoesNotCompile(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.CrackedOwnerEmail)
	params := siteapi.SiteSendingWindowForecastsCreateParams{WorkspaceID: eid(fixtures.CrackedID)}
	form := windowForecastForm(testhelper.SiteMoment(time.Date(2027, time.January, 15, 21, 0, 0, 0, time.UTC)))
	form.SegmentID, form.SegmentVersion = eid(fixtures.SegmentCrackedMissingFieldID), siteapi.OptVersionNumber{}

	_, err := owner.SiteSendingWindowForecastsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
