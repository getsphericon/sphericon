package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Complaint rate counts complaints and deliveries to the Mailbox providers that report
// complaints only (ADR 0185). The callbacks come through the Mailgun adapter, which declares
// complaints, from codebasics.dev; the recipients' domains are hosted where these MX hosts say.
var reportingExchangers = map[string]string{
	"yahoo-family.test":  "mta6.am0.yahoodns.net",
	"outlook.com":        "outlook-com.olc.protection.outlook.com",
	"google-hosted.test": "aspmx.l.google.com",
	"m365-tenant.test":   "m365-tenant-test.mail.protection.outlook.com",
	"icloud.com":         "mx01.mail.icloud.com",
}

// setupComplaintRate is the hooks' env with the Complaint rate's floor at floor and the MX hosts
// above, and its clock: the notices happen at the hook clock, and a window ends before its own
// instant, so a test moves the clock on before it reads the rates.
func setupComplaintRate(t *testing.T, floor int) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now),
		testhelper.WithComplaintRateFloor(floor),
		testhelper.WithMailResolver(testhelper.NewMailExchangers(reportingExchangers)))
	return env, clock
}

// postMailgun posts one Mailgun event about address and requires it accepted.
func postMailgun(t *testing.T, env *testhelper.TestEnv, event, id, address string) {
	t.Helper()
	rec := mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, mailgunEvent(event, id, "", address))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// apiCodebasicsRates is codebasics.dev's rates on /api over the last day.
func apiCodebasicsRates(t *testing.T, env *testhelper.TestEnv) externalapi.SendingDomainRatesResource {
	t.Helper()
	return apiRatesOf(t, env, fixtures.SendingDomainCodebasicsDomain)
}

// apiRatesOf is domain's rates on /api over the last day.
func apiRatesOf(t *testing.T, env *testhelper.TestEnv, domain string) externalapi.SendingDomainRatesResource {
	t.Helper()
	res, err := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead).SendingDomainRatesList(t.Context(),
		externalapi.SendingDomainRatesListParams{WindowDays: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	for i := range res.Items {
		if res.Items[i].Domain == domain {
			return res.Items[i]
		}
	}
	require.Failf(t, "domain not listed", "%s", domain)
	return externalapi.SendingDomainRatesResource{}
}

// siteCodebasicsRates is codebasics.dev's rates on the /site email report's Deliverability page,
// over the last 7 days.
func siteCodebasicsRates(t *testing.T, env *testhelper.TestEnv) siteapi.SiteSendingDomainRates {
	t.Helper()
	return siteRatesOf(t, env, fixtures.SendingDomainCodebasicsDomain)
}

// siteRatesOf is domain's rates on the /site email report's Deliverability page.
func siteRatesOf(t *testing.T, env *testhelper.TestEnv, domain string) siteapi.SiteSendingDomainRates {
	t.Helper()
	report, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAnalyticsDeliverability(t.Context(),
		siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	for i := range report.Domains {
		if report.Domains[i].Domain == domain {
			return report.Domains[i]
		}
	}
	require.Failf(t, "domain not listed", "%s", domain)
	return siteapi.SiteSendingDomainRates{}
}

// triple is a rate as /api and /site both show it.
type triple struct {
	Numerator, Denominator int32
	Rate                   float64
	Undefined              bool
}

func apiTriple(r externalapi.RateTriple) triple {
	return triple{Numerator: r.Numerator, Denominator: r.Denominator, Rate: r.Rate.Value, Undefined: r.Rate.Null}
}

func siteTriple(r siteapi.RateTriple) triple {
	return triple{Numerator: r.Numerator, Denominator: r.Denominator, Rate: r.Rate.Value, Undefined: r.Rate.Null}
}

// A delivery and a complaint at each provider of the table, and a second delivery at the Yahoo
// family: only Yahoo's and Outlook.com's count, so the rate is 2 complaints over 3 deliveries, in
// [0, 1] although 5 complaints came in, and it covers 3 of the 6 deliveries. /api and /site agree.
func TestTheComplaintRateCountsOnlyTheProvidersThatReportComplaints(t *testing.T) {
	env, clock := setupComplaintRate(t, 1)
	postMailgun(t, env, "delivered", "dlv-yahoo-1", "pat@yahoo-family.test")
	postMailgun(t, env, "delivered", "dlv-yahoo-2", "sam@yahoo-family.test")
	postMailgun(t, env, "delivered", "dlv-outlook", "pat@outlook.com")
	postMailgun(t, env, "delivered", "dlv-google", "pat@google-hosted.test")
	postMailgun(t, env, "delivered", "dlv-m365", "pat@m365-tenant.test")
	postMailgun(t, env, "delivered", "dlv-icloud", "pat@icloud.com")
	postMailgun(t, env, "complained", "cmp-yahoo", "pat@yahoo-family.test")
	postMailgun(t, env, "complained", "cmp-outlook", "pat@outlook.com")
	postMailgun(t, env, "complained", "cmp-google", "pat@google-hosted.test")
	postMailgun(t, env, "complained", "cmp-m365", "pat@m365-tenant.test")
	postMailgun(t, env, "complained", "cmp-icloud", "pat@icloud.com")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	api := apiCodebasicsRates(t, env)
	site := siteCodebasicsRates(t, env)

	assert.EqualValues(t, 2, api.ComplaintRate.Numerator)
	assert.EqualValues(t, 3, api.ComplaintRate.Denominator)
	assert.InDelta(t, 2.0/3.0, api.ComplaintRate.Rate.Value, 1e-9)
	assert.EqualValues(t, 3, api.ComplaintCoverage.Numerator)
	assert.EqualValues(t, 6, api.ComplaintCoverage.Denominator)
	assert.InDelta(t, 0.5, api.ComplaintCoverage.Rate.Value, 1e-9)
	assert.Equal(t, apiTriple(api.ComplaintRate), siteTriple(site.ComplaintRate), "/site shows the rate /api does")
	assert.Equal(t, apiTriple(api.ComplaintCoverage), siteTriple(site.ComplaintCoverage), "and the same share")
}

// A complaint at a provider outside the rate still suppresses its address: it is just not counted.
func TestAComplaintFromAGoogleHostedDomainStillSuppressesItsAddress(t *testing.T) {
	env, clock := setupComplaintRate(t, 1)
	postMailgun(t, env, "complained", "cmp-google", "pat@google-hosted.test")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	active := suppressed(t, env, "pat@google-hosted.test")
	rates := apiCodebasicsRates(t, env)

	assert.True(t, active)
	assert.Zero(t, rates.ComplaintRate.Numerator)
}

// The Ingest hook asks no DNS: a delivery to a domain the job has not looked up yet is in neither
// side of the rate, only in the deliveries the share is over, and it is counted once the job ran.
func TestADeliveryToADomainNotYetLookedUpIsCountedAfterTheJobRuns(t *testing.T) {
	env, clock := setupComplaintRate(t, 1)
	postMailgun(t, env, "delivered", "dlv-yahoo", "pat@yahoo-family.test")
	clock.Advance(time.Minute)

	before := apiCodebasicsRates(t, env)
	env.LookUpMailboxProviders(t)
	after := apiCodebasicsRates(t, env)

	assert.EqualValues(t, 0, before.ComplaintRate.Denominator)
	assert.EqualValues(t, 0, before.ComplaintCoverage.Numerator)
	assert.EqualValues(t, 1, before.ComplaintCoverage.Denominator)
	assert.EqualValues(t, 1, after.ComplaintRate.Denominator)
	assert.EqualValues(t, 1, after.ComplaintCoverage.Numerator)
}

// The Complaint rate's floor counts the counted deliveries: two Yahoo deliveries are under a floor
// of 3, so the rate is undefined, its counts still shown.
func TestUnderTheFloorOfCountedDeliveriesTheComplaintRateIsUndefined(t *testing.T) {
	env, clock := setupComplaintRate(t, 3)
	postMailgun(t, env, "delivered", "dlv-yahoo-1", "pat@yahoo-family.test")
	postMailgun(t, env, "delivered", "dlv-yahoo-2", "sam@yahoo-family.test")
	postMailgun(t, env, "delivered", "dlv-google", "pat@google-hosted.test")
	postMailgun(t, env, "complained", "cmp-yahoo", "pat@yahoo-family.test")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	rates := apiCodebasicsRates(t, env)

	assert.True(t, rates.ComplaintRate.Rate.Null)
	assert.EqualValues(t, 1, rates.ComplaintRate.Numerator)
	assert.EqualValues(t, 2, rates.ComplaintRate.Denominator)
	assert.False(t, rates.ComplaintCoverage.Rate.Null, "the share has no floor")
}
