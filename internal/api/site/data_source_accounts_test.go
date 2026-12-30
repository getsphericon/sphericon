package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteDataSourceAccountUsesDeclaredCredentials(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			source := integrationstest.AccountFeed{}
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(source.Provider()))
			require.NoError(t, registry.Register(integrationstest.AccountFeed{AccountFree: true}.Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			ctx := t.Context()
			catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
			require.NoError(t, err)
			require.Equal(t, []string{"fixture-account-feed", "fixture-manual-feed"}, providerCatalogIDs(catalog))
			entry, manual := catalog[0], catalog[1]
			assert.Empty(t, manual.AccountSchema)
			assert.False(t, manual.CanAuthorizeAccount.Or(false))
			assert.True(t, manual.CanCreateConnection.Or(false))
			require.Equal(t, siteapi.ProviderSetupAccountSchema, entry.Setup)
			require.True(t, entry.CanAuthorizeAccount.Or(false))
			assert.Contains(t, entry.AccountSchema, `"team"`)
			assert.Contains(t, entry.AccountSchema, `"writeOnly":true`)
			assert.NotContains(t, entry.AccountSchema, "fixture-key")

			input := &siteapi.SiteCreateConnectionInput{
				ProviderID: entry.ProviderID, Name: "Support desk",
				Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key"},
			}
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace}
			_, err = owner.SiteConnectionsCreate(ctx, input, params)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			_, err = member.SiteConnectionsCreate(ctx, input, params)
			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			input.Authorization["team"] = "denied"
			_, err = owner.SiteConnectionsCreate(ctx, input, params)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			// test writes: the Connection must use the unfamiliar source's declared account credentials.
			input.Authorization["team"] = "example-team"
			optionPage, err := owner.SiteConnectionsPreviewAccountOptions(ctx, &siteapi.PreviewAccountOptionsInput{
				ProviderID:    input.ProviderID,
				Authorization: input.Authorization,
				Lookup: siteapi.AccountOptionsLookup{
					Field:        "region",
					Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"team": "example-team"}),
				},
			}, siteapi.SiteConnectionsPreviewAccountOptionsParams{WorkspaceID: workspace})
			require.NoError(t, err)
			assert.Equal(t, []siteapi.ConnectionOption{{Value: "north", Label: "North"}}, optionPage.Options)
			input.Authorization["region"] = "unauthorized"
			_, err = owner.SiteConnectionsCreate(ctx, input, params)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			input.Authorization["region"] = "north"
			row, err := owner.SiteConnectionsCreate(ctx, input, params)
			require.NoError(t, err)
			report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: row.ID})
			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, []siteapi.ConnectionResourceAccess{{
				ID: "people", Availability: siteapi.ConnectionCheckStateUnavailable,
				Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied),
			}}, report.ImportStreams)

			updateParams := siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: row.ID}
			replacement := &siteapi.SiteUpdateConnectionInput{
				Name:          row.Name,
				Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"team": "other-team"}),
			}
			_, err = owner.SiteConnectionsUpdate(ctx, replacement, updateParams)
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			replacement.Authorization = siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "fixture-new-key"})
			reauthorized, err := owner.SiteConnectionsUpdate(ctx, replacement, updateParams)
			require.NoError(t, err)
			assert.Equal(t, row.ID, reauthorized.ID)

			unbound, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				ProviderID: manual.ProviderID, Name: "Manual feed", Authorization: siteapi.ConnectionSettings{},
			}, params)
			require.NoError(t, err)
			assert.False(t, unbound.CanChangeAuthorization)
			encoded, err := json.Marshal(row)
			require.NoError(t, err)
			assert.NotContains(t, string(encoded), "fixture-key")
		})
	}
}
