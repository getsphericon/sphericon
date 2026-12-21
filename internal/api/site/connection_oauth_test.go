package site_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	ht "github.com/ogen-go/ogen/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const (
	shopifyFixtureShop   = "fixture-store.myshopify.com"
	shopifyFixtureSecret = "fixture-app-secret"
)

func TestSiteConnectionShopifyOAuthLifecycle(t *testing.T) {
	for _, provider := range []string{shopify.ID, "example-commerce"} {
		t.Run(provider, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			fixture := &storeOAuthFixture{}
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(remoteStore{id: provider, Adapter: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
				return fixture.reply(t, req)
			})})}))
			env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithProviderExecutor(integrationstest.Remote(t, registry)),
				testhelper.WithConfig(func(cfg *config.Config) {
					cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
				}))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
			globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
			ctx := t.Context()

			start, err := owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderId: provider, Name: "Store account", Account: shopifyFixtureShop,
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceId: acme})
			require.NoError(t, err)
			authorization, err := url.Parse(start.AuthorizationUrl)
			require.NoError(t, err)
			assert.Equal(t, shopifyFixtureShop, authorization.Host)
			assert.Equal(t, "fixture-app", authorization.Query().Get("client_id"))
			assert.NotEmpty(t, authorization.Query().Get("state"))
			assert.True(t, strings.HasSuffix(authorization.Query().Get("redirect_uri"), "/oauth/provider"))
			assert.NotContains(t, start.AuthorizationUrl, shopifyFixtureSecret)

			input := &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: shopifyCallback(t, shopifyFixtureShop, authorization.Query().Get("state")),
			}
			_, err = other.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: globex})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.Zero(t, fixture.exchanges.Load())

			// test writes: this store obtains its own OAuth credentials from the provider fixture.
			row, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: acme})
			require.NoError(t, err)
			require.Equal(t, provider, row.ProviderId)
			_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: acme})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.EqualValues(t, 1, fixture.exchanges.Load())

			_, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderId: provider, Account: "different.myshopify.com", ConnectionId: siteapi.NewOptEntityId(row.ID),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceId: acme})
			testhelper.SiteRefusal(t, err, http.StatusConflict)

			start, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderId: provider, ConnectionId: siteapi.NewOptEntityId(row.ID),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceId: acme})
			require.NoError(t, err)
			authorization, err = url.Parse(start.AuthorizationUrl)
			require.NoError(t, err)
			_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: shopifyCallback(t, "different.myshopify.com", authorization.Query().Get("state")),
			}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: acme})
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			require.EqualValues(t, 1, fixture.exchanges.Load())

			readParams := siteapi.SiteConnectionsGetParams{WorkspaceId: acme, ConnectionId: row.ID}
			assertShopifyOAuthMetadata(t, env, readParams)

			_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: globex, ConnectionId: row.ID})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)

			params := siteapi.SiteConnectionsCheckParams{WorkspaceId: acme, ConnectionId: row.ID}
			report, err := owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			require.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{Permission: "read_customers", Availability: "available"})
			assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{Permission: "read_orders", Availability: "unavailable"})

			clock.Advance(time.Hour)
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

			err = owner.SiteConnectionsDeleteAuthorization(ctx, siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceId: acme, ConnectionId: row.ID})
			require.NoError(t, err)
			require.EqualValues(t, 1, fixture.revocations.Load())
			report, err = owner.SiteConnectionsCheck(ctx, params)
			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)

			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			read, err := member.SiteConnectionsGet(ctx, readParams)
			require.NoError(t, err)
			metadata, present := read.OauthMetadata.Get()
			require.True(t, present)
			assert.Equal(t, shopifyFixtureShop, metadata.Account)
			assert.False(t, metadata.HasAuthorization)
			assert.Empty(t, metadata.GrantedScopes)

			start, err = owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
				ProviderId: provider, ConnectionId: siteapi.NewOptEntityId(row.ID),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceId: acme})
			require.NoError(t, err)
			authorization, err = url.Parse(start.AuthorizationUrl)
			require.NoError(t, err)
			reauthorized, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
				CallbackQuery: shopifyCallback(t, shopifyFixtureShop, authorization.Query().Get("state")),
			}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceId: acme})
			require.NoError(t, err)
			assert.Equal(t, row.ID, reauthorized.ID)
			require.EqualValues(t, 2, fixture.exchanges.Load())
		})
	}
}

type storeOAuthFixture struct {
	exchanges, refreshes, revocations atomic.Int32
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
			f.refreshes.Add(1)
			assert.Equal(t, "fixture-refresh", req.PostForm.Get("refresh_token"))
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

	var capture *bodyCapture
	member := env.SiteActorVia(t, fixtures.MemberMaryEmail, func(inner ht.Client) ht.Client {
		capture = &bodyCapture{inner: inner}
		return capture
	})
	_, err := member.SiteConnectionsGet(t.Context(), params)
	require.NoError(t, err)
	require.Equal(t, []string{"/site/workspaces/" + string(params.WorkspaceId) + "/connections/" + string(params.ConnectionId)}, capture.paths)
	body := capture.bodies[0]
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(body), &fields))
	assert.JSONEq(t, `{"account":"fixture-store.myshopify.com","hasAuthorization":true,"grantedScopes":["read_customers"]}`,
		string(fields["oauthMetadata"]))
	assert.NotContains(t, body, "fixture-access")
	assert.NotContains(t, body, "fixture-refresh")
	assert.NotContains(t, body, shopifyFixtureSecret)
}

func shopifyCallback(t *testing.T, account, state string) string {
	t.Helper()
	query := url.Values{
		"shop": {account}, "code": {"fixture-code"}, "state": {state}, "timestamp": {"1800000000"},
	}
	mac := hmac.New(sha256.New, []byte(shopifyFixtureSecret))
	_, err := mac.Write([]byte(query.Encode()))
	require.NoError(t, err)
	query.Set("hmac", hex.EncodeToString(mac.Sum(nil)))
	return query.Encode()
}
