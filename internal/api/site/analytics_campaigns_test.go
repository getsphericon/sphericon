package site_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The report of campaigns (ADR 0427) of Adstock over June and March 2026: fixtures/ad_spend.yml, events.yml,
// contact_sources.yml and orders.yml say what happened.

// adstockCampaigns are the params of Adstock's report over the days from and to.
func adstockCampaigns(t *testing.T, from, to string) siteapi.SiteAnalyticsCampaignsParams {
	t.Helper()
	return siteapi.SiteAnalyticsCampaignsParams{
		WorkspaceID: eid(fixtures.AdstockID), From: siteapi.NewOptDate(spendDay(t, from)), To: siteapi.NewOptDate(spendDay(t, to)),
	}
}

func adstockCampaignsOfJune(t *testing.T) siteapi.SiteAnalyticsCampaignsParams {
	t.Helper()
	return adstockCampaigns(t, "2026-06-01", "2026-06-30")
}

func campaignSpend(amounts []siteapi.SiteCampaignAmount) string {
	return strings.Join(lo.Map(amounts, func(a siteapi.SiteCampaignAmount, _ int) string { return fmt.Sprintf("%s %s", a.Amount, a.Currency) }), " + ")
}

// orDash shows a figure or that there is none.
func orDash[T any](v T, ok bool) string {
	if !ok {
		return "-"
	}
	return fmt.Sprint(v)
}

// campaignLine is a row as "kind id name | spend | new Contacts, new buyers, Orders, revenue | cost of a new buyer, return", then "shared" when
// several campaigns have its name.
func campaignLine(r siteapi.SiteCampaignRow) string {
	line := fmt.Sprintf("%s %s %s | %s | %d %d %d %s | %s %s", r.Kind, orDash(r.CampaignID.Get()), orDash(r.CampaignName.Get()), campaignSpend(r.Spend),
		r.NewContacts, r.NewBuyers, r.Orders, r.Revenue, orDash(r.CostOfNewBuyer.Get()), orDash(r.ReturnOnAdSpend.Get()))
	return line + lo.Ternary(r.NameShared, " shared", "")
}

func campaignLines(report *siteapi.SiteCampaignReport) []string {
	return lo.Map(report.Items, func(r siteapi.SiteCampaignRow, _ int) string { return campaignLine(r) })
}

// Every rule of the report shows in its rows. "Spring sale" is one campaign whether spend and visits give its id or its
// name; its Order of 100.00 came after a direct visit and before a visit by another ad, and is less a refund of July;
// the buyer of April is no new one. "Newsletter ads" is spent on in two currencies, "Brand" is a name of two
// campaigns: the Order by it may be of either, so neither has a return, and all three rows say that they share it. "Lookbook", "May push" and "Too late" had visits
// and no spend in June: the first is one campaign by its id and by the id given as the name, the second has its name
// from the spend of May.
func TestTheReportOfCampaignsPutsSpendBesideTheOrdersOfTheLastSourceBeforeThem(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaignsOfJune(t)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"visits_without_campaign - - |  | 2 1 1 30.00 | - -",
		"orders_without_source - - |  | 0 1 2 27.00 | - -",
		"campaign 1001 Spring sale | 400.00 USD | 2 2 3 190.00 | 200.00 0.475",
		"spend_without_visits 1003 Dead links | 40.00 USD | 0 0 0 0.00 | - 0",
		"campaign - Newsletter ads | 20.00 EUR + 30.00 USD | 1 1 1 45.00 | - -",
		"campaign 2001 Brand | 10.00 USD | 0 0 0 0.00 | - - shared",
		"campaign 2002 Brand | 10.00 USD | 0 0 0 0.00 | - - shared",
		"campaign 1006 Awareness | 5.00 USD | 0 0 0 0.00 | - 0",
		"campaign - Brand |  | 1 1 1 25.00 | - - shared",
		"campaign 3001 Lookbook |  | 0 0 0 0.00 | - -",
		"campaign 1007 May push |  | 0 0 0 0.00 | - -",
		"campaign 1002 Too late |  | 0 0 0 0.00 | - -",
	}, campaignLines(report))
	spring := report.Items[2]
	assert.Equal(t, siteapi.NewNilInt64(3000), spring.Impressions, "the rows of the API do not know them")
	assert.Equal(t, siteapi.NewNilInt64(150), spring.Clicks)
	assert.True(t, report.Items[3].Impressions.Null, "unknown is not zero")
}

// The Order in euros is in no figure, and each of the others in one row.
func TestTheTotalOfTheReportOfCampaignsCountsEachOrderOnce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaignsOfJune(t)
	params.PageSize = siteapi.NewOptInt32(2)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(report.Items, func(r siteapi.SiteCampaignRow, _ int) siteapi.SiteCampaignRowKind { return r.Kind })
	assert.Equal(t, []siteapi.SiteCampaignRowKind{siteapi.SiteCampaignRowKindVisitsWithoutCampaign, siteapi.SiteCampaignRowKindOrdersWithoutSource}, kinds,
		"the total below is of every page, not of these rows")
	assert.Equal(t, int32(12), report.TotalItems)
	assert.Equal(t, int32(6), report.TotalPages)
	assert.True(t, report.AllVisitsRead)
	total := report.Total
	assert.Equal(t, "20.00 EUR + 495.00 USD", campaignSpend(total.Spend))
	assert.Equal(t, []int32{6, 6, 8}, []int32{total.NewContacts, total.NewBuyers, total.Orders})
	assert.Equal(t, siteapi.MoneyAmount("317.00"), total.Revenue)
	assert.Equal(t, siteapi.CurrencyCode("USD"), report.ReportingCurrency.Value)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "EUR", Orders: 1}}, report.OtherCurrencyOrders)
}

func TestTheReportOfCampaignsIsReadByPages(t *testing.T) {
	for name, tc := range map[string]struct {
		page int32
		rows []string
	}{
		"the last page": {3, []string{
			"campaign - Brand |  | 1 1 1 25.00 | - - shared",
			"campaign 3001 Lookbook |  | 0 0 0 0.00 | - -",
			"campaign 1007 May push |  | 0 0 0 0.00 | - -",
			"campaign 1002 Too late |  | 0 0 0 0.00 | - -",
		}},
		"past the last page": {4, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
			params := adstockCampaignsOfJune(t)
			params.Page, params.PageSize = siteapi.NewOptInt32(tc.page), siteapi.NewOptInt32(4)

			report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.rows, campaignLines(report))
			assert.Equal(t, int32(12), report.TotalItems)
		})
	}
}

// A file and the API both hold spend of "Spring sale" on the 2nd and the 3rd, the API by its name alone.
func TestTheReportOfCampaignsNamesTheDaysSeveralOriginsHoldSpendOf(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaignsOfJune(t)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), report.OverlappingCampaigns)
	overlaps := lo.FilterMap(report.Items, func(r siteapi.SiteCampaignRow, _ int) (string, bool) {
		overlap, ok := r.Overlap.Get()
		return fmt.Sprint(r.CampaignID.Value, overlap.Origins, overlap.Days), ok
	})
	assert.Equal(t, []string{"1001[api file] [{2026-06-02 2026-06-03}]"}, overlaps)
}

// Reader 6 bought 26 days after the ad and reader 8 twenty after, with only direct visits between: Adstock has set no
// Ad window, so 30 days hold and both Orders are of their campaigns
// (TestTheReportOfCampaignsPutsSpendBesideTheOrdersOfTheLastSourceBeforeThem).
func TestAWorkspaceWithoutAnAdWindowIsReadByThirtyDays(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaignsOfJune(t)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AdWindowDays(30), report.AdWindowDays)
}

// The report is read by the window the Workspace has now, whatever it was when the Orders came: of the two buyers who came by
// one ad on 5 June, the one of 10 June is within its 7 days and the one of 15 June is not.
func TestTheAdWindowSetsApartTheOrdersThatCameTooLongAfterTheAd(t *testing.T) {
	env := testhelper.Setup(t)
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := adstockCampaignsOfJune(t)
	params.WorkspaceID = eid(fixtures.TakingsAdWeekID)

	report, err := wanda.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AdWindowDays(7), report.AdWindowDays)
	assert.Equal(t, []string{
		"orders_without_source - - |  | 0 1 1 40.00 | - -",
		"campaign 1001 Spring sale | 100.00 USD | 2 1 1 60.00 | 100.00 0.6",
	}, campaignLines(report))
	assert.Equal(t, siteapi.MoneyAmount("100.00"), report.Total.Revenue)
}

func TestTheOwnerSetsTheAdWindow(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.AdstockID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.AdWindowDays = siteapi.NewOptAdWindowDays(7)

	settings, err := owner.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AdWindowDays(7), settings.AdWindowDays)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.AdstockID)
	require.NoError(t, err)
	assert.Equal(t, new(7), stored.AdWindowDays)
}

func TestTheReportOfCampaignsOfAnotherWorkspaceIsNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := adstockCampaignsOfJune(t)

	_, err := john.SiteAnalyticsCampaigns(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Acme has spend of its own, and none of its rows is Adstock's.
func TestTheReportOfCampaignsIsOfOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := adstockCampaignsOfJune(t)
	params.WorkspaceID = eid(fixtures.AcmeID)

	report, err := john.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, report.Items)
	assert.Empty(t, report.Total.Spend)
}

// In March every Order came another way. Reader 9 left a lead (4001). Reader 10 came by a message after an ad (1006), so
// the Order is of no campaign. Reader 11 came back from a payment page the Workspace leaves out, and stays with the ad
// (4002). The Order of reader 12 was cancelled (4003). Reader 13 came by an ad at the very moment of the Order, and the
// one before it counts (4004, not 4005). "Winter" is a campaign of 2025 too. The id 777 has no spend, and the
// name beside it, of campaign 1003, says nothing. "May push" has its first spend in May, and is campaign 1007 already.
// The platform of reader 16 filled neither "{campaignid}" nor "{{campaign.name}}", so that visit names no campaign.
func TestTheReportOfCampaignsFindsTheSourceOfAnOrderByEveryWayAPersonCame(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaigns(t, "2026-03-01", "2026-03-31")

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"visits_without_campaign - - |  | 0 2 2 110.00 | - -",
		"campaign 5002 Winter | 10.00 USD | 0 0 0 0.00 | - - shared",
		"campaign 777 Dead links |  | 0 1 1 77.00 | - -",
		"campaign - Winter |  | 0 1 1 66.00 | - - shared",
		"campaign 4004 Before the order |  | 0 1 1 55.00 | - -",
		"campaign 4002 Before the payment |  | 0 1 1 33.00 | - -",
		"campaign 4001 Lead form |  | 0 1 1 11.00 | - -",
		"campaign 1006 Awareness |  | 0 0 0 0.00 | - -",
		"campaign 4003 Cancelled |  | 0 1 1 0.00 | - -",
		"campaign 1007 May push |  | 0 0 0 0.00 | - -",
		"campaign 4005 Same moment |  | 0 0 0 0.00 | - -",
	}, campaignLines(report))
	assert.Equal(t, siteapi.MoneyAmount("352.00"), report.Total.Revenue)
}

// Anybody can send visits. Past 10,000 campaigns the most visited stay, "Spring sale" and "Lookbook" among them, and a
// campaign with spend is no longer said to have no visits.
func TestTheReportOfCampaignsSaysThatVisitsNameTooManyCampaigns(t *testing.T) {
	env := testhelper.Setup(t)
	events := scoped.New(env.DB, fixtures.AdstockID).Event()
	for _, numbers := range lo.Chunk(lo.Range(10_000), 2_500) {
		builders := make([]*scoped.EventScopedCreate, len(numbers))
		for i, n := range numbers {
			// test writes: a state no row can hold, 10,000 campaigns that only this report reads
			builders[i] = events.Create().SetAction("visit.started").SetOccurredAt(spendDay(t, "2026-06-01").Add(12 * time.Hour)).
				SetProperties(map[string]any{"url": "https://shop.test/", "utm_campaign": fmt.Sprintf("Made up %d", n)})
		}
		// test writes: a state no row can hold, 10,000 campaigns that only this report reads
		require.NoError(t, events.CreateBulk(builders...).Exec(t.Context()))
	}

	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := adstockCampaignsOfJune(t)
	params.PageSize = siteapi.NewOptInt32(20)

	report, err := owner.SiteAnalyticsCampaigns(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, report.AllVisitsRead)
	assert.Equal(t, []string{"campaign 1003 Dead links | 40.00 USD | 0 0 0 0.00 | - 0"}, lo.Filter(campaignLines(report), func(line string, _ int) bool {
		return strings.Contains(line, "Dead links")
	}))
	assert.Contains(t, campaignLines(report), "campaign 3001 Lookbook |  | 0 0 0 0.00 | - -")
}
