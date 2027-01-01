package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The rows are in fixtures/events.yml ("Sending-domain rates of the last 24 hours"): the Acme
// domains launch, lost and old have no other traffic, so what the fixture gives them is all they
// have, in the report of any window.

func ratesOf(domains []siteapi.SiteSendingDomainRates, domain string) (siteapi.SiteSendingDomainRates, bool) {
	return lo.Find(domains, func(d siteapi.SiteSendingDomainRates) bool { return d.Domain == domain })
}

// acmeWeekOfDeliverability are the params of Acme's report over the last 7 days.
var acmeWeekOfDeliverability = siteapi.SiteAnalyticsDeliverabilityParams{
	WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
}

// Without any license, the report carries each domain's rates as the triples they are made of:
// launch.acme.com, whose traffic is all of the last 24 hours, has 1 complaint on the 5 counted of
// its 6 deliveries (one came through an adapter that declares no complaint) and 2 hard bounces on 7
// sent. The Complaint rate's floor is lowered to one delivery here.
func TestTheReportCarriesEachSendingDomainsRatesAsTheirTriples(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithComplaintRateFloor(1))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	report, err := john.SiteAnalyticsDeliverability(t.Context(), acmeWeekOfDeliverability)

	require.NoError(t, err)
	assert.Equal(t, int32(7*24), report.WindowHours)
	rates, listed := ratesOf(report.Domains, fixtures.SendingDomainLaunchDomain)
	require.True(t, listed)
	assert.Equal(t, int32(1), rates.ComplaintRate.Numerator)
	assert.Equal(t, int32(5), rates.ComplaintRate.Denominator)
	assert.InDelta(t, 0.2, rates.ComplaintRate.Rate.Value, 1e-9)
	assert.Equal(t, int32(5), rates.ComplaintCoverage.Numerator)
	assert.Equal(t, int32(6), rates.ComplaintCoverage.Denominator)
	assert.InDelta(t, 5.0/6.0, rates.ComplaintCoverage.Rate.Value, 1e-9)
	assert.Equal(t, int32(2), rates.BounceRate.Numerator)
	assert.Equal(t, int32(7), rates.BounceRate.Denominator)
	assert.InDelta(t, 2.0/7.0, rates.BounceRate.Rate.Value, 1e-9)
}

// The Bounce rate has no display floor: one send and one hard bounce are a Bounce rate of 1.0, and
// with nothing delivered the Complaint rate and its share are undefined, never 0.
func TestTheReportShowsTheBounceRateWithoutAFloorAndNullWithoutADenominator(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	report, err := john.SiteAnalyticsDeliverability(t.Context(), acmeWeekOfDeliverability)

	require.NoError(t, err)
	rates, listed := ratesOf(report.Domains, fixtures.SendingDomainLostDomain)
	require.True(t, listed)
	assert.Equal(t, int32(1), rates.BounceRate.Denominator)
	assert.InDelta(t, 1.0, rates.BounceRate.Rate.Value, 1e-9)
	assert.True(t, rates.ComplaintRate.Rate.Null)
	assert.Equal(t, int32(0), rates.ComplaintRate.Denominator)
	assert.True(t, rates.ComplaintCoverage.Rate.Null)
}

// Mail sent 3 days ago is in the 7d report, sent being the Bounce rate's denominator.
func TestMailOfThreeDaysAgoIsInTheWeeksReport(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	report, err := john.SiteAnalyticsDeliverability(t.Context(), acmeWeekOfDeliverability)

	require.NoError(t, err)
	inReport, listed := ratesOf(report.Domains, fixtures.SendingDomainArchivedDomain)
	require.True(t, listed)
	assert.Equal(t, int32(4), inReport.BounceRate.Denominator, "sent is the Bounce rate's denominator")
}

// A domain with no traffic in the window is not listed, as news.acme.com is not; an archived one that got a complaint in it is.
// codebasics.dev is no Sending domain of Acme, but the address its Broadcasts are sent from.
func TestReportListsOnlyDomainsWithTrafficArchivedOnesIncluded(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	report, err := john.SiteAnalyticsDeliverability(t.Context(), acmeWeekOfDeliverability)

	require.NoError(t, err)
	archived, listed := ratesOf(report.Domains, fixtures.SendingDomainArchivedDomain)
	require.True(t, listed, "the archived domain's complaint is in the window")
	assert.Equal(t, int32(1), archived.ComplaintRate.Numerator)
	domains := lo.Map(report.Domains, func(d siteapi.SiteSendingDomainRates, _ int) string { return d.Domain })
	assert.ElementsMatch(t, []string{"mail.acme.com", "codebasics.dev", fixtures.SendingDomainArchivedDomain, "launch.acme.com", "lost.acme.com"}, domains)
}

// Every member reads the report, as with the rest of analytics.
func TestEveryRoleReadsTheDeliverabilityReport(t *testing.T) {
	for role, email := range analyticsReaders {
		t.Run(role, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.SiteActor(t, email)

			report, err := reader.SiteAnalyticsDeliverability(t.Context(), acmeWeekOfDeliverability)

			require.NoError(t, err)
			_, listed := ratesOf(report.Domains, fixtures.SendingDomainLaunchDomain)
			assert.True(t, listed)
		})
	}
}

// Of the 880 emails mail.vandelay.test sent in the last 90 days, 26 were refused as Sender rejections
// and none hard bounced (fixtures/events.yml).
func TestTheReportCarriesTheSenderRejectionRate(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceID: eid(fixtures.VandelayID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d)}

	report, err := art.SiteAnalyticsDeliverability(t.Context(), params)

	require.NoError(t, err)
	rates, listed := ratesOf(report.Domains, fixtures.SendingDomainVandelayDomain)
	require.True(t, listed)
	assert.Equal(t, int32(26), rates.SenderRejectionRate.Numerator)
	assert.Equal(t, int32(880), rates.SenderRejectionRate.Denominator, "over all the domain sent in the window")
}
