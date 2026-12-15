package hooks_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Mailbox provider that rejects a Sending domain's mail is a Needs attention item (ADR 0267): the
// domain has at least 20 Sender rejections from recipient domains at the provider over the last 7
// days, and they are at least 10% of what it sent there. The mail is sent through /api, the
// rejections come back through the Ingest hook, and the item is read on /site and /api.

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

// reject reports a Sender rejection of each address through the generic source.
func reject(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, addresses []string, code, reason string) {
	t.Helper()
	rejectFrom(t, env, clock, fixtures.SendingDomainCodebasicsDomain, addresses, code, reason)
}

// rejectFrom reports a Sender rejection of mail from the Sending domain, one per address.
func rejectFrom(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, domain string, addresses []string, code, reason string) {
	t.Helper()
	for i, address := range addresses {
		postGeneric(t, env, clock, strings.Replace(genericBounce(fmt.Sprintf("rej-%s-%d", code, i), address, code, reason, true), "codebasics.dev", domain, 1))
	}
}

// postGeneric posts body to the generic source, signed at the clock's instant, and requires it accepted.
func postGeneric(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, body string) {
	t.Helper()
	wh, err := standardwebhooks.NewWebhook(secretA)
	require.NoError(t, err)
	now := clock.Now()
	sig, err := wh.Sign("msg", now, []byte(body))
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/"+fixtures.IntegrationAcmeGenericAIngestKey, strings.NewReader(body))
	req.Header.Set("Webhook-Id", "msg")
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(now.Unix(), 10))
	req.Header.Set("Webhook-Signature", sig)
	rec := env.Serve(req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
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

// degradedItems are the items of the Workspace's Needs attention report on /site whose kind is the
// provider rejection, once the lookup job has run.
func degradedItems(t *testing.T, env *testhelper.TestEnv) []siteapi.SiteAttentionItem {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAttentionGet(t.Context(),
		siteapi.SiteAttentionGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return lo.Filter(res.Items, func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindMailboxProviderRejectsSendingDomain
	})
}

func TestTheItemAppearsAtTwentyRejectionsOfTenPercentAndNotAtNineteen(t *testing.T) {
	env, clock := setupRejections(t)
	addresses := addressesAt("gmail-hosted.test", "u", 20)
	reject(t, env, clock, addresses[:19], "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	atNineteen := degradedItems(t, env)

	reject(t, env, clock, addresses[19:20], "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	atTwenty := degradedItems(t, env)

	assert.Empty(t, atNineteen)
	assert.Equal(t, []int32{20}, countsOf(atTwenty))
}

func TestTwentyRejectionsUnderTenPercentOfTheSendsAreNoItem(t *testing.T) {
	env, clock := setupRejections(t)
	rejectFrom(t, env, clock, fixtures.SendingDomainVerifiedDomain, addressesAt("gmail-hosted.test", "u", 20), "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	items := degradedItems(t, env)

	assert.Empty(t, items)
}

// attentionOnAPI is the report on /api, as an agent reads it, through the same token MCP uses.
func attentionOnAPI(t *testing.T, env *testhelper.TestEnv) []externalapi.AttentionItem {
	t.Helper()
	res, err := env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	return lo.Filter(res.Items, func(i externalapi.AttentionItem, _ int) bool {
		return i.Kind == externalapi.AttentionKindMailboxProviderRejectsSendingDomain
	})
}

// countsOf is the rejections each item stands for, in the report's order.
func countsOf(items []siteapi.SiteAttentionItem) []int32 {
	return lo.Map(items, func(i siteapi.SiteAttentionItem, _ int) int32 { return i.Count })
}

// providerOf is the Mailbox provider of a /site item.
func providerOf(i *siteapi.SiteAttentionItem) siteapi.MailboxProvider { return i.MailboxProvider.Value }

// The item names the Sending domain, the provider, the most frequent code, the count and, on /site
// only, the provider's latest answer; a second provider rejecting the domain is a second item, and
// /api carries the same items without the answer, in a field nowhere.
func TestTheItemNamesTheProviderTheCodeAndTheCountAndAnApiItemHasNoAnswer(t *testing.T) {
	env, clock := setupRejections(t)
	gmail := addressesAt("gmail-hosted.test", "g", 21)
	yahoo := addressesAt("yahoo-hosted.test", "y", 20)
	reject(t, env, clock, gmail[:15], "5.7.26", "550 5.7.26 g-first@gmail-hosted.test unauthenticated")
	reject(t, env, clock, gmail[15:20], "5.7.1", "550 5.7.1 older")
	clock.Advance(time.Hour)
	reject(t, env, clock, yahoo, "5.7.1", "554 5.7.1 y-late@yahoo-hosted.test refused")
	clock.Advance(time.Hour)
	reject(t, env, clock, gmail[20:21], "5.7.26", "550 5.7.26 latest@gmail-hosted.test unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	items := degradedItems(t, env)
	api := attentionOnAPI(t, env)

	assert.ElementsMatch(t, []siteapi.MailboxProvider{siteapi.MailboxProviderGmail, siteapi.MailboxProviderYahoo}, lo.Map(lo.ToSlicePtr(items), func(i *siteapi.SiteAttentionItem, _ int) siteapi.MailboxProvider { return providerOf(i) }))
	byProvider := lo.KeyBy(lo.ToSlicePtr(items), providerOf)
	g := byProvider[siteapi.MailboxProviderGmail]
	assert.Equal(t, "codebasics.dev", testhelper.AttentionSubjectOf(g.Subject.Value).Name)
	assert.EqualValues(t, 21, g.Count)
	assert.Equal(t, "5.7.26", g.StatusCode.Value)
	assert.Equal(t, "550 5.7.26 latest@gmail-hosted.test unauthenticated", g.ProviderAnswer.Value, "the console shows the latest answer")
	assert.Equal(t, siteapi.AttentionSeverityDegraded, g.Severity)
	assert.True(t, g.Since.Null, "the window does not say when the rejections began")
	y := byProvider[siteapi.MailboxProviderYahoo]
	assert.EqualValues(t, 20, y.Count)
	assert.Equal(t, "5.7.1", y.StatusCode.Value)

	assert.ElementsMatch(t, []externalapi.MailboxProvider{externalapi.MailboxProviderGmail, externalapi.MailboxProviderYahoo},
		lo.Map(api, func(i externalapi.AttentionItem, _ int) externalapi.MailboxProvider { return i.MailboxProvider.Value }))
	apiGmail, _ := lo.Find(api, func(i externalapi.AttentionItem) bool {
		return i.MailboxProvider.Value == externalapi.MailboxProviderGmail
	})
	assert.EqualValues(t, 21, apiGmail.Count)
	assert.Equal(t, "5.7.26", apiGmail.StatusCode.Value)
	assert.True(t, apiGmail.Since.Null)
	body, err := apiGmail.MarshalJSON()
	require.NoError(t, err)
	assert.NotContains(t, string(body), "latest@gmail-hosted.test", "an answer can quote the address: /api and MCP leave it out")
}

// The item is read live from a window of 7 days: it ends once the rejections are older.
func TestTheItemEndsOnceTheRejectionsAreOlderThanSevenDays(t *testing.T) {
	env, clock := setupRejections(t)
	addresses := addressesAt("gmail-hosted.test", "u", 20)
	reject(t, env, clock, addresses, "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	before := degradedItems(t, env)

	clock.Advance(7 * 24 * time.Hour)
	after := degradedItems(t, env)

	assert.Equal(t, []int32{20}, countsOf(before))
	assert.Empty(t, after)
}

// A recipient domain the job has not looked up is at no provider: no item until it has run.
func TestARecipientDomainNotLookedUpMakesNoItemUntilTheJobHasRun(t *testing.T) {
	env, clock := setupRejections(t)
	addresses := addressesAt("gmail-hosted.test", "u", 20)
	reject(t, env, clock, addresses, "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	before := degradedItems(t, env)

	env.LookUpMailboxProviders(t)
	after := degradedItems(t, env)

	assert.Empty(t, before)
	assert.Equal(t, []int32{20}, countsOf(after))
}

// An archived Sending domain makes no item: the same rejections are one for the kept domain they
// name, and none for the archived one.
func TestAnArchivedSendingDomainMakesNoItem(t *testing.T) {
	env, clock := setupRejections(t)
	addresses := addressesAt("gmail-hosted.test", "u", 20)
	rejectFrom(t, env, clock, fixtures.SendingDomainCodebasicsDomain, addresses, "5.7.26", "550 5.7.26 unauthenticated")
	rejectFrom(t, env, clock, fixtures.SendingDomainArchivedDomain, addresses, "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)

	items := degradedItems(t, env)

	names := lo.Map(items, func(i siteapi.SiteAttentionItem, _ int) string {
		return testhelper.AttentionSubjectOf(i.Subject.Value).Name
	})
	assert.Equal(t, []string{fixtures.SendingDomainCodebasicsDomain}, names)
}

// A degraded item is published to no Webhook endpoint (ADR 0187): Acme's endpoints subscribe to
// Needs attention, and no needs_attention.opened names the kind.
func TestTheItemIsPublishedToNoWebhookEndpoint(t *testing.T) {
	env, clock := setupRejections(t)
	addresses := addressesAt("gmail-hosted.test", "u", 20)
	reject(t, env, clock, addresses, "5.7.26", "550 5.7.26 unauthenticated")
	clock.Advance(time.Minute)
	env.LookUpMailboxProviders(t)
	before := degradedItems(t, env)
	require.Equal(t, []int32{20}, countsOf(before))

	env.EnqueueJob(t, jobs.AttentionTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{}, jobs.ObserveAttentionArgs{}, jobs.WebhookEventArgs{})
	opened := env.QueuedEvents(t, orchestrationevents.NameAttentionOpened)

	for _, e := range opened {
		assert.NotContains(t, fmt.Sprintf("%+v", e), "mailboxProviderRejectsSendingDomain")
	}
}
