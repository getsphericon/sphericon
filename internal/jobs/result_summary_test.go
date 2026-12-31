package jobs_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Summary's answer for one Result (ADR 0404): a count is by the Report day of the Event, a rate
// by the day the message was sent.

// summaryOf reads the Result over the Report days from and to on the frontend.
func summaryOf(
	t *testing.T, env *testhelper.TestEnv, owner string, workspaceID int64, id siteapi.EntityID, from, to time.Time,
) *siteapi.SiteAnalyticsResult {
	t.Helper()
	got, err := env.SiteActor(t, owner).SiteAnalyticsResult(t.Context(), siteapi.SiteAnalyticsResultParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), ResultID: id,
		From: siteapi.NewOptDate(from), To: siteapi.NewOptDate(to),
	})
	require.NoError(t, err)
	return got
}

func channelOf(t *testing.T, got *siteapi.SiteAnalyticsResult, channel siteapi.SiteAnalyticsChannel) siteapi.SiteAnalyticsResultChannel {
	t.Helper()
	row, ok := lo.Find(got.Channels, func(c siteapi.SiteAnalyticsResultChannel) bool { return c.Channel == channel })
	require.True(t, ok, "no row of %s", channel)
	return row
}

func creditedSum(got *siteapi.SiteAnalyticsResult) int32 {
	return lo.SumBy(got.Channels, func(c siteapi.SiteAnalyticsResultChannel) int32 { return c.Current.Count })
}

// Lumen's texts went out as the fixtures loaded. Read three days later, the Events of today are in
// the current period and the texts in the one before it.
func TestTheSummaryCountsByTheEventsDayAndRatesByTheMessages(t *testing.T) {
	clock := testhelper.NewClock(time.Time{})
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().Add(72 * time.Hour))
	id := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	recount(t, env)
	env.FollowShortLink(t, "lmn996201s1")

	does(t, env, trialStarted)
	// test writes: the Event of someone never sent a message, which counts in the total alone
	env.ShopEvent(t, fixtures.LumenID, "+16175550177", trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	today := clock.Now().UTC()
	got := summaryOf(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, id, today.AddDate(0, 0, -2), today)
	assert.Equal(t, siteapi.Name("Trial started"), got.Name)
	assert.True(t, got.Counting.Null)
	assert.EqualValues(t, 2, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Credited, "the one nobody clicked before is in the total alone")
	assert.EqualValues(t, 0, got.Previous.Total)
	assert.EqualValues(t, 0, got.Previous.Credited)
	assert.Equal(t, []int32{0, 0, 2}, lo.Map(got.Series, func(p siteapi.SiteAnalyticsResultCounts, _ int) int32 { return p.Total }))
	assert.Equal(t, []int32{0, 0, 1}, lo.Map(got.Series, func(p siteapi.SiteAnalyticsResultCounts, _ int) int32 { return p.Credited }))
	assert.Equal(t, got.Current.Credited, creditedSum(got))

	sms := channelOf(t, got, siteapi.SiteAnalyticsChannelSMS)
	assert.EqualValues(t, 1, sms.Current.Count)
	assert.Zero(t, sms.Current.Rate, "nothing was texted in the period")
	assert.EqualValues(t, 0, sms.Tracked)
	assert.EqualValues(t, 0, sms.Previous.Count)
	require.Greater(t, sms.PreviousTracked, int32(1))
	assert.InDelta(t, 1/float64(sms.PreviousTracked), sms.Previous.Rate, 1e-6, "the Result of this period raises the rate of the one before")
	// A Channel with no message in either period keeps its row, as in the Channels table.
	overview, err := env.SiteActor(t, fixtures.LumenOwnerLuxEmail).SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID),
		From:        siteapi.NewOptDate(today.AddDate(0, 0, -2)), To: siteapi.NewOptDate(today),
	})
	require.NoError(t, err)
	assert.Equal(t,
		lo.Map(overview.Channels, func(c siteapi.SiteAnalyticsOverviewChannel, _ int) siteapi.SiteAnalyticsChannel { return c.Channel }),
		lo.Map(got.Channels, func(c siteapi.SiteAnalyticsResultChannel, _ int) siteapi.SiteAnalyticsChannel { return c.Channel }))

	// test writes: the default turned to no tracking, which keeps the count and leaves the rate
	env.TurnTrackingDefaultOff(t, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	after := summaryOf(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, id, today.AddDate(0, 0, -2), today)
	assert.EqualValues(t, 1, after.Current.Credited)
	withdrawn := channelOf(t, after, siteapi.SiteAnalyticsChannelSMS)
	assert.Zero(t, withdrawn.Previous.Rate)
}

// The external API and MCP give the Summary's figures: the Result asked for, or the first of the
// list, and none while the list is empty.
func TestTheExternalOverviewAnswersForOneResult(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeAnalyticsRead)
	api := env.ExternalWithToken(t, token)
	empty, err := api.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{})
	require.NoError(t, err)
	assert.True(t, empty.Result.Null, "an empty list is an overview with no Result")

	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	call := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Call booked", "Call Booked")
	env.FollowShortLink(t, "lmn996201s1")
	does(t, env, trialStarted)

	first, err := api.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{
		Interval: externalapi.NewOptAnalyticsInterval(externalapi.AnalyticsIntervalMonth),
	})
	require.NoError(t, err)
	result := first.Result.Value
	assert.Equal(t, externalapi.Name("Trial started"), result.Name)
	assert.EqualValues(t, 1, result.Current.Total)
	assert.EqualValues(t, 1, result.Current.Credited)
	assert.Equal(t, int32(1), lo.SumBy(result.Series, func(p externalapi.AnalyticsResultCounts) int32 { return p.Credited }))
	assert.Equal(t, int32(1), lo.SumBy(result.Channels, func(c externalapi.AnalyticsResultChannel) int32 { return c.Current.Count }))

	asked, err := api.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{
		ResultID: externalapi.NewOptEntityID(externalapi.EntityID(call)),
	})
	require.NoError(t, err)
	assert.Equal(t, externalapi.Name("Call booked"), asked.Result.Value.Name)
	assert.EqualValues(t, 0, asked.Result.Value.Current.Total)

	called, err := env.MCPClient(t, token).CallTool(t.Context(), &mcp.CallToolParams{
		Name: "analytics_overview_get", Arguments: map[string]any{"resultId": string(call)},
	})
	require.NoError(t, err)
	require.False(t, called.IsError, "%v", called.Content)
	structured, err := json.Marshal(called.Content)
	require.NoError(t, err)
	assert.Contains(t, string(structured), "Call booked")
}

// Credits of clicks on two Channels add up to the count above them, and another Workspace's Result
// is not found.
func TestTheSummarysChannelsAddUpToItsCreditedCount(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)
	emails := env.Unscoped.Contact.Query().
		Where(contact.IDIn(fixtures.ContactClickerSmsAfterEmailID, fixtures.ContactClickerEmailAfterSmsID)).
		Select(contact.FieldEmail).StringsX(t.Context())
	// test writes: the Events whose credits, on two Channels, add up
	env.ShopEmailEvents(t, fixtures.EmporiumID, emails, trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	today := time.Now().UTC()
	got := summaryOf(t, env, "rita@revenue.test", fixtures.EmporiumID, id, today.AddDate(0, 0, -6), today)

	assert.EqualValues(t, 2, got.Current.Credited)
	assert.EqualValues(t, 2, creditedSum(got))
	sms := channelOf(t, got, siteapi.SiteAnalyticsChannelSMS)
	email := channelOf(t, got, siteapi.SiteAnalyticsChannelEmail)
	assert.EqualValues(t, 1, sms.Current.Count)
	assert.EqualValues(t, 1, email.Current.Count)

	_, err := env.SiteActor(t, "rita@revenue.test").SiteAnalyticsResult(t.Context(), siteapi.SiteAnalyticsResultParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.EmporiumID),
		ResultID:    testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultAcmeID),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
