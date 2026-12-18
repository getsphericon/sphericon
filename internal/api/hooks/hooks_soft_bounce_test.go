package hooks_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPostmarkMailboxBouncesAppearInTheSuppressionListAfterSevenDays(t *testing.T) {
	const address = "mailbox-full@example.com"
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	entries := func() []siteapi.SiteSuppressionResource {
		t.Helper()
		page, err := owner.SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err)
		return lo.Filter(page.Items, func(item siteapi.SiteSuppressionResource, _ int) bool {
			return item.Destination == address
		})
	}

	for i := range 4 {
		body := postmarkBody("Bounce", strconv.Itoa(i+1), "SoftBounce", address)
		response := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		clock.Advance(24 * time.Hour)
	}
	before := entries()
	require.Empty(t, before)

	clock.Set(hookClock.Add(7 * 24 * time.Hour))
	// The provider has no classification for the fifth bounce. Its SMTP diagnostic names the mailbox.
	body := `{"RecordType":"Bounce","ID":5,"Type":"Unknown","Email":"mailbox-full@example.com","Details":"452 4.2.2 mailbox full"}`
	response := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	after := entries()
	reasons := lo.Map(after, func(item siteapi.SiteSuppressionResource, _ int) siteapi.SuppressionReason { return item.Reason })
	require.Equal(t, []siteapi.SuppressionReason{siteapi.SuppressionReasonSoftBounceRun}, reasons)
}

func TestSESOnlySuppressesTheRecipientWithFiveQualifyingBounces(t *testing.T) {
	env, clock := setupPreviewHooks(t)
	sendSESPreview(t, env, "preview@example.com")
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	fallbacks := []string{"4.2.2", "", "4.3.4", "4.6.0", "4.6.0"}
	for i := range fallbacks {
		clock.Set(env.FixturesNow().Add(time.Duration(i) * 2 * 24 * time.Hour))
		body := snsNotification(t, "run-"+strconv.Itoa(i+1))
		rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, body)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		facts := failuresFor(t, env, "subtype@example.com")
		statusCodes := lo.Map(facts, func(fact sendingevents.MessageDelivery, _ int) string { return fact.StatusCode })
		require.Equal(t, fallbacks[:i+1], statusCodes)
		active := suppressed(t, env, "run@example.com")
		require.Equal(t, i == 4, active)
	}
	page, err := owner.SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	entry, found := lo.Find(page.Items, func(item siteapi.SiteSuppressionResource) bool { return item.Destination == "run@example.com" })
	require.True(t, found)
	require.Equal(t, siteapi.SuppressionReasonSoftBounceRun, entry.Reason)
	for _, address := range []string{"preview@example.com", "policy@example.com", "subtype@example.com"} {
		active := suppressed(t, env, address)
		require.False(t, active, address)
	}
	// Unmarked notices with an absent or rewritten message id have an uncertain origin.
	// The same callbacks count for the other mailbox, where nobody requested a preview.
	facts := failuresFor(t, env, "preview@example.com")
	statusCodes := lo.Map(facts, func(fact sendingevents.MessageDelivery, _ int) string { return fact.StatusCode })
	require.Equal(t, []string{"4.2.2", "4.1.1", "4.2.2", "4.2.2", "4.2.2"}, statusCodes, "the codes of the diagnostics")
	for i := range facts {
		require.Empty(t, facts[i].Surface)
		require.True(t, facts[i].EmailRunAt.IsZero())
	}
}
