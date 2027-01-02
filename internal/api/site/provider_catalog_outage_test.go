package site_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// afterRestartInOutage is an Instance that discovered the manifest once and was restarted while the
// executor that serves it does not answer: it knows the Provider from its catalog cache alone.
func afterRestartInOutage(t *testing.T, manifest *integrationv1.ProviderManifest) *testhelper.TestEnv {
	t.Helper()
	policy := providerexecutor.Policy{
		Now:       time.Now,
		Routes:    map[string]string{manifest.GetProviderId(): "service"},
		CachePath: filepath.Join(t.TempDir(), "catalog.json"),
	}
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})
	installed, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"service": remote}, policy)
	require.NoError(t, err)
	_, err = installed.Refresh(t.Context())
	require.NoError(t, err)
	restarted, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"service": &offlineCatalogExecutor{}}, policy)
	require.NoError(t, err)
	return testhelper.Setup(t, testhelper.WithProviderExecutor(restarted))
}

func TestSiteProviderCatalogRetainsMetadataAfterExecutorOutageAndRestart(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	manifest.DisplayName = "Remote Vonage"
	manifest.SetupSections = []*integrationv1.SetupSection{{Title: "Prepare the account", Body: "Choose a sender."}}
	env := afterRestartInOutage(t, manifest)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, "Remote Vonage", catalog[0].DisplayName)
	assert.Equal(t, vonageLogoHash(), catalog[0].LogoHash)
	assert.Equal(t, siteapi.ProviderSetupExecutorUnavailable, catalog[0].Setup)
	assert.NotEmpty(t, catalog[0].AccountSchema)
	assert.NotEmpty(t, catalog[0].UseSchemas["smsSend"])
	assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Prepare the account", Body: "Choose a sender."}}, catalog[0].SetupSections)
}

func TestSiteProviderLogoIsServedDuringAnOutage(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	env := afterRestartInOutage(t, manifest)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsLogoParams{WorkspaceID: acme(), Hash: vonageLogoHash()}

	result, err := john.SiteConnectionsLogo(t.Context(), params)

	require.NoError(t, err)
	logo, ok := result.(*siteapi.SiteConnectionsLogoOKHeaders)
	require.True(t, ok)
	data, err := io.ReadAll(logo.Response.Data)
	require.NoError(t, err)
	assert.Equal(t, manifest.GetLogoPng(), data)
}

func TestSiteConnectionIsReadDuringAnOutage(t *testing.T) {
	env := afterRestartInOutage(t, vonage.New(nil, "").Manifest)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierVonageID)}

	account, err := cora.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.ConnectionCourierVonageName), account.Name)
}

func TestSiteConnectionIsNotCreatedDuringAnOutage(t *testing.T) {
	env := afterRestartInOutage(t, vonage.New(nil, "").Manifest)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage", testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}), smsFirstSender("vonage"))

	_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	saved := connectionNamed(t, env, form.Name)
	assert.False(t, saved)
}

// A new connection needs an available adapter.
func TestSiteEventSourceIsNotAddedDuringAnAdapterOutage(t *testing.T) {
	env := afterRestartInOutage(t, segment.New().Manifest)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: "segment"}
	form := &siteapi.SiteCreateEventSourceInput{Name: siteapi.EventSourceInputLabel(gofakeit.New(1).Company())}

	_, err := john.SiteEventSourcesAddInput(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	added, err := env.Unscoped.EventSourceInput.Query().Where(eventsourceinput.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, added)
}

// A platform the Instance never knew is an invalid reference, not an outage.
func TestSiteEventSourceOfAnUnknownPlatformIsRefusedDuringAnAdapterOutage(t *testing.T) {
	env := afterRestartInOutage(t, segment.New().Manifest)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: "not-a-platform"}
	form := &siteapi.SiteCreateEventSourceInput{Name: siteapi.EventSourceInputLabel(gofakeit.New(1).Company())}

	_, err := john.SiteEventSourcesAddInput(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorCodeInvalidReference, refusal.Code.Value)
}

func TestSiteDataSourcesAreListedDuringAnAdapterOutage(t *testing.T) {
	env := afterRestartInOutage(t, segment.New().Manifest)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteDataSourcesListParams{WorkspaceID: eid(fixtures.GlobexID)}

	summaries, err := mary.SiteDataSourcesList(t.Context(), params)

	require.NoError(t, err)
	service, listed := lo.Find(summaries, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == "segment" })
	require.True(t, listed)
	assert.Equal(t, int32(2), service.EnabledCount)
	assert.Equal(t, int32(2), service.AttentionCount)
	assert.True(t, service.LastActivityAt.Null)
	assert.True(t, service.CanViewLiveEvents)
}

// The Key is replaced on elevation while the chosen adapter cannot answer.
func TestSiteEventSourceKeyElevationWorksDuringAnAdapterOutage(t *testing.T) {
	env := afterRestartInOutage(t, segment.New().Manifest)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteEventSourcesUpdateParams{WorkspaceID: eid(fixtures.GlobexID), InputID: eid(fixtures.EventSourceGlobexSegmentDefaultID)}
	form := &siteapi.SiteUpdateEventSourceInput{Name: "Default", ServerOnly: true}

	rotated, err := jane.SiteEventSourcesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.EventSourceGlobexSegmentID), rotated.Resource.ID)
	assert.NotEqual(t, "globexsegmnt", rotated.Resource.KeyPrefix.Value)
	keys := storedInputKeys(t, env, fixtures.EventSourceGlobexSegmentDefaultID)
	assert.Contains(t, keys, rotated.Resource.KeyPrefix.Value, "the new Key is stored")
}

type offlineCatalogExecutor struct {
	integrationexecutor.Registry
}

func (*offlineCatalogExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return nil, errors.New("executor unavailable")
}
