package external_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/getsphericon/integrations/examples/examplecdp"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/visitor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// relayExampleCDPKey is the Key of Relay's input of the installed platform (fixtures).
const relayExampleCDPKey = "omes_relayexample_relay-example-cdp-secret-000000000000000"

// relayTrack is the installed platform's call that records Vera's view under the message id.
func relayTrack(t *testing.T, messageID string) string {
	t.Helper()
	return testhelper.Document(t, map[string]string{"id": messageID, "operation": "track", "visitor": "relay-vera", "name": "Example viewed"})
}

type renamableEventSourceCatalog struct {
	*integrationexecutor.Registry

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

// installedEventSource is the application with the example-cdp adapter installed beside Segment.
func installedEventSource(t *testing.T) (*testhelper.TestEnv, *renamableEventSourceCatalog) {
	t.Helper()
	catalog := &renamableEventSourceCatalog{Registry: integrationexecutor.NewRegistry()}
	require.NoError(t, catalog.Register(examplecdp.New()))
	require.NoError(t, catalog.Register(segment.New()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(catalog)), catalog
}

// eventSourceDelivery is a call of body to platform's delivery path under the Key of Relay's input.
func eventSourceDelivery(t *testing.T, platform, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.EventSourceDelivery.Link(platform).String(), strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+relayExampleCDPKey)
	req.Header.Set("Content-Type", "application/json")
	return req
}

// viewedSources are the Event sources of the stored Events of the track, one per Event.
func viewedSources(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return lo.Map(env.StoredEvents(t, "Example viewed"), func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.EventSourceID) })
}

func relayCatalogEntry(t *testing.T, catalog []siteapi.SiteProviderCatalogEntry) siteapi.SiteProviderCatalogEntry {
	t.Helper()
	entry, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == examplecdp.ID })
	require.True(t, found)
	return entry
}

func TestAnInstalledEventSourceIsInTheCatalog(t *testing.T) {
	env, _ := installedEventSource(t)
	owner := env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.RelayID)}

	catalog, err := owner.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entry := relayCatalogEntry(t, catalog)
	assert.Equal(t, "Example CDP", entry.DisplayName)
	assert.True(t, entry.DataSource.Value.ReceiveEvents.IsSet())
	assert.NotEmpty(t, entry.IconURL.Value)
	assert.NotEmpty(t, entry.SetupInstructions.Value)
	assert.Equal(t, siteapi.ProviderSetupEventSource, entry.Setup)
}

// An input of an installed platform is stored under its permanent platform ID.
func TestAnInstalledEventSourceTakesAnInputUnderItsPlatformID(t *testing.T) {
	env, _ := installedEventSource(t)
	owner := env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.RelayID), Platform: examplecdp.ID}

	// test writes: adding the input is the operation under test
	added, err := owner.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Backend"}, params)

	require.NoError(t, err)
	stored := env.Unscoped.EventSourceInput.Query().Where(eventsourceinput.ID(testhelper.Key(added.Resource.InputID))).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.EventSourceRelayExampleCDPID), stored.EventSourceID)
	assert.Equal(t, "Backend", stored.Name)
}

// The delivery path of an installed platform takes its calls: a track records the Event on its Event
// source.
func TestAnInstalledEventSourceTakesADelivery(t *testing.T) {
	env, _ := installedEventSource(t)
	delivery := eventSourceDelivery(t, examplecdp.ID, relayTrack(t, "same-id"))

	res := env.Serve(delivery)

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	sources := viewedSources(t, env)
	assert.Equal(t, []int64{fixtures.EventSourceRelayExampleCDPID}, sources)
	recorded := env.StoredEvents(t, "Example viewed")
	of := lo.Map(recorded, func(e *ent.Event, _ int) string {
		return fmt.Sprintf("contact %d, visitor %s", lo.FromPtr(e.ContactID), lo.FromPtr(e.VisitorID))
	})
	assert.Equal(t, []string{fmt.Sprintf("contact %d, visitor relay-vera", fixtures.ContactRelayVeraID)}, of)
	// The Visitor stays the one of the platform's namespace: the delivery made no other under its id.
	known := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.RelayID), visitor.VisitorID("relay-vera")).AllX(t.Context())
	namespaces := lo.Map(known, func(v *ent.Visitor, _ int) string {
		return fmt.Sprintf("source %d, contact %d", lo.FromPtr(v.EventSourceID), lo.FromPtr(v.ContactID))
	})
	assert.Equal(t, []string{fmt.Sprintf("source %d, contact %d", fixtures.EventSourceRelayExampleCDPID, fixtures.ContactRelayVeraID)}, namespaces)
}

// The Key of one platform's input does not open another platform's path.
func TestAnInstalledEventSourceKeyIsRefusedOnAnotherPlatformsPath(t *testing.T) {
	env, _ := installedEventSource(t)
	delivery := eventSourceDelivery(t, "segment", relayTrack(t, "same-id"))

	res := env.Serve(delivery)

	require.Equal(t, http.StatusUnauthorized, res.Code, res.Body.String())
	stored := env.StoredEvents(t, "Example viewed")
	assert.Empty(t, stored)
}

// A new sender setup of the adapter keeps the Key working.
func TestARenamedEventSourceKeepsItsKey(t *testing.T) {
	env, catalog := installedEventSource(t)
	catalog.renamed.Store(true)
	delivery := eventSourceDelivery(t, examplecdp.ID, relayTrack(t, "same-id"))

	res := env.Serve(delivery)

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	stored := viewedSources(t, env)
	assert.Equal(t, []int64{fixtures.EventSourceRelayExampleCDPID}, stored)
}

// The catalog shows an installed adapter's new name and setup.
func TestARenamedEventSourceIsRenamedInTheCatalog(t *testing.T) {
	env, installed := installedEventSource(t)
	installed.renamed.Store(true)
	owner := env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.RelayID)}

	catalog, err := owner.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entry := relayCatalogEntry(t, catalog)
	assert.Equal(t, "Renamed CDP", entry.DisplayName)
	assert.Contains(t, entry.SetupInstructions.Value, "\nCatalog destination: ")
}

// A message ID keeps its meaning across a new sender setup: the platform ID names its namespace.
// Fixtures: EventRelaySeenMessage came under the message id seen-before.
func TestARenamedEventSourceKnowsAMessageItHasSeen(t *testing.T) {
	env, catalog := installedEventSource(t)
	catalog.renamed.Store(true)
	again := eventSourceDelivery(t, examplecdp.ID, relayTrack(t, "seen-before"))

	res := env.Serve(again)

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	stored := env.StoredEvents(t, "Example viewed")
	assert.Empty(t, stored)
}

func TestAPrivacyExportNamesAnInstalledEventSourcesVisitorsByItsPlatformID(t *testing.T) {
	env, _ := installedEventSource(t)
	exporter := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeContactsExport))
	form := &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactRelayVeraEmail)}

	export, err := exporter.PrivacyDataExportsCreate(t.Context(), form)

	require.NoError(t, err)
	doc, _, _ := readExport(t, export)
	visitors := lo.Map(doc.Visitors, func(v externalapi.ContactExportVisitor, _ int) string { return v.Namespace + " " + v.VisitorID })
	assert.Equal(t, []string{examplecdp.ID + " relay-vera"}, visitors)
}

func TestAnInstalledEventSourcesVisitorIsErasedByItsPlatformID(t *testing.T) {
	env, _ := installedEventSource(t)
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeContactsErase))
	params := externalapi.VisitorsDeleteParams{VisitorID: "relay-anonymous", VisitorNamespace: externalapi.NewOptString(examplecdp.ID)}

	err := eraser.VisitorsDelete(t.Context(), params)

	require.NoError(t, err)
	left := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.RelayID)).Select(visitor.FieldVisitorID).StringsX(t.Context())
	assert.Equal(t, []string{"relay-vera"}, left)
}

// An installed platform's quiet input is named in the Workspace's attention by its platform ID
// (fixtures: last delivered three days ago).
func TestAQuietInstalledEventSourceNeedsAttention(t *testing.T) {
	env, _ := installedEventSource(t)
	owner := env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.RelayID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	quiet := lo.FilterMap(attention.Items, func(item siteapi.SiteAttentionItem, _ int) (string, bool) {
		source, isSource := item.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
		return source.Platform, isSource && item.Kind == siteapi.AttentionKindEventSourceQuiet
	})
	assert.Equal(t, []string{examplecdp.ID}, quiet)
}
