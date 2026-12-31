package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// grantDesk is a Workspace that connects one store through OAuth, on a database whose transactions
// meet.
type grantDesk struct {
	t       *testing.T
	env     *testhelper.TestEnv
	owner   *siteapi.Client
	clock   *testhelper.Clock
	store   *heldGrants
	account siteapi.EntityID
}

func newGrantDesk(t *testing.T, reply func(*testing.T, *http.Request) (*http.Response, error), wrap ...func(providerexec.Executor) providerexec.Executor) *grantDesk {
	t.Helper()
	store := &heldGrants{shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		return reply(t, req)
	})})}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(store.Provider()))
	clock := testhelper.NewClock(time.Now())
	executor := providerexec.Executor(registry)
	for _, around := range wrap {
		executor = around(executor)
	}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithProviderExecutor(executor),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	return &grantDesk{t: t, env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), clock: clock, store: store}
}

// authorize goes through the authorization of the store as actor: of the account once there is one.
func (d *grantDesk) authorize(ctx context.Context, actor *siteapi.Client, workspace, account siteapi.EntityID) (*siteapi.ConnectionResource, error) {
	d.t.Helper()
	input := &siteapi.SiteStartConnectionOAuthInput{ProviderID: "shopify", Name: "Store account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"shop": shopifyFixtureShop})}
	if account != "" {
		input = &siteapi.SiteStartConnectionOAuthInput{ProviderID: "shopify", ConnectionID: siteapi.NewOptEntityID(account)}
	}
	// test writes: the authorization of a store is the operation under test.
	start, err := actor.SiteConnectionsCreateOAuthAttempt(ctx, input, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: workspace})
	if err != nil {
		return nil, err
	}
	target, err := url.Parse(start.AuthorizationURL)
	if err != nil {
		return nil, err
	}
	// test writes: the exchange of the code is the operation under test.
	return actor.SiteConnectionsCreateOAuthAttemptCompletion(ctx,
		&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: testhelper.ShopifyCallback(d.t, shopifyFixtureShop, target.Query().Get("state"))},
		siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: workspace})
}

func (d *grantDesk) connect() {
	d.t.Helper()
	row, err := d.authorize(d.t.Context(), d.owner, acme(), d.account)
	require.NoError(d.t, err)
	d.account = row.ID
}

func (d *grantDesk) check(ctx context.Context) (siteapi.ConnectionCheckState, error) {
	// test writes: the check refreshes the grant, which is the operation under test.
	report, err := d.owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: d.account})
	if err != nil {
		return "", err
	}
	return report.Access, nil
}

func (d *grantDesk) requireAvailable() {
	d.t.Helper()
	access, err := d.check(d.t.Context())
	require.NoError(d.t, err)
	require.Equal(d.t, siteapi.ConnectionCheckStateAvailable, access)
}

func (d *grantDesk) revoke(ctx context.Context) error {
	// test writes: giving the store's access back is the operation under test.
	return d.owner.SiteConnectionsDeleteAuthorization(ctx,
		siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: acme(), ConnectionID: d.account})
}

// whileHeld runs change in the background and during while the store's answer to it is kept back,
// then lets the answer go and returns how the change ended.
func (d *grantDesk) whileHeld(change func() error, during func()) error {
	d.t.Helper()
	answer := d.store.holdNext()
	done := make(chan error, 1)
	go func() { done <- change() }()
	select {
	case <-answer.arrived:
	case err := <-done:
		require.FailNow(d.t, "the change ended before the store was asked", "%v", err)
	}
	func() {
		defer close(answer.released)
		during()
	}()
	return <-done
}

// The store is asked with no transaction open, so a slow one holds neither a connection of the pool
// nor a lock.
func TestSiteAStoresOAuthHoldsNoTransaction(t *testing.T) {
	d := newGrantDesk(t, (&storeOAuthFixture{}).reply)
	for _, step := range []struct {
		name   string
		change func() error
	}{
		{"the authorization of a new account", func() error {
			row, err := d.authorize(t.Context(), d.owner, acme(), "")
			if err == nil {
				d.account = row.ID
			}
			return err
		}},
		{"the refresh", func() error {
			d.clock.Advance(time.Hour)
			_, err := d.check(t.Context())
			return err
		}},
		{"the revocation", func() error { return d.revoke(t.Context()) }},
		{"a new authorization of the account", func() error {
			_, err := d.authorize(t.Context(), d.owner, acme(), d.account)
			return err
		}},
	} {
		err := d.whileHeld(step.change, func() {
			open, err := testhelper.IdleInTransaction(t.Context(), d.env.SQLDB)
			require.NoError(t, err)
			assert.Empty(t, open, step.name)
		})
		require.NoError(t, err, step.name)
	}
}

// What the app writes of a grant for itself is no edit of the Connection: a token refresh moves no
// Revision and leaves no Audit entry, unlike a Member's new authorization.
func TestSiteATokenRefreshIsNoEditOfTheConnection(t *testing.T) {
	d := newGrantDesk(t, (&storeOAuthFixture{}).reply)
	d.connect()
	read := func() int64 {
		details, err := d.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: d.account})
		require.NoError(t, err)
		return int64(details.Revision)
	}
	connected := read()

	d.clock.Advance(time.Hour)
	d.requireAvailable()
	assert.Equal(t, connected, read())
	edits := d.env.AuditEntries(t, testhelper.Key(acme()), "connection.update")
	assert.Empty(t, edits)

	d.connect()
	assert.Greater(t, read(), connected)
	updates := d.env.AuditEntries(t, testhelper.Key(acme()), "connection.update")
	require.Equal(t, []string{string(d.account)}, auditTargetIDs(updates))
	diff, err := json.Marshal(updates[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization_encrypted":"changed"}`, string(diff))
}

// numberedGrants is a store that numbers the tokens it issues and keeps the last refresh token used.
type numberedGrants struct {
	issued    atomic.Int32
	refreshed atomic.Value
}

func (g *numberedGrants) reply(_ *testing.T, req *http.Request) (*http.Response, error) {
	answer := `{"data":{"currentAppInstallation":{"accessScopes":[{"handle":"read_customers"}]}}}`
	if req.URL.Path == "/admin/oauth/access_token" {
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		if token := req.PostForm.Get("refresh_token"); token != "" {
			g.refreshed.Store(token)
		}
		n := g.issued.Add(1)
		answer = fmt.Sprintf(`{"access_token":"access-%d","refresh_token":"refresh-%d","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_customers"}`, n, n)
	}
	response := httptest.NewRecorder()
	_, err := response.WriteString(answer)
	return response.Result(), err
}

// A release that knows no system state replaces the authorization on the row alone (ADR 0368), so a
// refresh kept beside it serves only the authorization it came from.
func TestSiteARefreshedGrantServesOnlyTheAuthorizationItCameFrom(t *testing.T) {
	store := &numberedGrants{}
	d := newGrantDesk(t, store.reply)
	d.connect()
	id := testhelper.Key(d.account)
	first, err := d.env.Unscoped.Connection.Get(t.Context(), id)
	require.NoError(t, err)
	d.connect()
	d.clock.Advance(time.Hour)
	d.requireAvailable()
	require.Equal(t, "refresh-2", store.refreshed.Load())

	// test writes: the last release puts an authorization on the row and leaves the system state.
	err = d.env.Unscoped.Connection.UpdateOneID(id).SetAuthorizationEncrypted(first.AuthorizationEncrypted).Exec(t.Context())
	require.NoError(t, err)
	d.requireAvailable()

	assert.Equal(t, "refresh-1", store.refreshed.Load())
}

// A refresh token may work once, so whoever needs the grant meanwhile waits for the one refresh.
func TestSiteOneRefreshServesEveryoneWhoNeedsIt(t *testing.T) {
	fixture := &storeOAuthFixture{}
	d := newGrantDesk(t, fixture.reply)
	d.connect()
	d.clock.Advance(time.Hour)

	other := make(chan error, 1)
	err := d.whileHeld(func() error { _, err := d.check(t.Context()); return err }, func() {
		go func() {
			access, err := d.check(t.Context())
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, access)
			other <- err
		}()
		select {
		case err := <-other:
			other <- err
			assert.Fail(t, "the second check did not wait for the refresh", "%v", err)
		case <-time.After(500 * time.Millisecond):
		}
	})
	require.NoError(t, err)
	require.NoError(t, <-other)
	assert.EqualValues(t, 1, fixture.refreshes.Load())
}

// The tokens of a refresh are kept also when nobody waits for them any more: the old ones may be gone.
func TestSiteARefreshOutlivesTheRequestThatNeededIt(t *testing.T) {
	fixture := &storeOAuthFixture{}
	d := newGrantDesk(t, fixture.reply)
	d.connect()
	d.clock.Advance(time.Hour)

	ctx, leave := context.WithCancel(t.Context())
	err := d.whileHeld(func() error { _, err := d.check(ctx); return err }, leave)
	t.Logf("the abandoned check ended with: %v", err)
	d.requireAvailable()
	assert.EqualValues(t, 1, fixture.refreshes.Load())
}

// A refresh whose process stopped keeps others away for its lease only, and its late answer does not
// replace the grant of the one that took over.
func TestSiteARefreshTakesOverALapsedOne(t *testing.T) {
	fixture := &storeOAuthFixture{}
	d := newGrantDesk(t, fixture.reply)
	d.connect()
	d.clock.Advance(time.Hour)

	err := d.whileHeld(func() error { _, err := d.check(t.Context()); return err }, func() {
		d.clock.Advance(time.Minute + time.Second)
		d.requireAvailable()
	})
	require.NoError(t, err)
	d.requireAvailable()
	assert.EqualValues(t, 2, fixture.refreshes.Load())
}

// A revocation the store does not do leaves the grant as it is, with the tokens it was refreshed to.
func TestSiteARefusedRevocationKeepsTheRefreshedGrant(t *testing.T) {
	fixture := &storeOAuthFixture{}
	d := newGrantDesk(t, fixture.reply)
	d.connect()
	d.clock.Advance(time.Hour)
	d.store.revocation.Store(&v1.OAuthResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}})

	testhelper.SiteRefusal(t, d.revoke(t.Context()), http.StatusServiceUnavailable)
	d.requireAvailable()
	assert.EqualValues(t, 1, fixture.refreshes.Load())
}

// The code of a store that is connected already is not exchanged: new tokens could end those of the
// Workspace that has it.
func TestSiteAStoreConnectedElsewhereIsRefusedBeforeItsCodeIsUsed(t *testing.T) {
	fixture := &storeOAuthFixture{}
	d := newGrantDesk(t, fixture.reply)
	d.connect()

	_, err := d.authorize(t.Context(), d.env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityID](fixtures.GlobexID), "")
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.EqualValues(t, 1, fixture.exchanges.Load())
}

// A subscription asked for while the access is given back is refused: it would outlive the grant
// that can end it.
func TestSiteNoSubscriptionStartsWhileTheAccessIsRevoked(t *testing.T) {
	d := newGrantDesk(t, (&orderImportFixture{}).reply)
	d.connect()
	d.store.revocation.Store(&v1.OAuthResponse{})
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.account, TopicID: "orders"}

	err := d.whileHeld(func() error { return d.revoke(t.Context()) }, func() {
		ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
		defer cancel()
		// test writes: the subscription that must not start.
		_, err := d.owner.SiteConnectionsPutTopicSubscription(ctx,
			&siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}, params)
		testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	})
	require.NoError(t, err)
	topics, err := d.owner.SiteConnectionsListTopicSubscriptions(t.Context(),
		siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: acme(), ConnectionID: d.account})
	require.NoError(t, err)
	for _, topic := range topics {
		assert.Equal(t, siteapi.TopicSubscriptionStateInactive, topic.State)
	}
}

// deprecatedProviders is an executor whose manifests can turn deprecated, which leaves no OAuth setup.
type deprecatedProviders struct {
	providerexec.Executor

	deprecated *atomic.Bool
}

func (p deprecatedProviders) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	manifests, err := p.Executor.ListProviders(ctx)
	if p.deprecated.Load() {
		for _, manifest := range manifests {
			manifest.Maturity = v1.Maturity_MATURITY_DEPRECATED
		}
	}
	return manifests, err
}

// The frontend offers the check of an authorized account (canCheck), so one that cannot refresh its grant
// for want of the Provider's OAuth setup says it could not ask.
func TestSiteCheckOfAnExpiredGrantWithoutOAuthSetupIsNotRefused(t *testing.T) {
	deprecated := &atomic.Bool{}
	d := newGrantDesk(t, (&storeOAuthFixture{}).reply, func(executor providerexec.Executor) providerexec.Executor {
		return deprecatedProviders{Executor: executor, deprecated: deprecated}
	})
	d.connect()
	d.clock.Advance(time.Hour)
	deprecated.Store(true)
	// The catalog asks the executor anew.
	_, err := d.owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)

	read, err := d.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: d.account})
	require.NoError(t, err)
	assert.True(t, read.CanCheck)
	access, err := d.check(t.Context())
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateUnknown, access)
}
