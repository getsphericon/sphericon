package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Events report needs a session, is refused for a foreign Workspace and is open to every
// role (its rules are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsEventsRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{WorkspaceId: fixtures.AcmeID})
	require.Error(t, err)
}

func TestSiteAnalyticsEventsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{WorkspaceId: 999999})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteAnalyticsEventsAreVisibleToEveryRole(t *testing.T) {
	env := testhelper.Setup(t)
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)
		res, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{
			WorkspaceId: fixtures.AcmeID,
			Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
		})
		require.NoError(t, err, email)
		report := res

		view, found := lo.Find(report.Actions, func(a siteapi.SiteAnalyticsEventAction) bool { return a.Action == "report_view" })
		require.True(t, found, email)
		assert.Equal(t, int32(4), view.Count, email)
		assert.Equal(t, int32(2), view.Contacts, email)
	}
}

// The analytics overview requires a valid JWT cookie like the rest of the site API.
func TestSiteAnalyticsRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: fixtures.AcmeID})
	require.Error(t, err)
}

// A workspaceID the user does not own is a 404, not a data leak.
func TestSiteAnalyticsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: 999999})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The handler only maps the Analytics report use case's Overview (rules are tested in
// internal/usecase/analyticsreport): the range param picks the window and the fields carry over.
func TestSiteAnalyticsOverviewMapsTheModule(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteAnalyticsOverview(ctx, siteapi.SiteAnalyticsOverviewParams{
		WorkspaceId: fixtures.AcmeID,
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	ov := res

	dates := lo.Map(ov.Timeseries, func(p siteapi.SiteAnalyticsPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates)
	confidences := lo.Uniq(lo.Map(ov.Timeseries, func(p siteapi.SiteAnalyticsPoint, _ int) siteapi.FigureConfidence { return p.Opened.Confidence }))
	assert.Equal(t, []siteapi.FigureConfidence{siteapi.FigureConfidenceLow}, confidences, "every Report day's opened count is an open figure")
	// 11 Broadcast sends three days ago and 4 unengaged marketing messages of the last 30 hours.
	assert.Equal(t, int32(15), ov.Current.Email.SentCount)
	assert.Equal(t, int32(5), ov.Current.Email.OpenedCount.Value)
	assert.Equal(t, int32(2), ov.Current.Email.ClickedCount)
	assert.Positive(t, ov.Contacts.Total)
	assert.Positive(t, ov.Automations.Total)

	res, err = c.SiteAnalyticsOverview(ctx, siteapi.SiteAnalyticsOverviewParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	defaultDates := lo.Map(res.Timeseries, func(p siteapi.SiteAnalyticsPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), defaultDates, "7d is the default window")
}

// Read on 14 March 2026 over 7 days, Gotham's periods are cut in New York: 8-14 March and 1-7
// March. Its Broadcast send of 23:59 EST on 7 March, 8 March in UTC, is in the previous period; the
// three sends after midnight are in the current one (outbound_messages.yml).
func TestSiteAnalyticsOverviewHasThePeriodBeforeTheRangeInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	res, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{
		WorkspaceId: fixtures.GothamID,
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	ov := res

	assert.Equal(t, "2026-03-08", ov.Current.From)
	assert.Equal(t, "2026-03-14", ov.Current.To)
	assert.Equal(t, "2026-03-01", ov.Previous.From)
	assert.Equal(t, "2026-03-07", ov.Previous.To)
	assert.Equal(t, siteapi.SiteAnalyticsSending{Broadcast: 3}, ov.Current.Sending)
	assert.Equal(t, siteapi.SiteAnalyticsSending{Broadcast: 1}, ov.Previous.Sending)
	assert.Equal(t, int32(1), ov.Previous.Email.SentCount)
	assert.Equal(t, ov.Current.From, ov.Timeseries[0].Date, "the series is the current period's")
}

// At 05:00 UTC on March 14, the current period started exactly six days ago
// (March 8 midnight EST). A single nanosecond decides whether its count is complete.
func TestAnalyticsMachineOpensUseEachPeriodsLocalMidnight(t *testing.T) {
	now := time.Date(2026, 3, 14, 5, 0, 0, 0, time.UTC)
	zero := siteapi.NewNilOpenCount(siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow})
	unknown := siteapi.NilOpenCount{Null: true}
	for _, tc := range []struct {
		name              string
		retention         time.Duration
		days              int32
		current, previous siteapi.NilOpenCount
	}{
		{"at cutoff", 6 * 24 * time.Hour, 6, zero, unknown},
		{"past cutoff", 6*24*time.Hour - time.Nanosecond, 6, unknown, unknown},
		{"one hour", time.Hour, 1, unknown, unknown},
		{"forever", 0, 0, zero, zero},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }), testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = tc.retention }))
			client := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
			report, err := client.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: fixtures.GothamID})
			require.NoError(t, err)
			assert.Equal(t, tc.days, report.Current.Email.EventsRetentionDays)
			assert.Equal(t, tc.days, report.Previous.Email.EventsRetentionDays)
			assert.Equal(t, tc.current, report.Current.Email.MachineOpenedCount)
			assert.Equal(t, tc.previous, report.Previous.Email.MachineOpenedCount)
		})
	}
}

func TestSubscribedPeopleRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsSubscribedPeople(t.Context(), siteapi.SiteAnalyticsSubscribedPeopleParams{WorkspaceId: fixtures.AcmeID})
	require.Error(t, err)
}

// The handler maps the module's report, a current number and a flow per Channel in the order
// email, Telegram, SMS (rules are tested in internal/usecase/analyticsreport): Lacuna's Contacts have
// no email, four confirmed phones and five Contacts bound to its bots.
func TestSubscribedPeopleMapsTheModulePerChannel(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)

	res, err := c.SiteAnalyticsSubscribedPeople(t.Context(), siteapi.SiteAnalyticsSubscribedPeopleParams{
		WorkspaceId: fixtures.LacunaID,
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	current := lo.Map(res.Channels, func(c siteapi.SiteAnalyticsChannelSubscribers, _ int) lo.Tuple2[siteapi.SiteAnalyticsChannel, int32] {
		return lo.T2(c.Channel, c.Current)
	})
	dates := lo.Map(res.Channels, func(c siteapi.SiteAnalyticsChannelSubscribers, _ int) []string {
		return lo.Map(c.Series, func(p siteapi.SiteAnalyticsSubscribedPoint, _ int) string { return p.Date })
	})
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	assert.Equal(t, []lo.Tuple2[siteapi.SiteAnalyticsChannel, int32]{
		lo.T2(siteapi.SiteAnalyticsChannelEmail, int32(0)),
		lo.T2(siteapi.SiteAnalyticsChannelTelegram, int32(5)),
		lo.T2(siteapi.SiteAnalyticsChannelSMS, int32(4)),
	}, current)
	assert.Equal(t, [][]string{days, days, days}, dates)
}

func TestSiteAnalyticsClicksByLinkRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsClicksByLink(t.Context(), siteapi.SiteAnalyticsClicksByLinkParams{WorkspaceId: fixtures.AcmeID})
	require.Error(t, err)
}

// Every Membership role reads the report; the handler maps the module's links with their
// owners and the configured Event retention in days (rules are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsClicksByLinkIsReadByAMemberAndCarriesTheRetention(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	res, err := c.SiteAnalyticsClicksByLink(t.Context(), siteapi.SiteAnalyticsClicksByLinkParams{
		WorkspaceId: fixtures.AcmeID,
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	report := res

	urls := lo.Map(report.Links, func(link siteapi.SiteAnalyticsLink, _ int) string { return link.URL })
	require.Equal(t, []string{"https://codebasics.dev/pricing"}, urls)
	assert.Equal(t, "https://codebasics.dev/pricing", report.Links[0].URL)
	assert.Equal(t, int32(3), report.Links[0].Clicks)
	assert.Equal(t, []siteapi.SiteAnalyticsLinkOwner{
		{Kind: siteapi.SiteAnalyticsOwnerKindBroadcast, ID: siteapi.EntityId(fixtures.BroadcastSentID), Name: "Python crash course is here", Clicks: 2},
		{Kind: siteapi.SiteAnalyticsOwnerKindAutomation, ID: siteapi.EntityId(fixtures.AutomationWinBackID), Name: "Win-back lapsed learners", Clicks: 1},
	}, report.Links[0].Owners)
	assert.Equal(t, int32(400), report.EventsRetentionDays, "the default SPHERICON_EVENTS_RETENTION, in days")
}

// The Opens by hour report is open to every role, refused without a session, and reads the
// Workspace time zone (cells are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsOpensByHourRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsOpensByHour(t.Context(), siteapi.SiteAnalyticsOpensByHourParams{WorkspaceId: fixtures.AcmeID})
	require.Error(t, err)
}

func TestSiteAnalyticsOpensByHourMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteAnalyticsOpensByHour(t.Context(), siteapi.SiteAnalyticsOpensByHourParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	report := res

	slots := lo.Map(report.Cells, func(cell siteapi.SiteAnalyticsOpensCell, _ int) [2]int32 { return [2]int32{cell.Weekday, cell.Hour} })
	assert.Equal(t, everyWeekHour(), slots, "one cell per ISO weekday and hour, Monday midnight first")
	var sum int32
	for _, cell := range report.Cells {
		assert.Equal(t, siteapi.FigureConfidenceLow, cell.Opens.Confidence)
		sum += cell.Opens.Value
	}
	assert.Equal(t, siteapi.FigureConfidenceLow, report.Opens.Confidence)
	assert.Equal(t, report.Opens.Value, sum)
}

// everyWeekHour is each ISO weekday and hour of a week, Monday midnight first: the cells of the
// Opens by hour report.
func everyWeekHour() [][2]int32 {
	slots := make([][2]int32, 0, 7*24)
	for weekday := int32(1); weekday <= 7; weekday++ {
		for hour := range int32(24) {
			slots = append(slots, [2]int32{weekday, hour})
		}
	}
	return slots
}
