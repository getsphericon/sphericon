package site_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const remoteFeedID = "fixture-event-feed"

func TestRemoteEventSourceJourneyWithNamedInputs(t *testing.T) {
	env := testhelper.Setup(t, configuredProviderExecution(t, integrationstest.EventFeed{}))
	eventSourceJourney(t, env)
}

func eventSourceJourney(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)
	entries := lo.Filter(catalog, func(entry siteapi.SiteProviderCatalogEntry, _ int) bool { return entry.ProviderID == remoteFeedID })
	require.Equal(t, []string{remoteFeedID}, providerCatalogIDs(entries))
	feed := entries[0]
	assert.Equal(t, "Example Event Feed", feed.DisplayName)
	assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Forward events", Body: "Use the connection's Key."}}, feed.SetupSections)
	assert.True(t, feed.CanAddEventSourceInput.Or(false))
	paths, ok := feed.EventSourcePaths.Get()
	require.True(t, ok)

	create := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: feed.ProviderID}
	input := &siteapi.SiteCreateEventSourceInput{Name: "Website"}
	// test writes: verify that a Member cannot add a feed.
	_, err = member.SiteEventSourcesAddInput(ctx, input, create)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: verify delivery through the first input of the remote feed.
	website, err := owner.SiteEventSourcesAddInput(ctx, input, create)
	require.NoError(t, err)
	// test writes: verify a separate key and replay history for the second input.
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
	attempts := func(id siteapi.EntityID) []string {
		listed, err := member.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
			WorkspaceID: acme(), InputID: siteapi.NewOptEntityID(id),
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
	assert.Equal(t, []string{sample}, attempts(backend.Resource.InputID))
	afterSample := lo.Filter(listEventSources(t, member), func(input siteapi.SiteEventSourceResource, _ int) bool {
		return input.Platform == remoteFeedID
	})
	assert.ElementsMatch(t, []siteapi.SiteEventSourceResource{website.Resource, backend.Resource}, afterSample)

	deliver(paths.Delivery, website.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, track, http.StatusOK)
	deliver(paths.Delivery, backend.Key, identify, http.StatusOK)
	accepted := string(siteapi.SiteTrackingOutcomeAccepted)
	assert.Equal(t, []string{accepted}, attempts(website.Resource.InputID))
	assert.ElementsMatch(t, []string{sample, accepted, string(siteapi.SiteTrackingOutcomeDuplicate), accepted}, attempts(backend.Resource.InputID))

	// test writes: inspect the visitor namespace of accepted events in the export.
	exported, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{WorkspaceID: acme(), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)})
	require.NoError(t, err)
	history := readSiteExport(t, exported)
	tracks := lo.Filter(history.Events, func(event siteapi.ContactExportEvent, _ int) bool { return event.Action == "Pricing Viewed" })
	assert.Equal(t, []string{remoteFeedID, remoteFeedID}, lo.Map(tracks, func(event siteapi.ContactExportEvent, _ int) string {
		return event.VisitorNamespace.Or("")
	}))

	disable := siteapi.SiteEventSourcesDisableParams{WorkspaceID: acme(), InputID: website.Resource.InputID}
	// test writes: verify that a Member cannot disable the input.
	testhelper.SiteRefusal(t, member.SiteEventSourcesDisable(ctx, disable), http.StatusForbidden)
	// test writes: verify the disabled input refuses delivery and its sibling still works.
	require.NoError(t, owner.SiteEventSourcesDisable(ctx, disable))
	deliver(paths.Delivery, website.Key, track, http.StatusForbidden)
	deliver(paths.TestAuth, backend.Key, "", http.StatusOK)

	summaries, err := member.SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceID: acme()})
	require.NoError(t, err)
	rows := lo.Filter(summaries, func(row siteapi.SiteDataSourceSummary, _ int) bool { return row.ProviderID == remoteFeedID })
	require.Equal(t, []string{remoteFeedID}, lo.Map(rows, dataSourceProviderID))
	assert.EqualValues(t, 2, rows[0].ConnectionCount)
	assert.EqualValues(t, 1, rows[0].EnabledCount)
	assert.False(t, rows[0].LastActivityAt.Null)
}

func TestRemoteOnlyEventSourceKeepsItsInputAndHistoryAfterAnOutage(t *testing.T) {
	var offline atomic.Bool
	env := testhelper.Setup(t, configuredProviderExecution(t, versionedEventFeed{}, grpc.UnaryInterceptor(
		func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if offline.Load() {
				return nil, status.Error(codes.Unavailable, "executor offline")
			}
			return next(ctx, req)
		},
	)))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)
	feed, ok := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == remoteFeedID })
	require.True(t, ok)
	paths, ok := feed.EventSourcePaths.Get()
	require.True(t, ok)

	// test writes: configure the remote-only feed and record a delivery before its outage.
	input, err := owner.SiteEventSourcesAddInput(ctx,
		&siteapi.SiteCreateEventSourceInput{Name: "Support backend", ServerOnly: siteapi.NewOptBool(true)},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: feed.ProviderID})
	require.NoError(t, err)
	deliver := func(eventID string, want int) {
		t.Helper()
		body := fixtureInputMessage(t, "segment", "track_anonymous", map[string]any{"messageId": eventID})
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, paths.Delivery, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+input.Key)
		response := env.Serve(req)
		require.Equal(t, want, response.Code, response.Body.String())
	}
	deliver("before-outage", http.StatusOK)

	// test writes: retry the interrupted delivery using the original receiving address and Key.
	offline.Store(true)
	deliver("during-outage", http.StatusServiceUnavailable)
	offline.Store(false)
	deliver("during-outage", http.StatusOK)
	deliver("before-outage", http.StatusOK)

	saved, ok := lo.Find(listEventSources(t, owner), func(entry siteapi.SiteEventSourceResource) bool {
		return entry.InputID == input.Resource.InputID
	})
	require.True(t, ok)
	assert.Equal(t, input.Resource.ID, saved.ID)
	assert.Equal(t, input.Resource.InputName, saved.InputName)
	assert.Equal(t, input.Resource.KeyPrefix, saved.KeyPrefix)
	assert.Equal(t, input.Resource.ServerOnly, saved.ServerOnly)

	history, err := owner.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
		WorkspaceID: acme(), InputID: siteapi.NewOptEntityID(saved.InputID),
	})
	require.NoError(t, err)
	accepted := string(siteapi.SiteTrackingOutcomeAccepted)
	assert.ElementsMatch(t, []string{accepted, string(siteapi.SiteTrackingOutcomeRejected), accepted, string(siteapi.SiteTrackingOutcomeDuplicate)}, attemptOutcomes(history.Items))
}

// An Event source's settings version is an adapter decision and independent of the RPC protocol.
type versionedEventFeed struct{ integrationstest.EventFeed }

func (feed versionedEventFeed) Manifest() *v1.ProviderManifest {
	manifest := feed.EventFeed.Manifest()
	manifest.SettingsVersion, manifest.SettingsVersionsRead = 2, []uint32{2}
	return manifest
}
