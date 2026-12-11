package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Events report needs a session, is refused for a foreign Workspace and is open to every
// role (its rules are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsEventsRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsEventsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteAnalyticsEventsAreVisibleToEveryRole(t *testing.T) {
	env := testhelper.Setup(t)
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)
		res, err := c.SiteAnalyticsEvents(t.Context(), siteapi.SiteAnalyticsEventsParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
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

	_, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

// A workspaceID the user does not own is a 404, not a data leak.
func TestSiteAnalyticsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The handler only maps the Analytics report use case's Overview (rules are tested in
// internal/usecase/analyticsreport). Read on 16 April 2026 in New York, Gotham has no Integration
// and sent two Telegram messages, at 23:30 EDT on 12 April and half past midnight on 13 April, and
// two texts, at 23:30 EDT on 14 April and half past midnight on 15 April, one of them undelivered
// (outbound_messages.yml): a row each, cut in the Workspace time zone, and none for email.
func TestSiteAnalyticsOverviewMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	ov, err := c.SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SiteAnalyticsPeriod{From: "2026-04-10", To: "2026-04-16"}, ov.Current)
	assert.Equal(t, siteapi.SiteAnalyticsPeriod{From: "2026-04-03", To: "2026-04-09"}, ov.Previous)
	assert.Equal(t, siteapi.SiteAnalyticsAutomations{Total: 1, RunsActive: 1, RunsCompleted: 3}, ov.Automations)
	figures := lo.Map(ov.Channels, func(r siteapi.SiteAnalyticsOverviewChannel, _ int) siteapi.SiteAnalyticsOverviewChannel {
		r.Timeseries = nil
		return r
	})
	assert.Equal(t, []siteapi.SiteAnalyticsOverviewChannel{
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Current: siteapi.SiteAnalyticsChannelFigures{Sent: 2}},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Current: siteapi.SiteAnalyticsChannelFigures{Sent: 2}},
	}, figures)
	assert.Equal(t, siteapi.SiteAnalyticsOverviewTotals{Current: siteapi.SiteAnalyticsTotalFigures{Sent: 4}}, ov.Totals)
	smsDays := sentDays(ov.Channels[1].Timeseries)
	assert.Equal(t, map[string]int32{"2026-04-14": 1, "2026-04-15": 1}, smsDays)
	dates := lo.Map(ov.Channels[0].Timeseries, func(p siteapi.SiteAnalyticsChannelPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC), 7), dates, "a point per Report day")
}

// sentDays is a series' sent on each Report day that sent anything.
func sentDays(series []siteapi.SiteAnalyticsChannelPoint) map[string]int32 {
	days := map[string]int32{}
	for _, p := range lo.Filter(series, func(p siteapi.SiteAnalyticsChannelPoint, _ int) bool { return p.Sent > 0 }) {
		days[p.Date] = p.Sent
	}
	return days
}

// The overview carries what every Channel has and nothing of one Channel's (ADR 0211): no email
// block with its opens, no Sending block with its deliveries and bounces, and no Sending domains'
// rates, which are the email report's. The body is read as JSON, as a client gets it.
func TestSiteAnalyticsOverviewAnswersNoEmailBlockAndNoDeliverability(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	path := fmt.Sprintf("/site/workspaces/%d/analytics/overview", fixtures.AcmeID)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.AddCookie(testhelper.RequestCookie("JWT", token))

	rec := env.Serve(req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body struct {
		Current map[string]json.RawMessage `json:"current"`
	}
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fields))
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	keys := lo.Keys(fields)
	periodKeys := lo.Keys(body.Current)
	assert.ElementsMatch(t, []string{"contacts", "automations", "current", "previous", "channels", "totals"}, keys)
	assert.ElementsMatch(t, []string{"from", "to", "newContacts"}, periodKeys)
}

// Every Member reads the overview, and a request that names no window reads the last 7 days.
// Acme has a live Integration of every Channel (integrations.yml), so each has a row.
func TestSiteAnalyticsOverviewIsOpenToEveryRole(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		ov, err := env.SiteActor(t, email).SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err, email)
		rows := lo.Map(ov.Channels, func(r siteapi.SiteAnalyticsOverviewChannel, _ int) siteapi.SiteAnalyticsChannel { return r.Channel })
		dates := lo.Map(ov.Channels[0].Timeseries, func(p siteapi.SiteAnalyticsChannelPoint, _ int) string { return p.Date })
		assert.Equal(t, []siteapi.SiteAnalyticsChannel{
			siteapi.SiteAnalyticsChannelEmail, siteapi.SiteAnalyticsChannelTelegram, siteapi.SiteAnalyticsChannelSMS,
		}, rows, email)
		assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates, email)
	}
}

func TestSubscribedPeopleRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsSubscribedPeople(t.Context(), siteapi.SiteAnalyticsSubscribedPeopleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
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
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID),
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

	_, err := c.SiteAnalyticsClicksByLink(t.Context(), siteapi.SiteAnalyticsClicksByLinkParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

// Every Membership role reads the report; the handler maps the module's links with their
// owners, a Broadcast with its Channel (rules are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsClicksByLinkIsReadByAMember(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	res, err := c.SiteAnalyticsClicksByLink(t.Context(), siteapi.SiteAnalyticsClicksByLinkParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	report := res

	urls := lo.Map(report.Links, func(link siteapi.SiteAnalyticsLink, _ int) string { return link.URL })
	require.Equal(t, []string{"https://codebasics.dev/pricing"}, urls)
	assert.Equal(t, "https://codebasics.dev/pricing", report.Links[0].URL)
	assert.Equal(t, int32(3), report.Links[0].Clicks)
	assert.Equal(t, []siteapi.SiteAnalyticsLinkOwner{
		{OneOf: siteapi.NewSiteAnalyticsBroadcastLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsBroadcastLinkOwner{
			Kind: siteapi.SiteAnalyticsBroadcastLinkOwnerKindBroadcast, ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentID), Name: "Python crash course is here",
			Channel: siteapi.BroadcastChannelEmail, Clicks: 2,
		})},
		{OneOf: siteapi.NewSiteAnalyticsAutomationLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsAutomationLinkOwner{
			Kind: siteapi.SiteAnalyticsAutomationLinkOwnerKindAutomation, ID: testhelper.EID[siteapi.EntityId](fixtures.AutomationWinBackID), Name: "Win-back lapsed learners", Clicks: 1,
		})},
	}, report.Links[0].Owners)
}

// Every Event is kept (ADR 0215), so a click 500 days old counts for a period that covers it: on a
// clock 497 days back, the 7-day window holds the old click on Broadcast 201 and none of today's.
func TestSiteAnalyticsClicksByLinkCountsAClick500DaysOld(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().AddDate(0, 0, -497))
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	report, err := c.SiteAnalyticsClicksByLink(t.Context(), siteapi.SiteAnalyticsClicksByLinkParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, []siteapi.SiteAnalyticsLink{{
		URL: "https://codebasics.dev/archive", Clicks: 1,
		Owners: []siteapi.SiteAnalyticsLinkOwner{
			{OneOf: siteapi.NewSiteAnalyticsBroadcastLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsBroadcastLinkOwner{
				Kind: siteapi.SiteAnalyticsBroadcastLinkOwnerKindBroadcast, ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentNineDaysAgoID),
				Name: "Top 5 SQL mistakes to avoid", Channel: siteapi.BroadcastChannelEmail, Clicks: 1,
			})},
		},
	}}, report.Links)
}
