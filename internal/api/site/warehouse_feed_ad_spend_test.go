package site_test

import (
	"fmt"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// The database holds the figure from before its correction, one that did not change, and a day that an entry by hand
// has no more.
func TestWarehouseFeedLoadFollowsTheAdSpend(t *testing.T) {
	const gone = 4202004
	env := newFeedEnv(t)
	spent := func(id int64, spend string) *v1.WarehouseRow {
		return &v1.WarehouseRow{Row: &v1.WarehouseRow_AdSpend{AdSpend: &v1.WarehouseAdSpend{
			Id: id, Version: 1, Origin: "file", CampaignName: "Brand", Day: "2026-03-01", Currency: "USD", Spend: spend,
		}}}
	}
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.AdSpend,
		spent(fixtures.AdSpendFeedlabCorrectedID, "10.55"), spent(fixtures.AdSpendFeedlabOldID, "7.5"), spent(gone, "11.11"))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingAdSpendID)

	require.NoError(t, out.Err)
	rows := fedRows(env.database(t, fixtures.ConnectionFeedlabFollowingID), "ad_spend")
	assert.ElementsMatch(t, []int64{fixtures.AdSpendFeedlabCorrectedID, fixtures.AdSpendFeedlabOldID}, lo.Keys(rows))
	assert.Equal(t, map[string]any{
		"id": int64(fixtures.AdSpendFeedlabCorrectedID), "version": int64(200), "origin": "file", "account_id": nil, "campaign_id": "17",
		"campaign_name": "Brand", "day": time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC), "currency": "USD", "spend": "20.25",
		"impressions": nil, "clicks": int64(5),
	}, rows[fixtures.AdSpendFeedlabCorrectedID], "an account that was not given and impressions nobody knows are not zero")
}

// The undo of a file of 1001 rows recorded as many removals, which is more than one statement records (1000), and the one
// load takes every row away. The last had replaced a row that the database still holds as it was before the file.
func TestWarehouseFeedLoadTakesAwayAnUndoneFileOfAdSpend(t *testing.T) {
	const first, rows = 4203100, 1001
	env := newFeedEnv(t)
	spent := func(id int64, spend string) *v1.WarehouseRow {
		return &v1.WarehouseRow{Row: &v1.WarehouseRow_AdSpend{AdSpend: &v1.WarehouseAdSpend{
			Id: id, Version: 1, Origin: "file", CampaignName: "Brand", Day: "2026-03-01", Currency: "USD", Spend: spend,
		}}}
	}
	held := lo.Map(lo.RangeFrom(int64(first), rows-1), func(id int64, _ int) *v1.WarehouseRow { return spent(id, "1") })
	held = append(held, spent(first+rows-1, "10.55"), spent(fixtures.AdSpendFeedundoneKeptID, "7.5"))
	env.gives(t, fixtures.ConnectionFeedundoneFollowingID, warehousefeedstate.AdSpend, held...)

	out := env.loadOf(t.Context(), fixtures.FeedundoneID, fixtures.WarehouseFeedTableFeedundoneFollowingAdSpendID)

	require.NoError(t, out.Err)
	left := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedundoneFollowingID), "ad_spend"))
	assert.Equal(t, []int64{fixtures.AdSpendFeedundoneKeptID}, left)
}

// The spend of June in Feedspend by campaign, as "campaign has-id sum currency". The spend by the name of one campaign is
// that campaign's, and "Brand" is a name of two.
var feedspendOfJune = []string{
	"1001 true 400 USD", "2001 true 10 USD", "2002 true 20 USD", "Brand false 7 USD", "Newsletter ads false 20 EUR", "Newsletter ads false 30 USD",
}

func TestWarehouseFeedViewSumsTheSpendOfCampaignsAsTheReportDoes(t *testing.T) {
	env := newFeedEnv(t)

	out := env.loadOf(t.Context(), fixtures.FeedspendID, fixtures.WarehouseFeedTableFeedspendNewAdSpendID)

	require.NoError(t, out.Err)
	sums := map[[3]string]decimal.Decimal{}
	for _, row := range env.database(t, fixtures.ConnectionFeedspendNewID).Rows("campaign_spend") {
		campaign := [3]string{fmt.Sprint(row["campaign"]), fmt.Sprint(row["campaign_has_id"]), fmt.Sprint(row["currency"])}
		sums[campaign] = sums[campaign].Add(decimal.RequireFromString(fmt.Sprint(row["spend"])))
	}
	lines := lo.MapToSlice(sums, func(campaign [3]string, sum decimal.Decimal) string {
		return fmt.Sprintf("%s %s %s %s", campaign[0], campaign[1], sum, campaign[2])
	})
	assert.ElementsMatch(t, feedspendOfJune, lines)
}

func TestSiteAnalyticsCampaignsSumsTheSpendAsTheWarehouseFeedViewDoes(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteAnalyticsCampaignsParams{
		WorkspaceID: eid(fixtures.FeedspendID),
		From:        siteapi.NewOptDate(spendDay(t, "2026-06-01")), To: siteapi.NewOptDate(spendDay(t, "2026-06-30")),
	}

	report, err := faye.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	lines := lo.FlatMap(report.Items, func(r siteapi.SiteCampaignRow, _ int) []string {
		return lo.Map(r.Spend, func(a siteapi.SiteCampaignAmount, _ int) string {
			campaign := lo.Ternary(r.CampaignID.Null, r.CampaignName.Value, r.CampaignID.Value)
			return fmt.Sprintf("%s %t %s %s", campaign, !r.CampaignID.Null, decimal.RequireFromString(string(a.Amount)), a.Currency)
		})
	})
	assert.ElementsMatch(t, feedspendOfJune, lines)
}
