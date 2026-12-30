package site_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteProviderCatalogRetainsMetadataAfterExecutorOutageAndRestart(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	manifest.DisplayName = "Remote Vonage"
	manifest.SetupSections = []*integrationv1.SetupSection{{Title: "Prepare the account", Body: "Choose a sender."}}
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})
	policy := providerexecutor.Policy{
		Now:       time.Now,
		Routes:    map[string]string{"vonage": "messaging"},
		CachePath: filepath.Join(t.TempDir(), "catalog.json"),
	}
	installed, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"messaging": remote}, policy)
	require.NoError(t, err)
	_, err = installed.Refresh(t.Context())
	require.NoError(t, err)

	restarted, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{
		"messaging": &offlineCatalogExecutor{},
	}, policy)
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(restarted))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, "Remote Vonage", catalog[0].DisplayName)
	require.NotEmpty(t, catalog[0].LogoHash)
	logo, err := actor.SiteConnectionsLogo(t.Context(), siteapi.SiteConnectionsLogoParams{
		WorkspaceID: workspaceID, Hash: catalog[0].LogoHash,
	})
	require.NoError(t, err)
	response, ok := logo.(*siteapi.SiteConnectionsLogoOKHeaders)
	require.True(t, ok)
	data, err := io.ReadAll(response.Response.Data)
	require.NoError(t, err)
	assert.Equal(t, manifest.GetLogoPng(), data)
	assert.Equal(t, siteapi.ProviderSetupExecutorUnavailable, catalog[0].Setup)
	assert.NotEmpty(t, catalog[0].AccountSchema)
	assert.NotEmpty(t, catalog[0].UseSchemas["smsSend"])
	assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Prepare the account", Body: "Choose a sender."}}, catalog[0].SetupSections)

	connection, err := actor.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{
		WorkspaceID:  workspaceID,
		ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.ConnectionAcmeVonageName), connection.Name)

	_, err = actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Unavailable account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
}

func TestSiteEventSourceKeyElevationWorksDuringAnAdapterOutage(t *testing.T) {
	ctx := t.Context()
	policy := providerexecutor.Policy{
		Now:       time.Now,
		Routes:    map[string]string{"segment": "cdp"},
		CachePath: filepath.Join(t.TempDir(), "catalog.json"),
	}
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{segment.New().Manifest})
	installed, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"cdp": remote}, policy)
	require.NoError(t, err)
	_, err = installed.Refresh(ctx)
	require.NoError(t, err)

	restarted, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"cdp": &offlineCatalogExecutor{}}, policy)
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(restarted))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)

	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: "segment"}
	// test writes: a new connection needs an available adapter.
	_, err = actor.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, params)
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)

	params.Platform = "not-a-platform"
	// test writes: an unknown platform is an invalid reference.
	_, err = actor.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, params)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorCodeInvalidReference, problem.Code.Value)

	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	summaries, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceID: globex})
	require.NoError(t, err)
	service, listed := lo.Find(summaries, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == "segment" })
	require.True(t, listed)
	assert.EqualValues(t, 2, service.EnabledCount)
	assert.EqualValues(t, 2, service.AttentionCount)
	assert.True(t, service.LastActivityAt.Null)
	assert.True(t, service.CanViewLiveEvents)

	// test writes: replace the Key on elevation while the chosen adapter cannot answer.
	rotated, err := env.SiteActor(t, fixtures.OwnerJaneEmail).SiteEventSourcesUpdate(ctx,
		&siteapi.SiteUpdateEventSourceInput{Name: "Default", ServerOnly: true},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceID: globex, InputID: testhelper.EID[siteapi.EntityID](fixtures.EventSourceGlobexSegmentDefaultID)})
	require.NoError(t, err)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.EventSourceGlobexSegmentID), rotated.Resource.ID)
	assert.NotEqual(t, "globexsegmnt", rotated.Resource.KeyPrefix.Value)
}

type offlineCatalogExecutor struct {
	integrationexecutor.Registry
}

func (*offlineCatalogExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return nil, errors.New("executor unavailable")
}
