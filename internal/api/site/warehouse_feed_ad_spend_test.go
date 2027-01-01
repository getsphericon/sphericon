package site_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fedSpend are the rows of ad spend in the customer's database, by their id, as "day campaign amount currency".
func (d *feedDriver) fedSpend() map[int64]string {
	return lo.MapValues(d.byID("ad_spend"), func(row map[string]any, _ int64) string {
		day, _ := row["day"].(time.Time)
		return fmt.Sprintf("%s %v %v %v", day.Format(time.DateOnly), row["campaign_name"], row["spend"], row["currency"])
	})
}

// keptSpend is what fedSpend has to be: the rows the app shows.
func (d *feedDriver) keptSpend() map[int64]string {
	d.t.Helper()
	rows := initechSpend(d.t, d.owner)
	lines := spendLines(rows)
	return lo.SliceToMap(lo.Range(len(rows)), func(i int) (int64, string) { return testhelper.Key(rows[i].ID), lines[i] })
}

func TestSiteWarehouseFeedReplacesACorrectedFigureOfAdSpend(t *testing.T) {
	d := newCampaignFeedDriver(t)
	d.started()
	first := d.fedSpend()
	require.Equal(t, "2026-03-01 Brand 10.55 USD", first[fixtures.AdSpendFeedFileID])
	row := d.byID("ad_spend")[fixtures.AdSpendFeedFileID]
	assert.Equal(t, "file", row["origin"])
	assert.Equal(t, "17", row["campaign_id"])
	assert.Nil(t, row["account_id"], "none was given")
	assert.Nil(t, row["impressions"], "unknown is not zero")
	assert.EqualValues(t, 5, row["clicks"])

	// test writes: the file that corrects the figure is the subject
	loadSpend(t, d.owner, "Day,Campaign ID,Campaign,Currency,Cost,Clicks\n2026-03-01,17,Brand,USD,20.25,5\n",
		siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint)
	d.nextLoad()

	want := lo.Assign(first, map[int64]string{fixtures.AdSpendFeedFileID: "2026-03-01 Brand 20.25 USD"})
	assert.Equal(t, want, d.fedSpend())
}

// An entry by hand has a row for each of its days: a correction of its period takes some and adds others, and its
// removal takes them all.
func TestSiteWarehouseFeedTakesAwayTheAdSpendThatIsRemoved(t *testing.T) {
	d := newCampaignFeedDriver(t)
	entry := testhelper.EID[siteapi.EntityID](fixtures.AdSpendEntryFeedID)
	d.started()
	before := d.fedSpend()
	require.Contains(t, lo.Values(before), "2026-03-01 Spring sale 11.11 USD")
	require.Equal(t, d.keptSpend(), before)

	later := spendEntry(t, "Spring sale", "2026-03-02", "2026-03-04", "66.66")
	require.NoError(t, d.owner.SiteAdSpendEntriesUpdate(t.Context(), later,
		siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: d.initech, EntryID: entry}))
	d.nextLoad()
	moved := d.fedSpend()
	assert.Equal(t, d.keptSpend(), moved)
	assert.NotContains(t, lo.Values(moved), "2026-03-01 Spring sale 11.11 USD")

	require.NoError(t, d.owner.SiteAdSpendEntriesDelete(t.Context(), siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: d.initech, EntryID: entry}))
	d.nextLoad()
	left := d.fedSpend()
	assert.Equal(t, []string{"2026-03-01 Brand 10.55 USD"}, lo.Values(left))
}

// A file of more rows than one statement removes leaves the customer's database whole, and what it had replaced with it.
func TestSiteWarehouseFeedTakesAwayAnUndoneFileOfAdSpend(t *testing.T) {
	d := newCampaignFeedDriver(t)
	campaigns := lo.Times(1200, func(i int) string { return fmt.Sprintf("2026-03-01,%d,Campaign %d,1", 1000+i, i) })
	loadSpendRows(t, d.owner, append(campaigns, "2026-03-01,17,Brand,20.25")...)
	d.started()
	before := d.fedSpend()
	require.Contains(t, lo.Values(before), "2026-03-01 Campaign 1199 1 USD")
	require.Equal(t, "2026-03-01 Brand 20.25 USD", before[fixtures.AdSpendFeedFileID])

	undone := undoSpendLoad(t, d.owner, fixtures.InitechID, spendLoads(t, d.owner, fixtures.InitechID)[0].ID, 1201)
	require.NoError(t, undone)
	d.nextLoad()

	left := d.fedSpend()
	assert.Equal(t, d.keptSpend(), left)
	assert.ElementsMatch(t, []string{"2026-03-01 Spring sale 11.11 USD", "2026-03-02 Spring sale 11.11 USD", "2026-03-03 Spring sale 11.11 USD"}, lo.Values(left))
}

// The spend of June by campaign, in the report and in the customer's database: fixtures/ad_spend.yml, with spend of
// "Brand" by its name alone, which two campaigns have.
func TestSiteWarehouseFeedSumsTheSpendOfCampaignsAsTheReportDoes(t *testing.T) {
	d := newCampaignFeedDriver(t)
	owner := d.env.SiteActor(t, fixtures.AdstockOwnerEmail)
	d.startFeedOf(fixtures.AdstockOwnerEmail, fixtures.AdstockID)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), adstockCampaignsOfJune(t))
	require.NoError(t, err)
	reported := lo.FlatMap(report.Items, func(r siteapi.SiteCampaignRow, _ int) []string {
		return lo.Map(r.Spend, func(a siteapi.SiteCampaignAmount, _ int) string {
			campaign := lo.Ternary(r.CampaignID.Null, r.CampaignName.Value, r.CampaignID.Value)
			return fmt.Sprintf("%s %t %s %s", campaign, !r.CampaignID.Null, decimal.RequireFromString(string(a.Amount)), a.Currency)
		})
	})

	want := []string{
		"1001 true 400 USD", "1003 true 40 USD", "Newsletter ads false 20 EUR", "Newsletter ads false 30 USD",
		"2001 true 10 USD", "2002 true 10 USD", "Brand false 7 USD", "1006 true 5 USD",
	}
	assert.ElementsMatch(t, want, reported)
	assert.ElementsMatch(t, want, d.spendOfJune())
}

// spendOfJune is the spend of June as the view has it, summed by campaign and currency: "campaign has-id sum currency".
func (d *feedDriver) spendOfJune() []string {
	d.t.Helper()
	june := lo.Filter(d.database().Rows("campaign_spend"), func(row map[string]any, _ int) bool {
		return strings.HasPrefix(fmt.Sprint(row["day"]), "2026-06-")
	})
	campaigns := lo.GroupBy(june, func(row map[string]any) [3]string {
		return [3]string{fmt.Sprint(row["campaign"]), fmt.Sprint(row["campaign_has_id"]), fmt.Sprint(row["currency"])}
	})
	return lo.MapToSlice(campaigns, func(key [3]string, rows []map[string]any) string {
		sum := lo.Reduce(rows, func(sum decimal.Decimal, row map[string]any, _ int) decimal.Decimal {
			return sum.Add(decimal.RequireFromString(fmt.Sprint(row["spend"])))
		}, decimal.Zero)
		return fmt.Sprintf("%s %s %s %s", key[0], key[1], sum, key[2])
	})
}
