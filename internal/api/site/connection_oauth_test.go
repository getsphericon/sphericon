package site_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const (
	shopifyFixtureShop   = testhelper.ShopifyShop
	shopifyFixtureSecret = testhelper.ShopifyAppSecret
)

type settingsStore struct{ remoteStore }

func (store settingsStore) Provider() providerexec.Provider {
	provider := store.remoteStore.Provider()
	provider.Manifest = store.Manifest()
	provider.OAuth, provider.Connection = store, store
	return provider
}

func (store settingsStore) Manifest() *v1.ProviderManifest {
	manifest := store.remoteStore.Manifest()
	manifest.AccountSchemaJson = `{"type":"object","additionalProperties":false,"required":["shop","zone","accessKey"],"x-identity":["shop"],"properties":{"shop":{"type":"string","minLength":1},"zone":{"type":"string","minLength":1},"accessKey":{"type":"string","writeOnly":true,"minLength":1}}}`
	return manifest
}

func (store settingsStore) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if !hasOAuthFixtureSettings(req.GetAccount().GetOauthClient().GetSettings()) {
		return &v1.OAuthResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}, nil
	}
	return store.shopify.OAuth.OAuth(ctx, req)
}

func (store settingsStore) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if !hasOAuthFixtureSettings(req.GetAccount().GetOauth().GetSettings()) {
		return &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}, nil
	}
	return store.shopify.Connection.CheckConnection(ctx, req)
}

func hasOAuthFixtureSettings(settings map[string]string) bool {
	return settings["zone"] == "example-zone" && settings["accessKey"] == "example-access-key"
}

func TestSiteConnectionShopifyOAuthLifecycle(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			const provider = "example-commerce"
			clock := testhelper.NewClock(time.Now())
			fixture := &storeOAuthFixture{}
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(settingsStore{remoteStore{id: provider, shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
				return fixture.reply(t, req)
			})})}}.Provider()))
			env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now),
				testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)),
				testhelper.WithConfig(func(cfg *config.Config) {
					cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
				}))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
			ctx := t.Context()

			settings := siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"zone": "example-zone", "accessKey": "example-access-key"})
			accountSettings := siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{
				"shop": shopifyFixtureShop, "zone": "example-zone", "accessKey": "example-access-key",
			})
			start, err := owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: provider, Name: "Store account", Authorization: accountSettings,
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme})
			require.NoError(t, err)
			authorization, err := url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			assert.Equal(t, shopifyFixtureShop, authorization.Host)
			assert.Equal(t, "fixture-app", authorization.Query().Get("client_id"))
			// The frontend reads where the authorization was started from in it (src/utils/oauthOrigin.ts).
			assert.Regexp(t, `^1\.0\.[A-Z2-7]+\.example-commerce$`, authorization.Query().Get("state"))
			assert.True(t, strings.HasSuffix(authorization.Query().Get("redirect_uri"), "/oauth/provider"))
			assert.NotContains(t, start.AuthorizationURL, shopifyFixtureSecret)
			assert.NotContains(t, start.AuthorizationURL, "example-access-key")

			input := &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: testhelper.ShopifyCallback(t, shopifyFixtureShop, authorization.Query().Get("state")),
			}
			_, err = other.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: globex})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.Zero(t, fixture.exchanges.Load())

			// test writes: this store obtains its own OAuth credentials from the provider fixture.
			row, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme})
			require.NoError(t, err)
			require.Equal(t, provider, row.ProviderID)
			assert.True(t, row.CanCheck)
			_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.EqualValues(t, 1, fixture.exchanges.Load())

			_, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: provider, Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"shop": "different.myshopify.com"}), ConnectionID: siteapi.NewOptEntityID(row.ID),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme})
			testhelper.SiteRefusal(t, err, http.StatusConflict)

			start, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: provider, ConnectionID: siteapi.NewOptEntityID(row.ID),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme})
			require.NoError(t, err)
			authorization, err = url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			assert.Regexp(t, `^1\.`+string(row.ID)+`\.[A-Z2-7]+\.example-commerce$`, authorization.Query().Get("state"))
			_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: testhelper.ShopifyCallback(t, "different.myshopify.com", authorization.Query().Get("state")),
			}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.EqualValues(t, 1, fixture.exchanges.Load())

			catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme})
			require.NoError(t, err)
			require.Contains(t, providerCatalogIDs(catalog), provider)
			catalogJSON, err := json.Marshal(catalog)
			require.NoError(t, err)
			for _, secret := range []string{authorization.Query().Get("state"), "fixture-code", "fixture-access", "fixture-refresh", shopifyFixtureSecret} {
				assert.NotContains(t, string(catalogJSON), secret)
			}

			readParams := siteapi.SiteConnectionsGetParams{WorkspaceID: acme, ConnectionID: row.ID}
			assertShopifyOAuthMetadata(t, env, readParams)

			_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: globex, ConnectionID: row.ID})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)

			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: acme, ConnectionID: row.ID}
			report, err := owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			require.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Empty(t, report.Features)
			assertShopifyResourceAccess(t, report)

			clock.Advance(time.Hour)
			fixture.refreshStatus.Store(http.StatusServiceUnavailable)
			report, err = owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateUnknown, report.Access)
			assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueTemporarilyUnavailable), report.Issue)
			assertShopifyOAuthMetadata(t, env, readParams)

			fixture.refreshStatus.Store(0)
			var workers sync.WaitGroup
			for range 2 {
				workers.Go(func() {
					report, err := owner.SiteConnectionsCheck(ctx, params)
					if assert.NoError(t, err) {
						assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
					}
				})
			}
			workers.Wait()
			require.EqualValues(t, 1, fixture.refreshes.Load())

			err = owner.SiteConnectionsDeleteAuthorization(ctx, siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: acme, ConnectionID: row.ID})
			require.NoError(t, err)
			require.EqualValues(t, 1, fixture.revocations.Load())
			report, err = owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)

			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			read, err := member.SiteConnectionsGet(ctx, readParams)
			require.NoError(t, err)
			metadata, present := read.OAuthMetadata.Get()
			require.True(t, present)
			assert.Equal(t, shopifyFixtureShop, metadata.Account)
			assert.False(t, metadata.HasAuthorization)
			assert.Empty(t, metadata.GrantedScopes)

			start, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: provider, ConnectionID: siteapi.NewOptEntityID(row.ID), Authorization: settings,
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme})
			require.NoError(t, err)
			authorization, err = url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			reauthorized, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: testhelper.ShopifyCallback(t, shopifyFixtureShop, authorization.Query().Get("state")),
			}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme})
			require.NoError(t, err)
			assert.Equal(t, row.ID, reauthorized.ID)
			require.EqualValues(t, 2, fixture.exchanges.Load())

			clock.Advance(time.Hour)
			fixture.refreshStatus.Store(http.StatusUnauthorized)
			report, err = owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateUnavailable, report.Access)
			assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)
		})
	}
}

func TestSiteConnectionOAuthSaysAStoreIsTakenOnlyToAVerifiedCallback(t *testing.T) {
	fixture := &storeOAuthFixture{}
	desk := newGrantDesk(t, fixture.reply)
	desk.connect()
	other := desk.env.SiteActor(t, fixtures.OwnerJaneEmail)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	ctx := t.Context()

	// complete starts an authorization of shop in the other Workspace and completes it with the
	// callback made of its state.
	complete := func(shop string, callback func(state string) string) error {
		t.Helper()
		// test writes: the authorization of a store is the operation under test.
		start, err := other.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
			ProviderID: "shopify", Name: "Second store", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"shop": shop}),
		}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: globex})
		require.NoError(t, err)
		target, err := url.Parse(start.AuthorizationURL)
		require.NoError(t, err)
		// test writes: the completion is the operation under test.
		_, err = other.SiteConnectionsCreateOAuthAttemptCompletion(ctx,
			&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: callback(target.Query().Get("state"))},
			siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: globex})
		return err
	}
	signature := func(shop, hmacValue string) func(string) string {
		return func(state string) string {
			query, err := url.ParseQuery(testhelper.ShopifyCallback(t, shop, state))
			require.NoError(t, err)
			query.Del("hmac")
			if hmacValue != "" {
				query.Set("hmac", hmacValue)
			}
			return query.Encode()
		}
	}

	const freeShop = "free-store.myshopify.com"
	for name, hmacValue := range map[string]string{"unsigned": "", "wrongly signed": strings.Repeat("0", 64)} {
		taken := testhelper.SiteRefusal(t, complete(shopifyFixtureShop, signature(shopifyFixtureShop, hmacValue)), http.StatusBadRequest, name)
		free := testhelper.SiteRefusal(t, complete(freeShop, signature(freeShop, hmacValue)), http.StatusBadRequest, name)
		assert.Equal(t, testhelper.SiteMessage(free), testhelper.SiteMessage(taken), name)
	}

	testhelper.SiteRefusal(t, complete(shopifyFixtureShop, func(state string) string {
		return testhelper.ShopifyCallback(t, shopifyFixtureShop, state)
	}), http.StatusConflict)
	require.EqualValues(t, 1, fixture.exchanges.Load())
	require.Zero(t, fixture.revocations.Load())

	desk.requireAvailable()
	desk.clock.Advance(time.Hour)
	desk.requireAvailable()
	require.EqualValues(t, 1, fixture.refreshes.Load())
}

type storeOAuthFixture struct {
	exchanges, refreshes, revocations atomic.Int32
	refreshStatus                     atomic.Int32
}

func (f *storeOAuthFixture) reply(t *testing.T, req *http.Request) (*http.Response, error) {
	t.Helper()
	assert.Equal(t, shopifyFixtureShop, req.URL.Host)
	response := httptest.NewRecorder()
	switch req.URL.Path {
	case "/admin/oauth/access_token":
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		assert.Equal(t, shopifyFixtureSecret, req.PostForm.Get("client_secret"))
		token := "fixture-access"
		if req.PostForm.Get("grant_type") == "refresh_token" {
			assert.Equal(t, "fixture-refresh", req.PostForm.Get("refresh_token"))
			if status := f.refreshStatus.Load(); status != 0 {
				response.WriteHeader(int(status))
				break
			}
			f.refreshes.Add(1)
			token = "fixture-renewed-access"
		} else {
			f.exchanges.Add(1)
			assert.Equal(t, "fixture-code", req.PostForm.Get("code"))
			assert.Equal(t, "1", req.PostForm.Get("expiring"))
		}
		_, _ = fmt.Fprintf(response,
			`{"access_token":%q,"refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_customers"}`, token)
	case "/admin/api/2026-10/graphql.json":
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(body), "appUninstall") {
			f.revocations.Add(1)
			assert.Equal(t, "fixture-renewed-access", req.Header.Get("X-Shopify-Access-Token"))
			_, writeErr := response.WriteString(`{"data":{"appUninstall":{"userErrors":[]}}}`)
			if writeErr != nil {
				return nil, writeErr
			}
		} else {
			if f.refreshes.Load() > 0 {
				assert.Equal(t, "fixture-renewed-access", req.Header.Get("X-Shopify-Access-Token"))
			}
			_, writeErr := response.WriteString(`{"data":{"currentAppInstallation":{"accessScopes":[{"handle":"read_customers"}]}}}`)
			if writeErr != nil {
				return nil, writeErr
			}
		}
	default:
		t.Errorf("unexpected provider request %v", req.URL)
		response.WriteHeader(http.StatusNotFound)
	}
	return response.Result(), nil
}

func assertShopifyOAuthMetadata(t *testing.T, env *testhelper.TestEnv, params siteapi.SiteConnectionsGetParams) {
	t.Helper()

	capture := &bodyCapture{}
	member := env.SiteActorVia(t, fixtures.MemberMaryEmail, capture.options()...)
	_, err := member.SiteConnectionsGet(t.Context(), params)
	require.NoError(t, err)
	require.Equal(t, []string{"/ui/workspaces/" + string(params.WorkspaceID) + "/connections/" + string(params.ConnectionID)}, capture.paths)
	body := capture.bodies[0]
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(body), &fields))
	assert.JSONEq(t, `{"account":"fixture-store.myshopify.com","hasAuthorization":true,"grantedScopes":["read_customers"]}`,
		string(fields["oauthMetadata"]))
	assert.NotContains(t, body, "fixture-access")
	assert.NotContains(t, body, "fixture-refresh")
	assert.NotContains(t, body, shopifyFixtureSecret)
}

func assertShopifyResourceAccess(t *testing.T, report *siteapi.ConnectionCheck) {
	t.Helper()

	orders := siteapi.ConnectionResourceAccess{
		ID: "orders", Availability: siteapi.ConnectionCheckStateUnavailable,
		Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied),
	}
	assert.Equal(t, []siteapi.ConnectionResourceAccess{orders}, report.SubscriptionTopics)
	assert.ElementsMatch(t, []siteapi.ConnectionResourceAccess{
		{ID: "customers", Availability: siteapi.ConnectionCheckStateAvailable}, orders,
	}, report.ImportStreams)
	assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{Permission: "read_customers", Availability: "available"})
	assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{Permission: "read_orders", Availability: "unavailable"})
}
