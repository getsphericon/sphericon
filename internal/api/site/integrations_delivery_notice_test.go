package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// IntegrationRelayworksNoticed's last notice is a row (fixtures/integration_provider_state.yml).
func TestSiteIntegrationsGetShowsTheLastDeliveryNotice(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteIntegrationsGetParams{
		WorkspaceID:   eid(fixtures.RelayworksID),
		IntegrationID: eid(fixtures.IntegrationRelayworksNoticedID),
	}

	integration, err := owner.SiteIntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	shown := time.Time(integration.LastDeliveryNoticeAt.Value)
	assert.True(t, time.Date(2025, 12, 31, 12, 0, 0, 0, time.UTC).Equal(shown), shown)
}
