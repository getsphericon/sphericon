package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Complaint rate counts complaints and deliveries to the Mailbox providers that report
// complaints only (ADR 0185): what a callback records is what the rate reads. The recipients'
// domains are hosted where these MX hosts say.
var reportingExchangers = map[string]string{
	"yahoo-family.test":  "mta6.am0.yahoodns.net",
	"outlook.com":        "outlook-com.olc.protection.outlook.com",
	"google-hosted.test": "aspmx.l.google.com",
	"m365-tenant.test":   "m365-tenant-test.mail.protection.outlook.com",
	"icloud.com":         "mx01.mail.icloud.com",
}

// setupComplaintRate is the hooks' env with the Complaint rate's floor at one delivery and the MX
// hosts above, and its clock: the notices happen at the hook clock, and a window ends before its
// own instant, so a test moves the clock on before it reads the rates.
func setupComplaintRate(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now),
		testhelper.WithComplaintRateFloor(1),
		testhelper.WithMailResolver(testhelper.NewMailExchangers(reportingExchangers)))
	return env, clock
}

// ratesOfDomain is the rates of Acme's Sending domain over the last day.
func ratesOfDomain(t *testing.T, env *testhelper.TestEnv, domain string) reputation.DomainRates {
	t.Helper()
	rates, err := testhelper.Module[*reputation.Module](env).TrailingRates(t.Context(), scoped.New(env.DB, fixtures.AcmeID), 1)
	require.NoError(t, err)
	found, ok := lo.Find(rates, func(r reputation.DomainRates) bool { return r.Domain.Domain == domain })
	require.True(t, ok, "%s is not listed", domain)
	return found
}

// A delivery at each provider of the table, and a second one at the Yahoo family: only Yahoo's
// and Outlook.com's count, so the rate is over 3 deliveries and covers 3 of the 6.
func TestADeliveryCountsForTheComplaintRateOnlyAtAProviderThatReportsComplaints(t *testing.T) {
	env, clock := setupComplaintRate(t)
	body := sesEvent("Delivery", "dlv", map[string]any{"delivery": map[string]any{"recipients": []string{
		"pat@yahoo-family.test", "sam@yahoo-family.test", "pat@outlook.com",
		"pat@google-hosted.test", "pat@m365-tenant.test", "pat@icloud.com",
	}}})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	rates := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
	assert.Equal(t, 3, rates.Complaint.Denominator)
	assert.Equal(t, 3, rates.ComplaintCoverage.Numerator)
	assert.Equal(t, 6, rates.ComplaintCoverage.Denominator)
}

// A complaint at a provider outside the rate still suppresses its address: it is just not counted.
func TestAComplaintCountsOnlyAtAReportingProviderAndSuppressesAtEvery(t *testing.T) {
	env, clock := setupComplaintRate(t)
	body := sesEvent("Complaint", "cmp", map[string]any{"complaint": map[string]any{"complainedRecipients": []map[string]any{
		sesRecipient("pat@yahoo-family.test"), sesRecipient("pat@outlook.com"), sesRecipient("pat@google-hosted.test"),
		sesRecipient("pat@m365-tenant.test"), sesRecipient("pat@icloud.com"),
	}}})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	rates := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
	google := suppressed(t, env, "pat@google-hosted.test")
	assert.Equal(t, 2, rates.Complaint.Numerator)
	assert.True(t, google)
}

// The Ingest hook asks no DNS: a delivery to a domain the job has not looked up yet is in neither
// side of the rate, only in the deliveries the share is over, and it is counted once the job ran.
func TestADeliveryToADomainNotYetLookedUpIsCountedAfterTheJobRuns(t *testing.T) {
	env, clock := setupComplaintRate(t)
	body := sesEvent("Delivery", "dlv", map[string]any{"delivery": map[string]any{"recipients": []string{"pat@yahoo-family.test"}}})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	before := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
	env.LookUpMailboxProviders(t)
	after := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
	assert.Equal(t, 0, before.Complaint.Denominator)
	assert.Equal(t, 0, before.ComplaintCoverage.Numerator)
	assert.Equal(t, 1, before.ComplaintCoverage.Denominator)
	assert.Equal(t, 1, after.Complaint.Denominator)
	assert.Equal(t, 1, after.ComplaintCoverage.Numerator)
}
