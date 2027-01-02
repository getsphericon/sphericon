package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// analyticsClient is /api as the Workspace ws with analytics:read alone, on the instant the
// fixtures count from.
func analyticsClient(t *testing.T, ws int64) (*testhelper.TestEnv, *externalapi.Client) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, ws, apitokens.ScopeAnalyticsRead))
	return env, client
}

// Fixtures (Emporium, outbound_messages.yml): in the last 7 days seven emails, six of them tracked and
// one of those opened and clicked, six texts and five Telegram messages; a person left each Channel.
func TestExternalAnalyticsOverviewHasARowPerChannelWithItsOwnFigures(t *testing.T) {
	env, c := analyticsClient(t, fixtures.EmporiumID)

	overview, err := c.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{
		From: externalapi.NewOptDate(env.FixturesNow().UTC().AddDate(0, 0, -6)),
	})

	require.NoError(t, err)
	rows := map[string]externalapi.AnalyticsChannelSum{}
	for _, row := range overview.Channels {
		rows[string(row.OneOf.Type)] = row.OneOf
	}
	email := rows[string(externalapi.AnalyticsEmailRowAnalyticsChannelSum)].AnalyticsEmailRow
	assert.Equal(t, int32(7), email.Current.Sent)
	assert.Equal(t, externalapi.AnalyticsSurfaces{Broadcast: 1, Automation: 5, Transactional: 1}, email.Current.Surfaces)
	assert.Equal(t, externalapi.AnalyticsClickCohort{Tracked: 6, Clicked: 1, ClickRate: float32(1) / 6}, email.Current.Cohort)
	assert.Equal(t, externalapi.OpenCount{Value: 1, Confidence: externalapi.FigureConfidenceLow}, email.Current.Opened)
	assert.Equal(t, int32(1), email.Current.Unsubscribed)
	assert.Nil(t, email.Series)
	sms := rows[string(externalapi.AnalyticsSMSRowAnalyticsChannelSum)].AnalyticsSMSRow
	assert.Equal(t, int32(6), sms.Current.Sent)
	assert.Equal(t, int32(1), sms.Previous.Sent)
	telegram := rows[string(externalapi.AnalyticsTelegramRowAnalyticsChannelSum)].AnalyticsTelegramRow
	assert.Equal(t, int32(5), telegram.Current.Sent)
	assert.Equal(t, int32(1), telegram.Current.Unsubscribed)
}

func TestExternalAnalyticsOverviewIsOfTheLastThirtyDaysByDefault(t *testing.T) {
	env, c := analyticsClient(t, fixtures.EmporiumID)

	overview, err := c.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{})

	require.NoError(t, err)
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 60)
	assert.Equal(t, externalapi.AnalyticsDays{From: days[30], To: days[59]}, overview.Period)
	assert.Equal(t, externalapi.AnalyticsDays{From: days[0], To: days[29]}, overview.PreviousPeriod)
	assert.WithinDuration(t, env.FixturesNow(), time.Time(overview.AsOf), time.Second)
}

func TestExternalAnalyticsOverviewHasASeriesByTheIntervalAsked(t *testing.T) {
	env, c := analyticsClient(t, fixtures.EmporiumID)

	overview, err := c.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{
		From:     externalapi.NewOptDate(env.FixturesNow().UTC().AddDate(0, 0, -6)),
		Interval: externalapi.NewOptAnalyticsInterval(externalapi.AnalyticsIntervalDay),
	})

	require.NoError(t, err)
	days := lo.Map(overview.Revenue.Series, func(p externalapi.AnalyticsRevenueFigures, _ int) string { return p.From })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), days)
	email, found := lo.Find(overview.Channels, func(row externalapi.AnalyticsChannel) bool { return row.OneOf.IsAnalyticsEmailRow() })
	require.True(t, found, "no email row")
	series := email.OneOf.AnalyticsEmailRow.Series
	assert.Equal(t, int32(7), lo.SumBy(series, func(p externalapi.AnalyticsEmailFigures) int32 { return p.Sent }))
}

func TestExternalAnalyticsOverviewRefusesAPeriodItCannotRead(t *testing.T) {
	for name, tc := range map[string]struct {
		// from and to are days counted from the fixtures' today; nil leaves the end out.
		from, to *int
		interval externalapi.OptAnalyticsInterval
		field    string
	}{
		"ends after today":      {to: new(1), field: "to"},
		"begins after it ends":  {from: new(0), to: new(-1), field: "from"},
		"longer than 366 days":  {from: new(-366), field: "from"},
		"a year of single days": {from: new(-365), interval: externalapi.NewOptAnalyticsInterval(externalapi.AnalyticsIntervalDay), field: "interval"},
	} {
		t.Run(name, func(t *testing.T) {
			env, c := analyticsClient(t, fixtures.EmporiumID)
			day := func(offset *int) (d externalapi.OptDate) {
				if offset != nil {
					d.SetTo(env.FixturesNow().UTC().AddDate(0, 0, *offset))
				}
				return d
			}
			params := externalapi.AnalyticsOverviewGetParams{From: day(tc.from), To: day(tc.to), Interval: tc.interval}

			_, err := c.AnalyticsOverviewGet(t.Context(), params)

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/"+tc.field)
		})
	}
}

// A year is read by months, not by days.
func TestExternalAnalyticsOverviewReadsAYearByMonths(t *testing.T) {
	env, c := analyticsClient(t, fixtures.EmporiumID)
	params := externalapi.AnalyticsOverviewGetParams{
		From:     externalapi.NewOptDate(env.FixturesNow().UTC().AddDate(0, 0, -365)),
		Interval: externalapi.NewOptAnalyticsInterval(externalapi.AnalyticsIntervalMonth),
	}

	got, err := c.AnalyticsOverviewGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 366)[0], got.Period.From)
}

func TestExternalAnalyticsOverviewNeedsItsScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestTheExternalAPIReadsTheAdLinks(t *testing.T) {
	_, client := analyticsClient(t, fixtures.AdLinksID)

	got, err := client.AdLinksGet(t.Context())
	require.NoError(t, err)

	suffixes := lo.SliceToMap(got.Links, func(l externalapi.AdLink) (string, string) { return l.ID, l.Suffix })
	assert.Contains(t, suffixes["microsoft_advertising"], "utm_id={CampaignId}")
	assert.ElementsMatch(t, []string{"google_ads", "meta_ads", "microsoft_advertising", "tiktok_ads"}, lo.Keys(suffixes))
	assert.False(t, got.LastTaggedAt.Null)
	assert.Equal(t, int32(7), got.UntaggedVisits)
}

// The report of campaigns tells what was spent and what was earned, so it takes the scope of each (ADR 0427).
func TestExternalReportOfCampaignsIsRefusedWithoutTheScopeOfSpend(t *testing.T) {
	_, c := analyticsClient(t, fixtures.AdstockID)

	_, err := c.AnalyticsCampaignsList(t.Context(), externalapi.AnalyticsCampaignsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalReportOfCampaignsIsReadWithTheScopesOfSpendAndOfAnalytics(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdstockID, apitokens.ScopeAdSpendRead, apitokens.ScopeAnalyticsRead))

	report, err := c.AnalyticsCampaignsList(t.Context(), externalapi.AnalyticsCampaignsListParams{})

	require.NoError(t, err)
	assert.Equal(t, int32(30), report.AdWindowDays)
}

// Drifter's Visitors nobody identified were deleted up to 100 days ago (ADR 0215), and it has one Result.
func TestExternalOverviewSaysUpToWhenVisitorsWereDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DrifterID, apitokens.ScopeAdSpendRead, apitokens.ScopeAnalyticsRead))
	from := externalapi.NewOptDate(env.FixturesNow().UTC().AddDate(0, 0, -120))

	overview, err := c.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{From: from})

	require.NoError(t, err)
	assert.WithinDuration(t, env.FixturesNow().AddDate(0, 0, -100), time.Time(overview.Result.Value.VisitorsDeletedUpTo.Value), 24*time.Hour)
}

func TestExternalReportOfCampaignsSaysUpToWhenVisitorsWereDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DrifterID, apitokens.ScopeAdSpendRead, apitokens.ScopeAnalyticsRead))
	from := externalapi.NewOptDate(env.FixturesNow().UTC().AddDate(0, 0, -120))

	campaigns, err := c.AnalyticsCampaignsList(t.Context(), externalapi.AnalyticsCampaignsListParams{From: from})

	require.NoError(t, err)
	assert.WithinDuration(t, env.FixturesNow().AddDate(0, 0, -100), time.Time(campaigns.VisitorsDeletedUpTo.Value), 24*time.Hour)
}

// Of Mercado's two Orders of the range, 20.00 is credited to its Broadcast and 7.25 to none.
func TestExternalAnalyticsOverviewCountsTheAttributedOrders(t *testing.T) {
	_, client := analyticsClient(t, fixtures.MercadoID)

	got, err := client.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{})

	require.NoError(t, err)
	current := got.Revenue.Current
	assert.Equal(t, externalapi.MoneyAmount("27.25"), current.Revenue)
	assert.Equal(t, externalapi.MoneyAmount("20.00"), current.AttributedRevenue)
	assert.Equal(t, int32(2), current.Orders)
	assert.Equal(t, int32(1), current.AttributedOrders)
}

// Scanned's two machine opens of the last 30 days are rows (fixtures/events.yml).
func TestExternalAnalyticsOverviewCountsMachineOpens(t *testing.T) {
	_, c := analyticsClient(t, fixtures.ScannedID)

	overview, err := c.AnalyticsOverviewGet(t.Context(), externalapi.AnalyticsOverviewGetParams{})

	require.NoError(t, err)
	email, found := lo.Find(overview.Channels, func(row externalapi.AnalyticsChannel) bool { return row.OneOf.IsAnalyticsEmailRow() })
	require.True(t, found, "no email row")
	assert.Equal(t, int32(2), email.OneOf.AnalyticsEmailRow.Current.MachineOpened.Value)
}
