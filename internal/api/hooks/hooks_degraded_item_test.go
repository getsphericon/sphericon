package hooks_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/mailboxprovider"
)

// A Mailbox provider that rejects a Sending domain's mail is a Needs attention item (ADR 0267): the
// domain has at least 20 Sender rejections from recipient domains at the provider over the last 7
// days, and they are at least 10% of what it sent there. The rejections come back through the
// Ingest hook, one callback naming every recipient, and the item is what the report then reads.

// rejectionDomains are the recipient domains of these tests and where their mail is hosted.
var rejectionDomains = map[string]string{
	"gmail-hosted.test": "aspmx.l.google.com",
	"yahoo-hosted.test": "mta6.am0.yahoodns.net",
}

// The mail these tests count rejections against is in fixtures/events.yml, an hour before the
// clock they stand at (setupRejections): codebasics.dev sent 200 emails to gmail-hosted.test and 20
// to yahoo-hosted.test, mail.acme.com 201 to gmail-hosted.test.

// addressesAt are n distinct addresses at domain.
func addressesAt(domain, prefix string, n int) []string {
	return lo.Times(n, func(i int) string { return fmt.Sprintf("%s%d@%s", prefix, i, domain) })
}

// rejected are the recipients of a bounce that refused the sender of each address.
func rejected(addresses []string, code, reason string) []map[string]any {
	return lo.Map(addresses, func(address string, _ int) map[string]any {
		return map[string]any{"emailAddress": address, "status": code, "diagnosticCode": reason}
	})
}

// rejectionOf is the callback that reports a bounce of mail from codebasics.dev to recipients.
func rejectionOf(recipients ...[]map[string]any) string {
	return rejectionFrom(fixtures.SendingDomainCodebasicsDomain, recipients...)
}

// rejectionFrom is rejectionOf of mail from the domain.
func rejectionFrom(domain string, recipients ...[]map[string]any) string {
	return sesEventFrom(domain, "Bounce", "rej", map[string]any{"bounce": sesBounceOf("Permanent", "General", lo.Flatten(recipients)...)})
}

// setupRejections is a clock a hundred days before the fixtures' present, where the sends of the
// fixtures above are the only traffic of the windows the tests read.
func setupRejections(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now),
		testhelper.WithMailResolver(testhelper.NewMailExchangers(rejectionDomains)))
	clock.Set(env.FixturesNow().Add(-fixturesRejectionAge))
	return env, clock
}

// fixturesRejectionAge is how long before FixturesNow the sends of the rejection tests' fixtures
// were made, less the hour they precede the clock by.
const fixturesRejectionAge = 2400 * time.Hour

// degradedItems are the items of Acme's Needs attention report whose kind is the provider
// rejection.
func degradedItems(t *testing.T, env *testhelper.TestEnv) []needsattentionreport.Item {
	t.Helper()
	items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
	require.NoError(t, err)
	return lo.Filter(items, func(i needsattentionreport.Item, _ int) bool {
		return i.Kind == needsattentionreport.KindMailboxProviderRejectsSendingDomain
	})
}

// countsOf is the rejections each item stands for, in the report's order.
func countsOf(items []needsattentionreport.Item) []int {
	return lo.Map(items, func(i needsattentionreport.Item, _ int) int { return i.Count })
}

// The limits themselves, 20 rejections and 10% of the sends, are reputation.RejectsMail's: these
// rows say the callback's rejections are what it is asked about.
func TestTheItemAppearsAtTwentyRejectionsOfTenPercent(t *testing.T) {
	for _, tc := range []struct {
		name, domain string
		rejections   int
		want         []int
	}{
		{"twenty of two hundred", fixtures.SendingDomainCodebasicsDomain, 20, []int{20}},
		{"nineteen", fixtures.SendingDomainCodebasicsDomain, 19, []int{}},
		{"twenty under ten percent of the sends", fixtures.SendingDomainVerifiedDomain, 20, []int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock := setupRejections(t)
			body := rejectionFrom(tc.domain, rejected(addressesAt("gmail-hosted.test", "u", tc.rejections), "5.7.26", "550 5.7.26 unauthenticated"))

			rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			clock.Advance(time.Minute)
			env.LookUpMailboxProviders(t)
			items := degradedItems(t, env)
			assert.Equal(t, tc.want, countsOf(items))
		})
	}
}

// The item names the Sending domain, the provider, the most frequent code, the count and the
// provider's answer; a second provider rejecting the domain is a second item.
func TestTheItemNamesTheProviderTheCodeAndTheCount(t *testing.T) {
	env, clock := setupRejections(t)
	gmail := addressesAt("gmail-hosted.test", "g", 21)
	body := rejectionOf(
		rejected(gmail[:16], "5.7.26", "550 5.7.26 unauthenticated"),
		rejected(gmail[16:], "5.7.1", "550 5.7.26 unauthenticated"),
		rejected(addressesAt("yahoo-hosted.test", "y", 20), "5.7.1", "554 5.7.1 refused"))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	items := degradedItems(t, env)
	type named struct {
		domain, code, answer string
		provider             mailboxprovider.Provider
		count                int
		severity             needsattentionreport.Severity
	}
	got := lo.Map(items, func(i needsattentionreport.Item, _ int) named {
		return named{i.Subject.Name, *i.StatusCode, *i.ProviderAnswer, *i.MailboxProvider, i.Count, i.Severity}
	})
	assert.ElementsMatch(t, []named{
		{"codebasics.dev", "5.7.26", "550 5.7.26 unauthenticated", mailboxprovider.Gmail, 21, needsattentionreport.SeverityDegraded},
		{"codebasics.dev", "5.7.1", "554 5.7.1 refused", mailboxprovider.Yahoo, 20, needsattentionreport.SeverityDegraded},
	}, got)
}

// The item is read live from a window of 7 days: it ends once the rejections are older.
func TestTheItemEndsOnceTheRejectionsAreOlderThanSevenDays(t *testing.T) {
	env, clock := setupRejections(t)
	body := rejectionOf(rejected(addressesAt("gmail-hosted.test", "u", 20), "5.7.26", "550 5.7.26 unauthenticated"))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	before := degradedItems(t, env)
	clock.Advance(7 * 24 * time.Hour)
	after := degradedItems(t, env)
	assert.Equal(t, []int{20}, countsOf(before))
	assert.Empty(t, after)
}

// A recipient domain the job has not looked up is at no provider: no item until it has run.
func TestARecipientDomainNotLookedUpMakesNoItemUntilTheJobHasRun(t *testing.T) {
	env, clock := setupRejections(t)
	body := rejectionOf(rejected(addressesAt("gmail-hosted.test", "u", 20), "5.7.26", "550 5.7.26 unauthenticated"))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	before := degradedItems(t, env)
	env.LookUpMailboxProviders(t)
	after := degradedItems(t, env)
	assert.Empty(t, before)
	assert.Equal(t, []int{20}, countsOf(after))
}

// An archived Sending domain makes no item.
func TestAnArchivedSendingDomainMakesNoItem(t *testing.T) {
	env, clock := setupRejections(t)
	body := rejectionFrom(fixtures.SendingDomainArchivedDomain, rejected(addressesAt("gmail-hosted.test", "u", 20), "5.7.26", "550 5.7.26 unauthenticated"))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	items := degradedItems(t, env)
	assert.Empty(t, items)
}

// A degraded item is published to no Webhook endpoint (ADR 0187): Acme's endpoints subscribe to
// Needs attention, and no needs_attention.opened names the kind.
func TestTheItemIsPublishedToNoWebhookEndpoint(t *testing.T) {
	env, clock := setupRejections(t)
	body := rejectionOf(rejected(addressesAt("gmail-hosted.test", "u", 20), "5.7.26", "550 5.7.26 unauthenticated"))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	items := degradedItems(t, env)
	require.Equal(t, []int{20}, countsOf(items))
	env.EnqueueJob(t, jobs.AttentionTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{}, jobs.ObserveAttentionArgs{}, jobs.WebhookEventArgs{})
	opened := env.QueuedEvents(t, orchestrationevents.NameAttentionOpened)
	published := lo.Map(opened, func(e events.DomainEvent, _ int) string { return fmt.Sprintf("%+v", e) })
	assert.NotContains(t, strings.Join(published, " "), "mailboxProviderRejectsSendingDomain")
}
