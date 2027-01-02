package site_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/provideroauthattempt"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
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

const commerceProviderID = "example-commerce"

// The stores of the Workspace Tradepost, and one nobody has authorized.
const (
	tradepostShop        = "tradepost.myshopify.com"
	tradepostRevokedShop = "tradepost-revoked.myshopify.com"
	unauthorizedShop     = "tradepost-new.myshopify.com"
)

// commerce is an Instance whose one Provider authorizes a store with settings of its own.
type commerce struct {
	env   *testhelper.TestEnv
	store *storeOAuthFixture

	mu    sync.Mutex
	hosts []string
}

// shopsAsked are the shops the Provider's requests went to.
func (c *commerce) shopsAsked() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return lo.Uniq(c.hosts)
}

func newCommerce(t *testing.T, mode string) *commerce {
	t.Helper()
	c := &commerce{store: &storeOAuthFixture{}}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(settingsStore{remoteStore{id: commerceProviderID, shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		c.mu.Lock()
		c.hosts = append(c.hosts, req.URL.Host)
		c.mu.Unlock()
		// The store's script knows one shop, and each account here is of a shop of its own.
		scripted := req.Clone(req.Context())
		scripted.URL.Host = shopifyFixtureShop
		return c.store.reply(t, scripted)
	})})}}.Provider()))
	c.env = testhelper.Setup(t, testhelper.Committed(),
		testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(commerceProviderID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	return c
}

// storeSettings are what the form asks of the shop.
func storeSettings(shop string) siteapi.ConnectionAuthorizationInput {
	return testhelper.SiteAccess(map[string]string{"shop": shop, "zone": "example-zone"}, map[string]string{"accessKey": "example-access-key"})
}

func TestSiteConnectionsCreateOAuthAttempt(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			c := newCommerce(t, mode)
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.TradepostID)}
			form := fakeNewOAuthForm(gofakeit.New(1), commerceProviderID, storeSettings(unauthorizedShop))

			start, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

			require.NoError(t, err)
			assert.NotContains(t, start.AuthorizationURL, shopifyFixtureSecret)
			assert.NotContains(t, start.AuthorizationURL, "example-access-key")
			authorization, err := url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			assert.Equal(t, unauthorizedShop, authorization.Host)
			assert.Equal(t, "fixture-app", authorization.Query().Get("client_id"))
			// The frontend reads where the authorization was started from in it (src/utils/oauthOrigin.ts).
			assert.Regexp(t, `^3203000\.0\.[A-Z2-7]+\.example-commerce$`, authorization.Query().Get("state"))
			assert.True(t, strings.HasSuffix(authorization.Query().Get("redirect_uri"), "/oauth/provider"))
			hash := credentials.HashSecret(authorization.Query().Get("state"))
			stored := c.env.Unscoped.ProviderOAuthAttempt.Query().Where(provideroauthattempt.StateHash(hash)).OnlyX(t.Context())
			assert.Equal(t, int64(fixtures.TradepostID), stored.WorkspaceID)
			assert.Equal(t, testhelper.ID(fixtures.TradepostOwnerID), stored.ActorID)
		})
	}
}

// An account authorized again keeps what of its settings is left out, and a secret left blank.
func TestSiteConnectionsCreateOAuthAttemptOfAConnectedAccount(t *testing.T) {
	for name, settings := range map[string]siteapi.OptConnectionAuthorizationInput{
		"with nothing typed":    {},
		"with the secret blank": siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"accessKey": ""})),
	} {
		t.Run(name, func(t *testing.T) {
			c := newCommerce(t, "embedded")
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.TradepostID)}
			form := &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: commerceProviderID, ConnectionID: siteapi.NewOptEntityID(eid(fixtures.ConnectionTradepostID)), Authorization: settings,
			}

			start, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

			require.NoError(t, err)
			authorization, err := url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			assert.Equal(t, tradepostShop, authorization.Host)
			assert.Regexp(t, `^3203000\.3203001\.[A-Z2-7]+\.example-commerce$`, authorization.Query().Get("state"))
			hash := credentials.HashSecret(authorization.Query().Get("state"))
			stored := c.env.Unscoped.ProviderOAuthAttempt.Query().Where(provideroauthattempt.StateHash(hash)).OnlyX(t.Context())
			assert.Equal(t, int64(fixtures.TradepostID), stored.WorkspaceID)
			assert.Equal(t, testhelper.ID(fixtures.TradepostOwnerID), stored.ActorID)
		})
	}
}

func TestSiteConnectionsCreateOAuthAttemptRefusesAnotherStoreForTheAccount(t *testing.T) {
	c := newCommerce(t, "embedded")
	owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.TradepostID)}
	form := fakeNewOAuthForm(gofakeit.New(1), commerceProviderID, testhelper.SiteAccess(map[string]string{"shop": "different.myshopify.com"}, nil))
	form.ConnectionID = siteapi.NewOptEntityID(eid(fixtures.ConnectionTradepostID))

	_, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteConnectionsOAuthCompletionConnectsTheStore(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			c := newCommerce(t, mode)
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TradepostID)}
			form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, unauthorizedShop, "tradepost-new-state")}

			account, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, commerceProviderID, account.ProviderID)
			assert.Equal(t, siteapi.Name("Store account"), account.Name)
			assert.True(t, account.CanCheck)
			assert.Equal(t, int32(1), c.store.exchanges.Load())
			asked := c.shopsAsked()
			assert.Equal(t, []string{unauthorizedShop}, asked)
			stored := c.env.Unscoped.Connection.GetX(t.Context(), testhelper.Key(account.ID))
			assert.Equal(t, int64(fixtures.TradepostID), stored.WorkspaceID)
			assert.Equal(t, "Store account", stored.Name)
			assert.NotEmpty(t, stored.AuthorizationEncrypted)
		})
	}
}

// An attempt is of the Workspace that started it.
func TestSiteConnectionsOAuthCompletionRefusesAnotherWorkspacesAttempt(t *testing.T) {
	c := newCommerce(t, "embedded")
	jane := c.env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, unauthorizedShop, "tradepost-new-state")}

	_, err := jane.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Zero(t, c.store.exchanges.Load())
}

// A callback completes its attempt once.
func TestSiteConnectionsOAuthCompletionRefusesAUsedCallback(t *testing.T) {
	c := newCommerce(t, "embedded")
	callback := testhelper.ShopifyCallback(t, unauthorizedShop, "tradepost-new-state")
	ofOwner := c.env.Bus.Act(scoped.New(c.env.DB, fixtures.TradepostID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.TradepostOwnerID)})
	// test writes: a sequence under test, the first use of the callback that comes twice.
	_, err := testhelper.Module[*connections.Module](c.env).CompleteOAuth(t.Context(), ofOwner, callback)
	require.NoError(t, err)
	owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TradepostID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: callback}

	_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, int32(1), c.store.exchanges.Load())
	asked := c.shopsAsked()
	assert.Equal(t, []string{unauthorizedShop}, asked)
}

func TestSiteConnectionsOAuthCompletionRefusesTheCallbackOfAnotherStore(t *testing.T) {
	c := newCommerce(t, "embedded")
	owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TradepostID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, "different.myshopify.com", "tradepost-again-state")}

	_, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Zero(t, c.store.exchanges.Load())
}

func TestSiteConnectionsOAuthCompletionAuthorizesARevokedAccountAgain(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			c := newCommerce(t, mode)
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TradepostID)}
			form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, tradepostRevokedShop, "tradepost-revoked-state")}

			authorized, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, eid(fixtures.ConnectionTradepostRevokedID), authorized.ID)
			assert.Equal(t, int32(1), c.store.exchanges.Load())
			asked := c.shopsAsked()
			assert.Equal(t, []string{tradepostRevokedShop}, asked)
			stored := c.env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionTradepostRevokedID)
			assert.NotEmpty(t, stored.AuthorizationEncrypted)
		})
	}
}

// Whether another Workspace has the store is answered to a callback the store signed, and to no other: an
// unverified one is refused in the same words for a store that is taken and for one that is free (ADR 0387).
func TestSiteConnectionsOAuthCompletionTellsNothingToAnUnverifiedCallback(t *testing.T) {
	for store, attempt := range map[string]struct{ shop, state string }{
		"a taken store": {tradepostShop, "harbor-taken-state"}, "a free store": {"free-store.myshopify.com", "harbor-free-state"},
	} {
		for name, signature := range map[string]string{"unsigned": "", "wrongly signed": strings.Repeat("0", 64)} {
			t.Run(name+", "+store, func(t *testing.T) {
				c := newCommerce(t, "embedded")
				callback, err := url.ParseQuery(testhelper.ShopifyCallback(t, attempt.shop, attempt.state))
				require.NoError(t, err)
				callback.Set("hmac", signature)
				owner := c.env.SiteActor(t, fixtures.HarborOwnerEmail)
				params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.HarborID)}
				form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: callback.Encode()}

				_, err = owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

				message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
				assert.Equal(t, i18n.T(i18n.ErrorsConnectionOauthCallback, nil), message)
				assert.Zero(t, c.store.exchanges.Load())
			})
		}
	}
}

func TestSiteConnectionsOAuthCompletionSaysToAVerifiedCallbackThatTheStoreIsTaken(t *testing.T) {
	c := newCommerce(t, "embedded")
	owner := c.env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.HarborID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, tradepostShop, "harbor-taken-state")}

	_, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Zero(t, c.store.exchanges.Load())
	assert.Zero(t, c.store.revocations.Load())
}

// The body is read as it is sent, so that a token in a field no client knows would show.
func TestSiteConnectionsGetShowsTheAuthorizationAndNoToken(t *testing.T) {
	for name, tc := range map[string]struct {
		account int64
		want    string
	}{
		"authorized": {fixtures.ConnectionTradepostID, `{"account":"tradepost.myshopify.com","hasAuthorization":true,"grantedScopes":["read_customers"]}`},
		"with an access token that ended": {
			fixtures.ConnectionTradepostExpiredID, `{"account":"tradepost-expired.myshopify.com","hasAuthorization":true,"grantedScopes":["read_customers"]}`,
		},
		"given back": {fixtures.ConnectionTradepostRevokedID, `{"account":"tradepost-revoked.myshopify.com","hasAuthorization":false,"grantedScopes":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCommerce(t, "embedded")
			capture := &bodyCapture{}
			owner := c.env.SiteActorVia(t, fixtures.TradepostOwnerEmail, capture.options()...)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(tc.account)}

			_, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			body := capture.bodies[0]
			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal([]byte(body), &fields))
			assert.JSONEq(t, tc.want, string(fields["oauthMetadata"]))
			for _, secret := range []string{"fixture-access", "fixture-refresh", "example-access-key", shopifyFixtureSecret} {
				assert.NotContains(t, body, secret)
			}
		})
	}
}

func TestSiteConnectionsCheckReportsWhatTheStoreGranted(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			c := newCommerce(t, mode)
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Empty(t, report.Features)
			assertShopifyResourceAccess(t, report)
			asked := c.shopsAsked()
			assert.Equal(t, []string{tradepostShop}, asked)
		})
	}
}

// The check of an expired authorization refreshes it, and says why it could not.
func TestSiteConnectionsCheckOfAnExpiredAuthorization(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		for name, tc := range map[string]struct {
			status    int32
			access    siteapi.ConnectionCheckState
			issue     siteapi.OptConnectionCheckIssue
			refreshes int32
		}{
			"refreshed": {
				0, siteapi.ConnectionCheckStateAvailable,
				// The store granted its customers and not its orders.
				siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied), 1,
			},
			"the store does not answer": {
				http.StatusServiceUnavailable, siteapi.ConnectionCheckStateUnknown,
				siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueTemporarilyUnavailable), 0,
			},
			"the store refuses": {
				http.StatusUnauthorized, siteapi.ConnectionCheckStateUnavailable,
				siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), 0,
			},
		} {
			t.Run(mode+" "+name, func(t *testing.T) {
				c := newCommerce(t, mode)
				c.store.refreshStatus.Store(tc.status)
				owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
				params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostExpiredID)}

				report, err := owner.SiteConnectionsCheck(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, tc.access, report.Access)
				assert.Equal(t, tc.issue, report.Issue)
				assert.Equal(t, tc.refreshes, c.store.refreshes.Load())
				asked := c.shopsAsked()
				assert.Equal(t, []string{"tradepost-expired.myshopify.com"}, asked)
			})
		}
	}
}

func TestSiteConnectionsCheckOfARevokedAuthorization(t *testing.T) {
	c := newCommerce(t, "embedded")
	owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostRevokedID)}

	report, err := owner.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)
}

func TestSiteConnectionsDeleteAuthorization(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			c := newCommerce(t, mode)
			owner := c.env.SiteActor(t, fixtures.TradepostOwnerEmail)
			params := siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostExpiredID)}

			err := owner.SiteConnectionsDeleteAuthorization(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), c.store.revocations.Load())
			asked := c.shopsAsked()
			assert.Equal(t, []string{"tradepost-expired.myshopify.com"}, asked)
			row := c.env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionTradepostExpiredID)
			assert.Empty(t, row.AuthorizationEncrypted)
		})
	}
}

type storeOAuthFixture struct {
	exchanges, refreshes, revocations atomic.Int32
	refreshStatus                     atomic.Int32

	mu        sync.Mutex
	refreshed []string
}

// refreshedWith are the refresh tokens the store renewed a grant for, in the order they came.
func (f *storeOAuthFixture) refreshedWith() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.refreshed)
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
			f.mu.Lock()
			f.refreshed = append(f.refreshed, req.PostForm.Get("refresh_token"))
			f.mu.Unlock()
			token = "fixture-renewed-access"
		} else {
			f.exchanges.Add(1)
			assert.Equal(t, "fixture-code", req.PostForm.Get("code"))
			assert.Equal(t, "1", req.PostForm.Get("expiring"))
		}
		granted := map[string]any{
			"access_token": token, "refresh_token": "fixture-refresh", "expires_in": 3600, "refresh_token_expires_in": 7200, "scope": "read_customers",
		}
		if err := json.NewEncoder(response).Encode(granted); err != nil {
			return nil, err
		}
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
