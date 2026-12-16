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

func TestASilentIngestHookNeedsAttentionUntilItsNextNotice(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	now := env.FixturesNow().Truncate(time.Second)
	clock.Set(now.Add(-time.Second))
	site := env.SiteActor(t, fixtures.DeclaredOwnerEmail)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DeclaredID, apitokens.ScopeAttentionRead))

	check := func(want bool) {
		t.Helper()
		report, err := site.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DeclaredID),
		})
		require.NoError(t, err)
		for _, id := range []int64{
			fixtures.IntegrationDeclaredNoneID, fixtures.IntegrationDeclaredDisabledID, fixtures.IntegrationDeclaredSMSID,
		} {
			_, found := testhelper.AttentionItemAbout(report.Items, siteapi.AttentionKindIntegrationSilentIngestHook, id)
			assert.False(t, found, "Integration %d is excluded from the silence rule", id)
		}
		item, found := testhelper.AttentionItemAbout(report.Items, siteapi.AttentionKindIntegrationSilentIngestHook, fixtures.IntegrationDeclaredDeliveriesID)
		require.Equal(t, want, found)
		if found {
			assert.Equal(t, siteapi.AttentionSeverityDegraded, item.Severity)
		}
		other, err := external.AttentionGet(t.Context())
		require.NoError(t, err)
		seen := false
		for _, current := range other.Items {
			if current.Kind == externalapi.AttentionKindIntegrationSilentIngestHook {
				seen = true
				assert.Equal(t, externalapi.AttentionSeverityDegraded, current.Severity)
			}
		}
		assert.Equal(t, want, seen)
	}
	check(false) // 19 sends, with the newest still inside the 24-hour waiting period.
	clock.Set(now.Add(time.Second))
	check(false) // The oldest send has aged out.
	clock.Set(now)
	check(true) // Both boundaries are included.

	postBounce := func(at time.Time, key, id string) {
		t.Helper()
		clock.Set(at)
		rec := signedPostAt(t, env, at, key, secretA, id, failureBody(id, "receipt@example.com", false))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	postBounce(now.Add(-7*24*time.Hour-time.Second), fixtures.IntegrationDeclaredDeliveriesIngestKey, "old-bounce")
	clock.Set(now)
	check(true)
	postBounce(now, fixtures.IntegrationAcmeGenericAIngestKey, "other-workspace")
	check(true)
	postBounce(now, fixtures.IntegrationDeclaredNoneIngestKey, "other-integration")
	check(true)
	postBounce(now, fixtures.IntegrationDeclaredDeliveriesIngestKey, "restored-hook")
	check(false)
}
