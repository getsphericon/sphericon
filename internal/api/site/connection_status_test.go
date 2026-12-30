package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each Connection reads as one status, and the Data sources page counts the stores that ask for a
// Member by it: the held ones and those that need attention, never a paused one.
func TestSiteDataSourcesCountTheStoresByTheirStatus(t *testing.T) {
	// A store is authorized through the app the operator registers for its Provider.
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-secret"}}
	}))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.InitechID)

	connections, err := owner.SiteConnectionsList(t.Context(), siteapi.SiteConnectionsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	statuses := lo.SliceToMap(connections, func(c siteapi.ConnectionResource) (siteapi.EntityID, siteapi.ConnectionStatus) {
		return c.ID, c.Status
	})
	for id, want := range map[int64]siteapi.ConnectionStatus{
		fixtures.ConnectionInitechWorkingStoreID:       siteapi.ConnectionStatusWorking,
		fixtures.ConnectionInitechRefusedStoreID:       siteapi.ConnectionStatusProviderRefused,
		fixtures.ConnectionInitechUnreadableStoreID:    siteapi.ConnectionStatusSettingsUnusable,
		fixtures.ConnectionInitechUnauthorizedStoreID:  siteapi.ConnectionStatusNeedsAttention,
		fixtures.ConnectionInitechPausedRefusedStoreID: siteapi.ConnectionStatusPaused,
		fixtures.ConnectionInitechStoreID:              siteapi.ConnectionStatusPaused,
	} {
		assert.Equal(t, want, statuses[testhelper.EID[siteapi.EntityID](id)], "Connection %d", id)
	}

	troubles := lo.SliceToMap(connections, func(c siteapi.ConnectionResource) (siteapi.EntityID, []siteapi.DataSourceTrouble) {
		return c.ID, c.Troubles
	})
	// A held store and a paused one list their troubles under the status of the hold or the pause.
	for id, want := range map[int64][]siteapi.DataSourceTrouble{
		fixtures.ConnectionInitechWorkingStoreID:      {},
		fixtures.ConnectionInitechUnauthorizedStoreID: {siteapi.DataSourceTroubleUnauthorized},
		fixtures.ConnectionInitechRefusedStoreID:      {siteapi.DataSourceTroubleUnsettledDelivery},
		fixtures.ConnectionInitechPausedRefusedStoreID: {
			siteapi.DataSourceTroubleUnconfirmedTopic, siteapi.DataSourceTroubleNotOffered,
		},
	} {
		assert.Equal(t, want, troubles[testhelper.EID[siteapi.EntityID](id)], "Connection %d", id)
	}

	asking := lo.CountBy(connections, func(c siteapi.ConnectionResource) bool {
		return c.ProviderID == "shopify" && c.Status != siteapi.ConnectionStatusWorking && c.Status != siteapi.ConnectionStatusPaused
	})
	require.Equal(t, 3, asking)
	sources, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	shopify, found := lo.Find(sources, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == "shopify" })
	require.True(t, found)
	assert.EqualValues(t, asking, shopify.AttentionCount)
}
