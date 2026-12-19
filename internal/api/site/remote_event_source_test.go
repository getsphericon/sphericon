package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const remoteFeedID = "fixture-event-feed"

// The test service uses a compatible webhook payload format and publishes its own identity and guide.
type remoteFeed struct{ segment.Provider }

func (remoteFeed) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: remoteFeedID, DisplayName: "Example Event Feed", SettingsVersion: 1,
		Capabilities:     []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EVENT_SOURCE},
		DocumentationUrl: "https://example.com/event-feed",
		SetupSections:    []*integrationv1.SetupSection{{Title: "Forward events", Body: "Use the connection's Key."}},
	}
}

func TestRemoteEventSourceJourneyWithNamedInputs(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(remoteFeed{}))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(integrationstest.Remote(t, registry)))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceId: acme()})
	require.NoError(t, err)
	entries := lo.Filter(catalog, func(entry siteapi.SiteProviderCatalogEntry, _ int) bool { return entry.ProviderId == remoteFeedID })
	require.Equal(t, []string{remoteFeedID}, lo.Map(entries, providerCatalogID))
	feed := entries[0]
	assert.Equal(t, "Example Event Feed", feed.DisplayName)
	assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Forward events", Body: "Use the connection's Key."}}, feed.SetupSections)
	assert.True(t, feed.CanAddEventSourceInput.Or(false))
	paths, ok := feed.EventSourcePaths.Get()
	require.True(t, ok)

	// test writes: create two feeds and observe samples, live delivery, replay and disabled status.
	create := siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: feed.ProviderId}
	input := &siteapi.SiteCreateEventSourceInput{Name: "Website"}
	_, err = member.SiteEventSourcesAddInput(ctx, input, create)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	website, err := owner.SiteEventSourcesAddInput(ctx, input, create)
	require.NoError(t, err)
	backend, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{
		Name: "Backend", ServerOnly: siteapi.NewOptBool(true),
	}, create)
	require.NoError(t, err)
	assert.Equal(t, website.Resource.ID, backend.Resource.ID)
	require.NotEqual(t, website.Key, backend.Key)

	deliver := func(path, key, body string, status int) {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		response := env.Serve(req)
		require.Equal(t, status, response.Code, response.Body.String())
	}
	attempts := func(id siteapi.EntityId) []string {
		listed, err := member.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
			WorkspaceId: acme(), InputId: siteapi.NewOptEntityId(id),
		})
		require.NoError(t, err)
		return attemptOutcomes(listed.Items)
	}

	track := fixtureInputMessage(t, "segment", "track_anonymous", nil)
	identify := fixtureInputMessage(t, "segment", "identify_anonymous", map[string]any{
		"userId": "fixture-remote-visitor", "traits": map[string]string{"email": fixtures.ContactAliceEmail},
	})
	deliver(paths.TestDelivery, backend.Key, track, http.StatusOK)
	sample := string(siteapi.SiteTrackingOutcomeTestParsed)
	assert.Equal(t, []string{sample}, attempts(backend.Resource.InputId))
	afterSample := lo.Filter(listEventSources(t, member), func(input siteapi.SiteEventSourceResource, _ int) bool {
		return input.Platform == remoteFeedID
	})
	assert.ElementsMatch(t, []siteapi.SiteEventSourceResource{website.Resource, backend.Resource}, afterSample)

	deliver(paths.Delivery, website.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, identify, http.StatusOK)
	accepted := string(siteapi.SiteTrackingOutcomeAccepted)
	assert.Equal(t, []string{accepted}, attempts(website.Resource.InputId))
	assert.ElementsMatch(t, []string{sample, accepted, string(siteapi.SiteTrackingOutcomeDuplicate), accepted}, attempts(backend.Resource.InputId))

	exported, err := owner.SiteContactsExport(ctx, siteapi.SiteContactsExportParams{
		WorkspaceId: acme(), ID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)),
	})
	require.NoError(t, err)
	history := readSiteExport(t, exported)
	tracks := lo.Filter(history.Events, func(event siteapi.ContactExportEvent, _ int) bool { return event.Action == "Pricing Viewed" })
	assert.Equal(t, []string{remoteFeedID, remoteFeedID}, lo.Map(tracks, func(event siteapi.ContactExportEvent, _ int) string {
		return event.VisitorNamespace.Or("")
	}))

	disable := siteapi.SiteEventSourcesDisableParams{WorkspaceId: acme(), Platform: remoteFeedID, InputId: website.Resource.InputId}
	testhelper.SiteRefusal(t, member.SiteEventSourcesDisable(ctx, disable), http.StatusForbidden)
	require.NoError(t, owner.SiteEventSourcesDisable(ctx, disable))
	deliver(paths.Delivery, website.Key, track, http.StatusForbidden)
	deliver(paths.TestAuth, backend.Key, "", http.StatusOK)

	summaries, err := member.SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceId: acme()})
	require.NoError(t, err)
	rows := lo.Filter(summaries, func(row siteapi.SiteDataSourceSummary, _ int) bool { return row.ProviderId == remoteFeedID })
	require.Equal(t, []string{remoteFeedID}, lo.Map(rows, dataSourceProviderID))
	assert.EqualValues(t, 2, rows[0].ConnectionCount)
	assert.EqualValues(t, 1, rows[0].EnabledCount)
	assert.False(t, rows[0].LastActivityAt.Null)
}
