package external_test

import (
	"context"
	"testing"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// unfitWarehouse is a database that takes no feed, for the reason of issue and rights.
type unfitWarehouse struct {
	*integrationstest.Warehouse

	issue  *v1.Issue
	rights []string
}

func (w *unfitWarehouse) Provider() integrations.Provider {
	provider := w.Warehouse.Provider()
	provider.Connection = w
	return provider
}

func (w *unfitWarehouse) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	report, err := w.Warehouse.CheckConnection(ctx, req)
	for _, feature := range report.GetFeatures() {
		feature.Availability, feature.Issue, feature.MissingRights = v1.CheckState_CHECK_STATE_UNAVAILABLE, w.issue, w.rights
	}
	return report, err
}

func TestExternalConnectionCheckNamesWhatStandsInTheWayOfAFeed(t *testing.T) {
	unavailable := externalapi.ConnectionFeatureCheck{
		Capability: externalapi.ProviderCapabilityWarehouseFeed, Availability: externalapi.ConnectionCheckStateUnavailable,
	}
	lacking := unavailable
	lacking.Issue, lacking.MissingRights = externalapi.NewOptConnectionCheckIssue(externalapi.ConnectionCheckIssuePermissionDenied), []string{"CREATE VIEW"}
	wrong := unavailable
	wrong.Issue, wrong.Setting = externalapi.NewOptConnectionCheckIssue(externalapi.ConnectionCheckIssueSetupRequired), externalapi.NewOptString("database")

	for name, tc := range map[string]struct {
		issue  *v1.Issue
		rights []string
		want   externalapi.ConnectionFeatureCheck
	}{
		"the rights it lacks": {&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}, []string{"CREATE VIEW"}, lacking},
		"the setting to fix":  {&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: "database"}, nil, wrong},
	} {
		t.Run(name, func(t *testing.T) {
			database := &unfitWarehouse{Warehouse: &integrationstest.Warehouse{}, issue: tc.issue, rights: tc.rights}
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(database.Provider()))
			manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HarborID, apitokens.ScopeIntegrationsWrite))
			params := externalapi.ConnectionsCreateCheckParams{ConnectionID: entityIDString(fixtures.ConnectionHarborWarehouseID)}

			report, err := manager.ConnectionsCreateCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []externalapi.ConnectionFeatureCheck{tc.want}, report.Features)
		})
	}
}
