package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestSiteCustomerImportPreservesSuppressionAndUsesSavedFields(t *testing.T) {
	for _, provider := range []string{shopify.ID, "examplecommerce"} {
		t.Run(provider, func(t *testing.T) {
			var reads atomic.Int32
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(remoteStore{id: provider, Adapter: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, shopifyFixtureShop, req.URL.Host)
				response := httptest.NewRecorder()
				if req.URL.Path == "/admin/oauth/access_token" {
					_, writeErr := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_customers,read_orders"}`)
					assert.NoError(t, writeErr)
					return response.Result(), nil
				}
				assert.Equal(t, "/admin/api/2026-10/graphql.json", req.URL.Path)
				assert.Equal(t, "fixture-access", req.Header.Get("X-Shopify-Access-Token"))
				firstName, loyalty := "Ada", "gold"
				read := reads.Add(1)
				if read > 2 {
					firstName, loyalty = "Augusta", "platinum"
				}
				var newProperty string
				if read > 3 {
					newProperty = `,{"namespace":"custom","key":"region","value":"europe","type":"single_line_text_field"}`
				}
				_, _ = fmt.Fprintf(response,
					`{"data":{"customers":{"nodes":[{"id":"gid://shopify/Customer/42","firstName":%q,"defaultEmailAddress":{"emailAddress":%q},"metafields":{"nodes":[{"namespace":"custom","key":"loyalty","value":%q,"type":"single_line_text_field"}%s,{"namespace":"custom","key":"refresh_token","value":"fixture-never-import","type":"single_line_text_field"}]}}]}}}`,
					firstName, fixtures.ContactBouncedEmail, loyalty, newProperty)
				return response.Result(), nil
			})})}))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(integrationstest.Remote(t, registry)), testhelper.WithConfig(func(cfg *config.Config) {
				cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
			}))
			ctx := t.Context()
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
			globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
			bounced := testhelper.EID[siteapi.EntityId](fixtures.ContactBouncedID)

			start, err := owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderId: provider, Name: "Customer store", Account: shopifyFixtureShop,
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceId: acme})
			require.NoError(t, err)
			redirect, err := url.Parse(start.AuthorizationUrl)
			require.NoError(t, err)
			// test writes: this store obtains its own OAuth credentials and saves the customer import's mode and field selection.
			account, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: shopifyCallback(t, shopifyFixtureShop, redirect.Query().Get("state")),
			}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: acme})
			require.NoError(t, err)

			pageInput := &siteapi.CustomerImportPageInput{}
			_, err = other.SiteConnectionsCreateCustomerImportPreview(ctx, pageInput, siteapi.SiteConnectionsCreateCustomerImportPreviewParams{WorkspaceId: globex, ConnectionId: account.ID})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			assert.Zero(t, reads.Load())

			previewParams := siteapi.SiteConnectionsCreateCustomerImportPreviewParams{WorkspaceId: acme, ConnectionId: account.ID}
			preview, err := owner.SiteConnectionsCreateCustomerImportPreview(ctx, pageInput, previewParams)
			require.NoError(t, err)
			assert.Equal(t, siteapi.CustomerImportModeDisabled, preview.Settings.Mode)
			assert.Contains(t, preview.Fields, siteapi.CustomerImportField{Key: provider + ".custom.loyalty", Example: "gold"})
			assert.NotContains(t, fmt.Sprint(preview.Fields), "fixture-never-import")

			runParams := siteapi.SiteConnectionsRunCustomerImportParams{WorkspaceId: acme, ConnectionId: account.ID}
			_, err = owner.SiteConnectionsRunCustomerImport(ctx, pageInput, runParams)
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			settings := &siteapi.SetCustomerImportInput{
				Mode: siteapi.CustomerImportModeManual, Fields: []string{"email", "firstName", provider + ".custom.loyalty"},
			}
			setParams := siteapi.SiteConnectionsUpdateCustomerImportParams{WorkspaceId: acme, ConnectionId: account.ID}
			saved, err := owner.SiteConnectionsUpdateCustomerImport(ctx, settings, setParams)
			require.NoError(t, err)
			assert.Equal(t, settings.Mode, saved.Mode)
			assert.ElementsMatch(t, settings.Fields, saved.Fields)
			read, err := owner.SiteConnectionsGetCustomerImport(ctx, siteapi.SiteConnectionsGetCustomerImportParams(setParams))
			require.NoError(t, err)
			assert.Equal(t, saved, read)
			lastSync := func() siteapi.NilTimestamp {
				t.Helper()
				rows, err := owner.SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceId: acme})
				require.NoError(t, err)
				for _, row := range rows {
					if row.ProviderId != account.ProviderId {
						continue
					}
					for _, store := range row.StoreActivity {
						if store.ConnectionId == account.ID {
							return store.LastActivityAt
						}
					}
				}
				t.Fatal("store missing from Data sources")
				return siteapi.NilTimestamp{}
			}
			assert.True(t, lastSync().Null, "previewing store customers is not a synchronization")

			page, err := owner.SiteConnectionsRunCustomerImport(ctx, pageInput, runParams)
			require.NoError(t, err)
			assert.False(t, lastSync().Null)
			assert.Equal(t, &siteapi.CustomerImportPage{Updated: 1}, page)

			contactParams := siteapi.SiteContactsGetParams{WorkspaceId: acme, ContactId: bounced}
			first, err := owner.SiteContactsGet(ctx, contactParams)
			require.NoError(t, err)
			assert.Equal(t, "Ada", first.FirstName)
			assert.JSONEq(t, `"gold"`, string(first.CustomFields.Value[provider+".custom.loyalty"]))
			assert.NotContains(t, first.CustomFields.Value, provider+".custom.region")

			preview, err = owner.SiteConnectionsCreateCustomerImportPreview(ctx, pageInput, previewParams)
			require.NoError(t, err)
			assert.Equal(t, settings.Mode, preview.Settings.Mode)
			assert.ElementsMatch(t, settings.Fields, preview.Settings.Fields)
			_, err = owner.SiteConnectionsUpdateCustomerImport(ctx, &siteapi.SetCustomerImportInput{
				Mode: siteapi.CustomerImportModeAll, Fields: []string{},
			}, setParams)
			require.NoError(t, err)
			page, err = owner.SiteConnectionsRunCustomerImport(ctx, pageInput, runParams)
			require.NoError(t, err)
			assert.Equal(t, &siteapi.CustomerImportPage{Updated: 1}, page)

			updated, err := owner.SiteContactsGet(ctx, contactParams)
			require.NoError(t, err)
			assert.Equal(t, "Augusta", updated.FirstName)
			assert.JSONEq(t, `"platinum"`, string(updated.CustomFields.Value[provider+".custom.loyalty"]))
			assert.JSONEq(t, `"europe"`, string(updated.CustomFields.Value[provider+".custom.region"]))

			email := siteChannelOf(t, owner, siteapi.SiteContactConsentsGetParams{WorkspaceId: acme, ContactId: bounced}, siteapi.ChannelStateChannelEmail)
			assert.Equal(t, siteapi.ChannelStateSuppressed, email.State)
		})
	}
}
