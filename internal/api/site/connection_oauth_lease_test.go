package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// heldGrants is the store adapter that can keep back its answer to a change of an OAuth grant.
type heldGrants struct {
	shopify providerexec.Provider

	held atomic.Pointer[heldAnswer]
	// revocation, when set, is the answer to a revocation instead of the store's.
	revocation atomic.Pointer[v1.OAuthResponse]
	// broken fails every refresh with a text only the Provider knows.
	broken atomic.Bool
}

func (g *heldGrants) Provider() providerexec.Provider {
	provider := g.shopify
	provider.OAuth = g
	return provider
}

// holdNext keeps back the answer to the next exchange, refresh or revocation.
func (g *heldGrants) holdNext() *heldAnswer {
	answer := &heldAnswer{arrived: make(chan struct{}), released: make(chan struct{})}
	g.held.Store(answer)
	return answer
}

func (g *heldGrants) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	// Neither changes a grant.
	if req.GetBegin() != nil || req.GetVerifyCallback() != nil {
		return g.shopify.OAuth.OAuth(ctx, req)
	}
	if req.GetRefresh() != nil && g.broken.Load() {
		return nil, errors.New(providerText)
	}
	response, err := g.revocation.Load(), error(nil)
	if req.GetRevoke() == nil || response == nil {
		response, err = g.shopify.OAuth.OAuth(ctx, req)
	}
	if answer := g.held.Swap(nil); answer != nil {
		close(answer.arrived)
		<-answer.released
	}
	return response, err
}

// grantStore is the example store, which can keep back its answers, over the stores of Tradepost and Tidewater.
type grantStore struct {
	*tideEnv

	store *heldGrants
}

func newGrantStore(t *testing.T, reply func(*testing.T, *http.Request) (*http.Response, error), deprecated bool) *grantStore {
	t.Helper()
	store := &heldGrants{shopify: settingsStore{remoteStore{id: commerceProviderID, shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		// The store's script knows one shop, and each account here is of a shop of its own.
		scripted := req.Clone(req.Context())
		scripted.URL.Host = shopifyFixtureShop
		return reply(t, scripted)
	})})}}.Provider()}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(store.Provider()))
	env := newTideEnv(t, testhelper.Committed(), testhelper.WithProviderExecutor(deprecatedProviders{Executor: registry, deprecated: deprecated}),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{commerceProviderID: {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	return &grantStore{tideEnv: env, store: store}
}

// lease is the change of the grant in flight, "" with none.
func (g *grantStore) lease(t *testing.T, connectionID int64) string {
	t.Helper()
	state, err := g.Unscoped.ConnectionSystemState.Query().Where(connectionsystemstate.ConnectionID(connectionID)).Only(t.Context())
	require.NoError(t, err)
	return state.GrantOperation
}

// whileHeld runs change in the background and during while the store's answer to it is kept back,
// then lets the answer go and returns how the change ended.
func (g *grantStore) whileHeld(t *testing.T, change func() error, during func()) error {
	t.Helper()
	answer := g.store.holdNext()
	done := make(chan error, 1)
	go func() { done <- change() }()
	select {
	case <-answer.arrived:
	case err := <-done:
		require.FailNow(t, "the change ended before the store was asked", "%v", err)
	}
	func() {
		defer close(answer.released)
		during()
	}()
	return <-done
}

var (
	expiredStore   = siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostExpiredID)}
	abandonedStore = keyedAt(fixtures.ConnectionTidewaterAbandonedStoreID)
)

// What the app writes of a grant for itself is no edit of the Connection: a token refresh moves no Revision
// and leaves no Audit entry.
func TestSiteATokenRefreshIsNoEditOfTheConnection(t *testing.T) {
	fixture := &storeOAuthFixture{}
	env := newGrantStore(t, fixture.reply, false)
	owner := env.SiteActor(t, fixtures.TradepostOwnerEmail)
	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTradepostExpiredID)
	require.NoError(t, err)

	report, err := owner.SiteConnectionsCheck(t.Context(), expiredStore)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	sent := fixture.refreshedWith()
	assert.Equal(t, []string{"fixture-refresh"}, sent)
	grant := env.storedGrant(t, fixtures.ConnectionTradepostExpiredID)
	assert.Equal(t, "fixture-renewed-access", grant.AccessToken)
	after, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTradepostExpiredID)
	require.NoError(t, err)
	assert.Equal(t, before.Revision, after.Revision)
	edits := env.AuditEntries(t, fixtures.TradepostID, "connection.update")
	assert.Empty(t, edits)
}

// A Member's new authorization is one.
func TestSiteANewAuthorizationIsAnEditOfTheConnection(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, false)
	owner := env.SiteActor(t, fixtures.TradepostOwnerEmail)
	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTradepostID)
	require.NoError(t, err)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TradepostID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(t, tradepostShop, "tradepost-again-state")}

	authorized, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.ConnectionTradepostID), authorized.ID)
	assert.Equal(t, before.Revision+1, int64(authorized.Revision))
	edits := env.AuditEntries(t, fixtures.TradepostID, "connection.update")
	targets := auditTargetIDs(edits)
	require.Equal(t, []string{string(authorized.ID)}, targets)
	diff, err := json.Marshal(edits[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization_encrypted":"changed"}`, string(diff))
}

// numberedGrants is a store that numbers the tokens it issues.
type numberedGrants struct{ issued atomic.Int32 }

func (g *numberedGrants) reply(t *testing.T, req *http.Request) (*http.Response, error) {
	t.Helper()
	answer := `{"data":{"currentAppInstallation":{"accessScopes":[{"handle":"read_customers"}]}}}`
	if req.URL.Path == "/admin/oauth/access_token" {
		n := g.issued.Add(1)
		answer = testhelper.Document(t, map[string]any{
			"access_token": fmt.Sprintf("access-%d", n), "refresh_token": fmt.Sprintf("refresh-%d", n),
			"expires_in": 3600, "refresh_token_expires_in": 7200, "scope": "read_customers",
		})
	}
	response := httptest.NewRecorder()
	_, err := response.WriteString(answer)
	return response.Result(), err
}

// A release that knows no system state replaces the authorization on the row alone (ADR 0368), so a
// refresh kept beside it serves only the authorization it came from.
func TestSiteARefreshedGrantServesOnlyTheAuthorizationItCameFrom(t *testing.T) {
	fixture := &storeOAuthFixture{}
	env := newGrantStore(t, fixture.reply, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	report, err := owner.SiteConnectionsCheck(t.Context(), keyedAt(fixtures.ConnectionTidewaterOvertakenStoreID))

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	sent := fixture.refreshedWith()
	assert.Equal(t, []string{"fixture-refresh"}, sent, "the token of the other authorization is in force, and is not used")
	grant := env.storedGrant(t, fixtures.ConnectionTidewaterOvertakenStoreID)
	assert.Equal(t, "fixture-renewed-access", grant.AccessToken)
}

// The tokens of a refresh are kept also when nobody waits for them any more: the old ones may be gone.
func TestSiteARefreshOutlivesTheRequestThatNeededIt(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	ctx, leave := context.WithCancel(t.Context())

	err := env.whileHeld(t, func() error { _, err := owner.SiteConnectionsCheck(ctx, abandonedStore); return err }, leave)

	t.Logf("the abandoned check ended with: %v", err)
	grant := env.storedGrant(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Equal(t, "fixture-renewed-access", grant.AccessToken)
	lease := env.lease(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Empty(t, lease)
}

// A refresh whose process stopped keeps others away for its lease only.
func TestSiteARefreshTakesOverALapsedOne(t *testing.T) {
	fixture := &storeOAuthFixture{}
	env := newGrantStore(t, fixture.reply, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	report, err := owner.SiteConnectionsCheck(t.Context(), abandonedStore)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	sent := fixture.refreshedWith()
	assert.Equal(t, []string{"fixture-refresh"}, sent)
	grant := env.storedGrant(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Equal(t, "fixture-renewed-access", grant.AccessToken)
	lease := env.lease(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Empty(t, lease)
}

// The late answer to a refresh does not replace the grant of the one that took over.
func TestSiteALateRefreshLeavesTheGrantOfTheOneThatTookOver(t *testing.T) {
	env := newGrantStore(t, (&numberedGrants{}).reply, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	check := func() error {
		// test writes: a sequence under test, two checks that refresh the same grant
		_, err := owner.SiteConnectionsCheck(t.Context(), abandonedStore)
		return err
	}

	err := env.whileHeld(t, check, func() {
		env.clock.Advance(time.Minute + time.Second)
		tookOver := check()
		require.NoError(t, tookOver)
	})

	require.NoError(t, err)
	grant := env.storedGrant(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Equal(t, "access-2", grant.AccessToken)
}

// A revocation the store does not do leaves the grant as it is, with the tokens it was refreshed to.
func TestSiteARefusedRevocationKeepsTheRefreshedGrant(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, false)
	env.store.revocation.Store(&v1.OAuthResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}})
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterAbandonedStoreID)
	require.NoError(t, err)

	err = owner.SiteConnectionsDeleteAuthorization(t.Context(), siteapi.SiteConnectionsDeleteAuthorizationParams(abandonedStore))

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	after, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterAbandonedStoreID)
	require.NoError(t, err)
	assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
	grant := env.storedGrant(t, fixtures.ConnectionTidewaterAbandonedStoreID)
	assert.Equal(t, "fixture-renewed-access", grant.AccessToken)
}

// Giving the access back holds the grant until the store has answered, which keeps every other change of it away.
func TestSiteARevocationHoldsTheGrantUntilTheStoreAnswers(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, false)
	env.store.revocation.Store(&v1.OAuthResponse{})
	owner := env.SiteActor(t, fixtures.TradepostOwnerEmail)
	params := siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: eid(fixtures.TradepostID), ConnectionID: eid(fixtures.ConnectionTradepostID)}
	var held string

	err := env.whileHeld(t, func() error { return owner.SiteConnectionsDeleteAuthorization(t.Context(), params) },
		func() { held = env.lease(t, fixtures.ConnectionTradepostID) })

	require.NoError(t, err)
	assert.NotEmpty(t, held)
	left := env.lease(t, fixtures.ConnectionTradepostID)
	assert.Empty(t, left)
	row, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTradepostID)
	require.NoError(t, err)
	assert.Empty(t, row.AuthorizationEncrypted)
}

// A subscription asked for while the access is given back is refused: it would outlive the grant
// that can end it.
func TestSiteNoSubscriptionStartsWhileTheAccessIsRevoked(t *testing.T) {
	env := newGrantStore(t, (&orderImportFixture{}).reply, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{
		WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterLeavingStoreID), TopicID: "orders",
	}
	form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}

	_, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	active, err := env.Unscoped.ConnectionTopicSubscription.Query().
		Where(connectiontopicsubscription.ConnectionID(fixtures.ConnectionTidewaterLeavingStoreID), connectiontopicsubscription.Active(true)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, active)
}

// deprecatedProviders is an executor whose manifests may all be deprecated, which leaves no OAuth setup.
type deprecatedProviders struct {
	providerexec.Executor

	deprecated bool
}

func (p deprecatedProviders) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	manifests, err := p.Executor.ListProviders(ctx)
	if p.deprecated {
		for _, manifest := range manifests {
			manifest.Maturity = v1.Maturity_MATURITY_DEPRECATED
		}
	}
	return manifests, err
}

// The frontend offers the check of an authorized account (canCheck), so one that cannot refresh its grant
// for want of the Provider's OAuth setup says it could not ask.
func TestSiteAnExpiredGrantWithoutOAuthSetupCanBeChecked(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, true)
	owner := env.SiteActor(t, fixtures.TradepostOwnerEmail)

	account, err := owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams(expiredStore))

	require.NoError(t, err)
	assert.True(t, account.CanCheck)
}

func TestSiteCheckOfAnExpiredGrantWithoutOAuthSetupIsNotRefused(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, true)
	owner := env.SiteActor(t, fixtures.TradepostOwnerEmail)

	report, err := owner.SiteConnectionsCheck(t.Context(), expiredStore)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateUnknown, report.Access)
}
