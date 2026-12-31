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

func connectionStatuses(accounts []siteapi.ConnectionResource) map[siteapi.EntityID]siteapi.ConnectionStatus {
	return lo.SliceToMap(accounts, func(c siteapi.ConnectionResource) (siteapi.EntityID, siteapi.ConnectionStatus) { return c.ID, c.Status })
}

// withShopifyApp registers the app a store is authorized through.
func withShopifyApp(cfg *config.Config) {
	cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-secret"}}
}

// Each Connection reads as one status, and lists its troubles, a held store and a paused one under the status
// of the hold or the pause.
func TestSiteConnectionsListShowsTheStatusAndTheTroubles(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(withShopifyApp))
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.InitechID)}

	accounts, err := olga.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	statuses := connectionStatuses(accounts)
	assert.Equal(t, siteapi.ConnectionStatusWorking, statuses[eid(fixtures.ConnectionInitechWorkingStoreID)])
	assert.Equal(t, siteapi.ConnectionStatusProviderRefused, statuses[eid(fixtures.ConnectionInitechRefusedStoreID)])
	assert.Equal(t, siteapi.ConnectionStatusSettingsUnusable, statuses[eid(fixtures.ConnectionInitechUnreadableStoreID)])
	assert.Equal(t, siteapi.ConnectionStatusNeedsAttention, statuses[eid(fixtures.ConnectionInitechUnauthorizedStoreID)])
	assert.Equal(t, siteapi.ConnectionStatusPaused, statuses[eid(fixtures.ConnectionInitechPausedRefusedStoreID)])
	assert.Equal(t, siteapi.ConnectionStatusPaused, statuses[eid(fixtures.ConnectionInitechStoreID)])
	troubles := lo.SliceToMap(accounts, func(c siteapi.ConnectionResource) (siteapi.EntityID, []siteapi.ConnectionTrouble) {
		return c.ID, c.Troubles
	})
	assert.Equal(t, []siteapi.ConnectionTrouble{}, troubles[eid(fixtures.ConnectionInitechWorkingStoreID)])
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleUnauthorized}, troubles[eid(fixtures.ConnectionInitechUnauthorizedStoreID)])
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleUnsettledDelivery}, troubles[eid(fixtures.ConnectionInitechRefusedStoreID)])
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleUnconfirmedTopic, siteapi.ConnectionTroubleNotOffered},
		troubles[eid(fixtures.ConnectionInitechPausedRefusedStoreID)])
}

// The Data sources page counts the stores that ask for a Member: the two held ones and the one that needs
// attention (the statuses above), never a paused one.
func TestSiteDataSourcesListCountsTheStoresThatAskForAMember(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(withShopifyApp))
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteDataSourcesListParams{WorkspaceID: eid(fixtures.InitechID)}

	sources, err := olga.SiteDataSourcesList(t.Context(), params)

	require.NoError(t, err)
	attention := lo.SliceToMap(sources, func(s siteapi.SiteDataSourceSummary) (string, int32) { return s.ProviderID, s.AttentionCount })
	assert.Equal(t, int32(3), attention["shopify"])
}
