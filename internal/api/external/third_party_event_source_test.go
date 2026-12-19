package external_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/examples/examplecdp"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnInstalledEventSourceUsesItsPermanentPlatformID(t *testing.T) {
	ctx := t.Context()
	registry := &renamableEventSourceCatalog{Registry: providerexec.NewRegistry()}
	require.NoError(t, registry.Register(examplecdp.Provider{}))
	require.NoError(t, registry.Register(segment.New()))
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	platform := examplecdp.ID

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceId: workspace})
	require.NoError(t, err)
	entry, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
		return entry.ProviderId == examplecdp.ID
	})
	require.True(t, found)
	assert.Equal(t, "Example CDP", entry.DisplayName)
	assert.Contains(t, entry.Capabilities, siteapi.ProviderCapabilityEventSource)
	assert.NotEmpty(t, entry.IconUrl.Value)
	assert.NotEmpty(t, entry.SetupInstructions.Value)
	assert.Equal(t, siteapi.ProviderSetupEventSource, entry.Setup)

	// test writes: issue, rotate and revoke Keys and assert permission, intake and reconnection.
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceId: workspace, Platform: platform}
	// test writes: a member cannot issue a Key for the discovered platform.
	_, err = member.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: an Owner can connect the discovered platform.
	first, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, params)
	require.NoError(t, err)
	// test writes: an Admin can preserve the source trust declaration through the Key lifecycle.
	rotated, err := admin.SiteEventSourcesUpdate(ctx, &siteapi.SiteUpdateEventSourceInput{ServerOnly: true},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceId: workspace, Platform: platform, InputId: first.Resource.InputId})
	require.NoError(t, err)
	assert.True(t, rotated.Resource.ServerOnly)
	require.NotEmpty(t, rotated.Key.Value)
	assert.Equal(t, first.Resource.ID, rotated.Resource.ID)

	post := func(platform, key, body string, status int) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/sources/"+platform, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		res := env.Serve(req)
		require.Equal(t, status, res.Code, res.Body.String())
	}
	const track = `{"id":"same-id","operation":"track","visitor":"same-visitor","name":"Example viewed"}`
	post(examplecdp.ID, first.Key, track, http.StatusUnauthorized)
	post("segment", rotated.Key.Value, track, http.StatusUnauthorized)
	post(examplecdp.ID, rotated.Key.Value, track, http.StatusOK)
	post(examplecdp.ID, rotated.Key.Value, `{"id":"bind","operation":"identify","visitor":"same-visitor","person":"example-cdp-person","email":"example-cdp-person@example.com"}`, http.StatusOK)
	live, err := owner.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
		WorkspaceId: workspace, Source: siteapi.NewOptString(examplecdp.ID),
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"event:accepted", "identify:accepted"},
		lo.Map(live.Items, func(attempt siteapi.SiteTrackingAttempt, _ int) string {
			return string(attempt.Call) + ":" + string(attempt.Outcome)
		}))

	// test writes: deliver through Segment with the same Visitor ID and bind it to the same Contact
	// so the export can expose both namespaces.
	// test writes: connecting Segment makes a second namespace for the shared Visitor ID in the privacy checks.
	builtin, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, siteapi.SiteEventSourcesAddInputParams{WorkspaceId: workspace, Platform: "segment"})
	require.NoError(t, err)
	// test writes: a trusted Segment Identify binds its Visitor to the same Contact for the export check.
	trustedBuiltin, err := owner.SiteEventSourcesUpdate(ctx, &siteapi.SiteUpdateEventSourceInput{ServerOnly: true},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceId: workspace, Platform: "segment", InputId: builtin.Resource.InputId})
	require.NoError(t, err)
	post("segment", trustedBuiltin.Key.Value, `{"messageId":"same-id","type":"track","anonymousId":"same-visitor","event":"Segment viewed"}`, http.StatusOK)
	post("segment", trustedBuiltin.Key.Value, `{"messageId":"bind","type":"identify","anonymousId":"same-visitor","userId":"example-cdp-person","traits":{"email":"example-cdp-person@example.com"}}`, http.StatusOK)
	exporter := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	export, err := exporter.ContactExportsCreate(ctx, &externalapi.ContactExportInput{
		Email: externalapi.NewOptEmailAddress("example-cdp-person@example.com"),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, _ := readExport(t, export)
	assert.ElementsMatch(t, []string{"segment", examplecdp.ID}, lo.Map(doc.Visitors, func(visitor externalapi.ContactExportVisitor, _ int) string {
		assert.Equal(t, "same-visitor", visitor.VisitorId)
		return visitor.Namespace
	}))

	// test writes: deliver to two unbound Visitors with the same ID and erase each by namespace.
	post(examplecdp.ID, rotated.Key.Value, `{"id":"anonymous","operation":"track","visitor":"anonymous","name":"Example viewed"}`, http.StatusOK)
	post("segment", trustedBuiltin.Key.Value, `{"messageId":"anonymous","type":"track","anonymousId":"anonymous","event":"Segment viewed"}`, http.StatusOK)
	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	erase := func(namespace string) error {
		return eraser.ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
			VisitorId: externalapi.NewOptString("anonymous"), VisitorNamespace: externalapi.NewOptString(namespace),
		}, externalapi.ContactErasuresCreateParams{})
	}
	require.NoError(t, erase(examplecdp.ID))
	testhelper.ExternalRefusal(t, erase(examplecdp.ID), http.StatusNotFound)
	require.NoError(t, erase("segment"))

	registry.renamed.Store(true)
	catalog, err = owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceId: workspace})
	require.NoError(t, err)
	entry, found = lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
		return entry.ProviderId == examplecdp.ID
	})
	require.True(t, found)
	assert.Equal(t, "Renamed CDP", entry.DisplayName)
	assert.Contains(t, entry.SetupInstructions.Value, "\nCatalog destination: ")
	// Switching sender setup keeps the credential and the original message ID.
	post(examplecdp.ID, rotated.Key.Value, track, http.StatusOK)
	live, err = owner.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
		WorkspaceId: workspace, Source: siteapi.NewOptString(examplecdp.ID),
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"accepted", "duplicate"},
		lo.FilterMap(live.Items, func(attempt siteapi.SiteTrackingAttempt, _ int) (string, bool) {
			return string(attempt.Outcome), string(attempt.Call) == "event"
		}))

	list, err := owner.SiteEventSourcesList(ctx, siteapi.SiteEventSourcesListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	source, found := lo.Find(list, func(source siteapi.SiteEventSourceResource) bool { return source.Platform == platform })
	require.True(t, found)
	assert.False(t, source.LastDeliveredAt.Null)
	assert.Equal(t, rotated.Resource.ID, source.ID)
	assert.Equal(t, rotated.Resource.KeyPrefix, source.KeyPrefix)
	assert.Equal(t, rotated.Resource.KeyIssuedAt, source.KeyIssuedAt)

	clock.Advance(25 * time.Hour)
	attention, err := owner.SiteAttentionGet(ctx, siteapi.SiteAttentionGetParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Contains(t, lo.FilterMap(attention.Items, func(item siteapi.SiteAttentionItem, _ int) (string, bool) {
		source, isSource := item.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
		return source.Platform, isSource && item.Kind == siteapi.AttentionKindEventSourceQuiet
	}), platform)

	// test writes: revoking the Key prevents its next delivery.
	require.NoError(t, admin.SiteEventSourcesRevokeKey(ctx, siteapi.SiteEventSourcesRevokeKeyParams{WorkspaceId: workspace, Platform: platform, InputId: source.InputId}))
	post(examplecdp.ID, rotated.Key.Value, track, http.StatusUnauthorized)
	// test writes: reconnection keeps the source identity and trust declaration.
	reconnected, err := owner.SiteEventSourcesReissueKey(ctx, siteapi.SiteEventSourcesReissueKeyParams{WorkspaceId: workspace, Platform: platform, InputId: source.InputId})
	require.NoError(t, err)
	assert.Equal(t, source.ID, reconnected.Resource.ID)
	assert.True(t, reconnected.Resource.ServerOnly)
	post(examplecdp.ID, reconnected.Key, track, http.StatusOK)
}

type renamableEventSourceCatalog struct {
	*providerexec.Registry

	renamed atomic.Bool
}

func (catalog *renamableEventSourceCatalog) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	manifests, err := catalog.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		if manifest.GetProviderId() == examplecdp.ID && catalog.renamed.Load() {
			manifest.DisplayName = "Renamed CDP"
			manifest.SetupInstructions += "\n\nCatalog destination: Configure it with the same endpoint and bearer Key."
		}
	}
	return manifests, err
}
