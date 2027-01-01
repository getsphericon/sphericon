package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteAnalyticsEventsOfAnotherWorkspaceAreNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAnalyticsEventsParams{WorkspaceID: eid(fixtures.GlobexID)}

	_, err := john.SiteAnalyticsEvents(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteAnalyticsEventsAreVisibleToEveryRole(t *testing.T) {
	for role, email := range analyticsReaders {
		t.Run(role, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.SiteActor(t, email)
			params := siteapi.SiteAnalyticsEventsParams{
				WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			}

			report, err := reader.SiteAnalyticsEvents(t.Context(), params)

			require.NoError(t, err)
			view, found := lo.Find(report.Actions, func(a siteapi.SiteAnalyticsEventAction) bool { return a.Action == "report_view" })
			require.True(t, found)
			assert.Equal(t, int32(4), view.Count)
			assert.Equal(t, int32(2), view.Contacts)
		})
	}
}

// A Workspace the User is no Member of is a 404, not a data leak.
func TestSiteAnalyticsOverviewOfAnotherWorkspaceIsNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAnalyticsOverviewParams{WorkspaceID: eid(fixtures.GlobexID)}

	_, err := john.SiteAnalyticsOverview(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The handler only maps the Analytics report use case's Overview (rules are tested in
// internal/usecase/analyticsreport). Read on 16 April 2026 in New York, Gotham has no Integration
// and sent two Telegram messages, at 23:30 EDT on 12 April and half past midnight on 13 April, and
// two texts, at 23:30 EDT on 14 April and half past midnight on 15 April, one of them undelivered
// (outbound_messages.yml): a row each, cut in the Workspace time zone, and none for email.
func TestSiteAnalyticsOverviewMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsOverviewParams{
		WorkspaceID: eid(fixtures.GothamID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	overview, err := gus.SiteAnalyticsOverview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteAnalyticsPeriod{From: "2026-04-10", To: "2026-04-16"}, overview.Current)
	assert.Equal(t, siteapi.SiteAnalyticsPeriod{From: "2026-04-03", To: "2026-04-09"}, overview.Previous)
	assert.Equal(t, siteapi.SiteAnalyticsAutomations{Total: 1, RunsActive: 1, RunsCompleted: 3}, overview.Automations)
	figures := lo.Map(overview.Channels, func(r siteapi.SiteAnalyticsOverviewChannel, _ int) siteapi.SiteAnalyticsOverviewChannel {
		r.Timeseries = nil
		return r
	})
	// Gotham reports in USD and sent no tracked message in either period: no Revenue per recipient.
	none := siteapi.RevenuePerRecipient{
		ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Amount: "0.00", Value: siteapi.NilFloat64{Null: true}, CreditClosesAt: siteapi.NilTimestamp{Null: true},
	}
	sent := func(n int32) siteapi.SiteAnalyticsChannelFigures {
		return siteapi.SiteAnalyticsChannelFigures{Sent: n, RevenuePerRecipient: none}
	}
	assert.Equal(t, []siteapi.SiteAnalyticsOverviewChannel{
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Current: sent(2), Previous: sent(0)},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Current: sent(2), Previous: sent(0)},
	}, figures)
	assert.Equal(t, siteapi.SiteAnalyticsOverviewTotals{Current: siteapi.SiteAnalyticsTotalFigures{Sent: 4}}, overview.Totals)
	smsDays := sentDays(overview.Channels[1].Timeseries)
	assert.Equal(t, map[string]int32{"2026-04-14": 1, "2026-04-15": 1}, smsDays)
	dates := lo.Map(overview.Channels[0].Timeseries, func(p siteapi.SiteAnalyticsChannelPoint, _ int) string { return p.From })
	assert.Equal(t, testhelper.TrailingDays(time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC), 7), dates, "a point per Report day")
}

// sentDays is a series' sent on each Report day that sent anything.
func sentDays(series []siteapi.SiteAnalyticsChannelPoint) map[string]int32 {
	days := map[string]int32{}
	for _, p := range lo.Filter(series, func(p siteapi.SiteAnalyticsChannelPoint, _ int) bool { return p.Sent > 0 }) {
		days[p.From] = p.Sent
	}
	return days
}

// The overview carries what every Channel has and nothing of one Channel's (ADR 0211): no email
// block with its opens, no Sending block with its deliveries and bounces, and no Sending domains'
// rates, which are the email report's. The body is read as JSON, as a client gets it.
func TestSiteAnalyticsOverviewAnswersNoEmailBlockAndNoDeliverability(t *testing.T) {
	env := testhelper.Setup(t)
	path := sitelinks.AnalyticsOverview(testhelper.ID(fixtures.AcmeID)).String()

	status, response := siteGet(t, env, fixtures.OwnerJohnEmail, path)

	require.Equal(t, http.StatusOK, status, string(response))
	var body struct {
		Current map[string]json.RawMessage `json:"current"`
	}
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(response, &fields))
	require.NoError(t, json.Unmarshal(response, &body))
	keys := lo.Keys(fields)
	periodKeys := lo.Keys(body.Current)
	assert.ElementsMatch(t, []string{"contacts", "automations", "current", "previous", "channels", "totals"}, keys)
	assert.ElementsMatch(t, []string{"from", "to", "newContacts"}, periodKeys)
}

// Every Member reads the overview, and a request that names no window reads the last 7 days.
// Acme has a live Integration of every Channel (integrations.yml), so each has a row.
func TestSiteAnalyticsOverviewIsOpenToEveryRole(t *testing.T) {
	for role, email := range analyticsReaders {
		t.Run(role, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			reader := env.SiteActor(t, email)
			params := siteapi.SiteAnalyticsOverviewParams{WorkspaceID: eid(fixtures.AcmeID)}

			overview, err := reader.SiteAnalyticsOverview(t.Context(), params)

			require.NoError(t, err)
			rows := lo.Map(overview.Channels, func(r siteapi.SiteAnalyticsOverviewChannel, _ int) siteapi.SiteAnalyticsChannel { return r.Channel })
			dates := lo.Map(overview.Channels[0].Timeseries, func(p siteapi.SiteAnalyticsChannelPoint, _ int) string { return p.From })
			assert.Equal(t, []siteapi.SiteAnalyticsChannel{
				siteapi.SiteAnalyticsChannelEmail, siteapi.SiteAnalyticsChannelTelegram, siteapi.SiteAnalyticsChannelSMS,
			}, rows)
			assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates)
		})
	}
}

// The handler maps the module's report, a current number and a flow per Channel in the order
// email, Telegram, SMS, WhatsApp (rules are tested in internal/usecase/analyticsreport): Lacuna's
// Contacts have no email, four phones confirmed for texts, none for WhatsApp, and five Contacts bound
// to its bots.
func TestSubscribedPeopleMapsTheModulePerChannel(t *testing.T) {
	// The report runs on the instant the fixtures count from, so its days are known.
	env := testhelper.SetupAtFixturesNow(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteAnalyticsSubscribedPeopleParams{
		WorkspaceID: eid(fixtures.LacunaID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := lena.SiteAnalyticsSubscribedPeople(t.Context(), params)

	require.NoError(t, err)
	current := lo.Map(report.Channels, func(c siteapi.SiteAnalyticsChannelSubscribers, _ int) lo.Tuple2[siteapi.SiteAnalyticsChannel, int32] {
		return lo.T2(c.Channel, c.Current)
	})
	dates := lo.Map(report.Channels, func(c siteapi.SiteAnalyticsChannelSubscribers, _ int) []string {
		return lo.Map(c.Series, func(p siteapi.SiteAnalyticsSubscribedPoint, _ int) string { return p.From })
	})
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	assert.Equal(t, []lo.Tuple2[siteapi.SiteAnalyticsChannel, int32]{
		lo.T2(siteapi.SiteAnalyticsChannelEmail, int32(0)),
		lo.T2(siteapi.SiteAnalyticsChannelTelegram, int32(5)),
		lo.T2(siteapi.SiteAnalyticsChannelSMS, int32(4)),
		lo.T2(siteapi.SiteAnalyticsChannelWhatsapp, int32(0)),
	}, current)
	assert.Equal(t, [][]string{days, days, days, days}, dates)
}

// Every Membership role reads the report; the handler maps the module's links with their
// owners, a Broadcast with its Channel (rules are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsClicksByLinkIsReadByAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAnalyticsClicksByLinkParams{
		WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := mary.SiteAnalyticsClicksByLink(t.Context(), params)

	require.NoError(t, err)
	urls := lo.Map(report.Links, func(link siteapi.SiteAnalyticsLink, _ int) string { return link.URL })
	require.Equal(t, []string{"https://codebasics.dev/pricing"}, urls)
	assert.Equal(t, "https://codebasics.dev/pricing", report.Links[0].URL)
	assert.Equal(t, int32(3), report.Links[0].Clicks)
	assert.Equal(t, []siteapi.SiteAnalyticsLinkOwner{
		{OneOf: siteapi.NewSiteAnalyticsBroadcastLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsBroadcastLinkOwner{
			Kind: siteapi.SiteAnalyticsBroadcastLinkOwnerKindBroadcast, ID: eid(fixtures.BroadcastSentID), Name: "Python crash course is here",
			Channel: siteapi.BroadcastChannelEmail, Clicks: 2,
		})},
		{OneOf: siteapi.NewSiteAnalyticsAutomationLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsAutomationLinkOwner{
			Kind: siteapi.SiteAnalyticsAutomationLinkOwnerKindAutomation, ID: eid(fixtures.AutomationWinBackID), Name: "Win-back lapsed learners", Clicks: 1,
		})},
	}, report.Links[0].Owners)
}

// Every Event is kept (ADR 0215), so a click 500 days old counts for a period that covers it: on a
// clock 497 days back, the 7-day window holds the old click on Broadcast 201 and none of today's.
func TestSiteAnalyticsClicksByLinkCountsAClick500DaysOld(t *testing.T) {
	env := testhelper.SetupAtFixturesDaysAgo(t, 497)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAnalyticsClicksByLinkParams{
		WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := mary.SiteAnalyticsClicksByLink(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAnalyticsLink{{
		URL: "https://codebasics.dev/archive", Clicks: 1,
		Owners: []siteapi.SiteAnalyticsLinkOwner{
			{OneOf: siteapi.NewSiteAnalyticsBroadcastLinkOwnerSiteAnalyticsLinkOwnerSum(siteapi.SiteAnalyticsBroadcastLinkOwner{
				Kind: siteapi.SiteAnalyticsBroadcastLinkOwnerKindBroadcast, ID: eid(fixtures.BroadcastSentNineDaysAgoID),
				Name: "Top 5 SQL mistakes to avoid", Channel: siteapi.BroadcastChannelEmail, Clicks: 1,
			})},
		},
	}}, report.Links)
}
