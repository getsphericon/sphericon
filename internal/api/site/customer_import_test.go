package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// customerStore is a store with one customer, whose address bounced. Its account may read the customers unless
// closed is set.
type customerStore struct {
	remoteStore

	closed bool
	reads  atomic.Int32
}

func (s *customerStore) Provider() providerexec.Provider {
	provider := s.remoteStore.Provider()
	provider.Connection = s
	return provider
}

func (s *customerStore) CheckConnection(context.Context, *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	availability := v1.CheckState_CHECK_STATE_AVAILABLE
	if s.closed {
		availability = v1.CheckState_CHECK_STATE_UNAVAILABLE
	}
	return &v1.CheckConnectionResponse{
		Access:        v1.CheckState_CHECK_STATE_AVAILABLE,
		ImportStreams: []*v1.ResourceAccess{{Id: "customers", Availability: availability}},
		GrantedScopes: []string{"read_customers", "read_orders"},
	}, nil
}

func (s *customerStore) answer(*http.Request) (*http.Response, error) {
	s.reads.Add(1)
	response := httptest.NewRecorder()
	metafield := func(key, value string) map[string]any {
		return map[string]any{"namespace": "custom", "key": key, "value": value, "type": "single_line_text_field"}
	}
	err := json.NewEncoder(response).Encode(map[string]any{"data": map[string]any{"customers": map[string]any{"nodes": []any{map[string]any{
		"id": "gid://shopify/Customer/42", "firstName": "Ada",
		"defaultEmailAddress": map[string]any{"emailAddress": fixtures.ContactTidewaterSuppressedEmail},
		"metafields": map[string]any{"nodes": []any{
			metafield("loyalty", "gold"), metafield("region", "europe"), metafield("refresh_token", "fixture-never-import"),
		}},
	}}}}})
	return response.Result(), err
}

// newCustomerStore is Tidewater with the store under provider: Shopify embedded, any other behind the executor.
func newCustomerStore(t *testing.T, provider string, closed bool) (*tideEnv, *customerStore) {
	t.Helper()
	store := &customerStore{closed: closed}
	store.remoteStore = remoteStore{id: provider, shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(store.answer)})}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(store.Provider()))
	env := newTideEnv(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, provider != shopify.ID)), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
	}))
	return env, store
}

func customersOf(connectionID int64) streamImportAt {
	return streamImportAt{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(connectionID), StreamID: "customers"}
}

// customerStores are the stores of Tidewater, one under each adapter.
var customerStores = map[string]int64{
	shopify.ID:        fixtures.ConnectionTidewaterChosenCustomersID,
	"examplecommerce": fixtures.ConnectionTidewaterEverythingCustomersID,
}

func TestSiteStreamImportsCreatePreviewShowsTheFieldsAndNoSecret(t *testing.T) {
	for provider, connectionID := range customerStores {
		t.Run(provider, func(t *testing.T) {
			env, _ := newCustomerStore(t, provider, false)
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			before := env.runsOf(t, connectionID, "customers")

			preview, err := owner.SiteStreamImportsCreatePreview(t.Context(), fakeCustomerPageForm(), siteapi.SiteStreamImportsCreatePreviewParams(customersOf(connectionID)))

			require.NoError(t, err)
			custom := lo.Filter(preview.Fields, func(field siteapi.CustomerImportField, _ int) bool { return strings.Contains(field.Key, ".custom.") })
			assert.ElementsMatch(t, []siteapi.CustomerImportField{
				{Key: provider + ".custom.loyalty", Example: "gold"}, {Key: provider + ".custom.region", Example: "europe"},
			}, custom)
			after := env.runsOf(t, connectionID, "customers")
			assert.Equal(t, runIDs(before), runIDs(after), "a preview is no synchronization")
		})
	}
}

func TestSiteStreamImportsCreatePreviewDoesNotFindAnotherWorkspacesStore(t *testing.T) {
	env, store := newCustomerStore(t, shopify.ID, false)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteStreamImportsCreatePreviewParams(customersOf(fixtures.ConnectionTidewaterChosenCustomersID))
	params.WorkspaceID = eid(fixtures.GlobexID)

	_, err := jane.SiteStreamImportsCreatePreview(t.Context(), fakeCustomerPageForm(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	reads := store.reads.Load()
	assert.Equal(t, int32(0), reads, "the store is not asked")
}

// Nobody is imported before a Member has chosen whom and what.
func TestSiteStreamImportsStartRefusesCustomersNobodyChose(t *testing.T) {
	env, _ := newCustomerStore(t, shopify.ID, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	_, err := owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(customersOf(fixtures.ConnectionTidewaterUnimportedCustomersID)))

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	queued := env.queuedReads(t)
	assert.Empty(t, queued)
}

func TestSiteStreamImportsUpdateChoosesTheFieldsOfTheCustomers(t *testing.T) {
	env, _ := newCustomerStore(t, shopify.ID, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := fakeCustomerImportForm(gofakeit.New(1))
	form.SyncMode, form.Mode = "manual", siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual)
	form.Fields = []string{"email", "firstName", "shopify.custom.loyalty"}

	saved, err := owner.SiteStreamImportsUpdate(t.Context(), form, siteapi.SiteStreamImportsUpdateParams(customersOf(fixtures.ConnectionTidewaterUnimportedCustomersID)))

	require.NoError(t, err)
	assert.Equal(t, siteapi.CustomerImportModeManual, saved.Mode)
	assert.ElementsMatch(t, []string{"email", "firstName", "shopify.custom.loyalty"}, saved.Fields)
	assert.Equal(t, siteapi.StreamImportStateIdle, saved.State)
	row := env.streamRow(t, fixtures.ConnectionTidewaterUnimportedCustomersID, "customers")
	assert.Equal(t, importstream.Idle, row.ImportState)
	assert.Equal(t, customerimportmode.Manual, row.Settings.Mode)
	assert.Equal(t, "manual", row.Settings.SyncMode)
	assert.ElementsMatch(t, form.Fields, row.Settings.Fields)
}

func TestSiteStreamImportsUpdateRefusesCustomersTheAccountMayNotRead(t *testing.T) {
	env, _ := newCustomerStore(t, shopify.ID, true)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := fakeCustomerImportForm(gofakeit.New(1))

	_, err := owner.SiteStreamImportsUpdate(t.Context(), form, siteapi.SiteStreamImportsUpdateParams(customersOf(fixtures.ConnectionTidewaterUnimportedCustomersID)))

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	saved := env.streamsOf(t, fixtures.ConnectionTidewaterUnimportedCustomersID)
	assert.Empty(t, saved)
}

// streamsOf are the streams saved of the Connection.
func (e *tideEnv) streamsOf(t *testing.T, connectionID int64) []string {
	t.Helper()
	ids, err := e.Unscoped.ConnectionImportStream.Query().Where(connectionimportstream.ConnectionID(connectionID)).
		Select(connectionimportstream.FieldStreamID).Strings(t.Context())
	require.NoError(t, err)
	return ids
}

// Changed settings start the import over: what it read was chosen otherwise.
func TestSiteStreamImportsUpdateStartsTheImportOver(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider((&integrationstest.ChangingFeed{}).Provider()))
	owner := env.SiteActor(t, fixtures.LedgerlineOwnerEmail)
	form := fakeCustomerImportForm(gofakeit.New(1))
	form.SyncMode, form.Mode = "all", siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual)
	form.Fields = []string{"email"}
	params := siteapi.SiteStreamImportsUpdateParams{
		WorkspaceID: eid(fixtures.LedgerlineID), ConnectionID: eid(fixtures.ConnectionLedgerlineHalfwayFeedID), StreamID: integrationstest.ChangingFeedPeople,
	}

	changed, err := owner.SiteStreamImportsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.StreamImportStateIdle, changed.State)
	assert.Equal(t, siteapi.StreamImportProgress{}, changed.Progress)
	row := env.streamRow(t, fixtures.ConnectionLedgerlineHalfwayFeedID, integrationstest.ChangingFeedPeople)
	assert.Empty(t, row.Checkpoint)
	assert.Equal(t, importstream.Idle, row.ImportState)
	assert.Equal(t, []string{"email"}, row.Settings.Fields)
}

// The chosen fields are imported and no other; with everything chosen, what the store adds later is too. The
// address stays suppressed.
func TestACustomerImportUsesTheSavedFieldsAndKeepsTheSuppression(t *testing.T) {
	for provider, want := range map[string]exactjson.Object{
		shopify.ID:        {"shopify.custom.loyalty": "gold"},
		"examplecommerce": {"examplecommerce.custom.loyalty": "gold", "examplecommerce.custom.region": "europe"},
	} {
		t.Run(provider, func(t *testing.T) {
			env, _ := newCustomerStore(t, provider, false)
			connectionID := customerStores[provider]

			outcome := env.work(t.Context(), connectionID, "customers")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			row := env.streamRow(t, connectionID, "customers")
			assert.Equal(t, importstream.Complete, row.ImportState)
			assert.Equal(t, int64(1), row.Progress.Updated)
			assert.Equal(t, int64(0), row.Progress.Created)
			person, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactTidewaterSuppressedID)
			require.NoError(t, err)
			assert.Equal(t, new("Ada"), person.FirstName)
			assert.Equal(t, want, person.CustomFields)
			suppressed, err := env.Unscoped.Suppression.Query().Where(suppression.WorkspaceID(fixtures.TidewaterID)).
				Select(suppression.FieldDestination).Strings(t.Context())
			require.NoError(t, err)
			assert.Equal(t, []string{fixtures.ContactTidewaterSuppressedEmail}, suppressed)
		})
	}
}
