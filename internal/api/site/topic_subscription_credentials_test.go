package site_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A service may sign its deliveries with the account's own key, which only its next answer brings.
func TestSiteAReplacedKeyMakesTheTopicSubscriptionsDue(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"of a Connection in use": fixtures.ConnectionTopicDeskConfirmedID,
		"of a paused one":        fixtures.ConnectionTopicDeskPausedID,
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			desk.key = "second-key"
			env := setupTopicDesk(t, desk)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(connectionID)}
			form := fakeTopicDeskForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiKey": "second-key"}))

			// test writes: the edit of the account is the operation under test.
			_, err := ivy.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			stored := storedTopic(t, env, connectionID, "closed")
			assert.Nil(t, stored.ReapplyAt)
			assert.True(t, stored.Active)
		})
	}
}

// The credential answers for another account by itself, so the check of a new one names the Connection's.
func TestSiteANewAuthorizationIsCheckedForTheAccountOfTheConnection(t *testing.T) {
	desk := newTopicDesk()
	desk.moved = true
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskFreshID)}
	form := fakeTopicDeskForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiKey": "desk-key"}))

	// test writes: the edit of the account is the operation under test.
	updated, err := ivy.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	stored := storedAccountOf(t, env, fixtures.ConnectionTopicDeskFreshID)
	assert.Equal(t, storedAccount{string(form.Name), topicDeskProvider, map[string]string{"apiKey": "desk-key"}}, stored)
}

func TestSiteAnEditThatKeepsTheKeyLeavesTheTopicSubscriptions(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskConfirmedID)}
	form := fakeTopicDeskForm(gofakeit.New(1))
	form.MaxPerSecond = siteapi.NewOptNilMaxPerSecond(14)

	// test writes: the edit of the account is the operation under test.
	updated, err := ivy.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Empty(t, desk.asked)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "closed")
	assert.WithinDuration(t, env.FixturesNow().Add(5*time.Hour), *stored.ReapplyAt, time.Second)
	assert.Equal(t, "topic-desk-confirmed-closed", stored.CallbackKey)
}

func TestATopicReapplyBringsTheKeyTheServiceSignsWith(t *testing.T) {
	desk := newTopicDesk()
	desk.signsByKey = true
	env := setupTopicDesk(t, desk)

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
	secret := topicSecretOf(t, env, stored)
	assert.Equal(t, "desk-key", secret)
	signsWith := desk.Subscription("ticket-closed").GetVerificationSettings()
	assert.Equal(t, map[string]string{"secret": "desk-key"}, signsWith)
}

// replaceTopicDeskKey gives the account a new key at the desk, and then in the app.
func replaceTopicDeskKey(t *testing.T, env *testhelper.TestEnv, desk *topicDesk, connectionID int64) error {
	t.Helper()
	desk.key = "second-key"
	// test writes: a sequence under test: the key is replaced while the service is asked with the old one.
	_, err := testhelper.Module[*integrations.Module](env).UpdateConnection(t.Context(), actAsIvy(env), connectionID,
		connections.UpdateInput{Name: "Desk", Authorization: providercatalog.Fields{Secrets: map[string]string{"apiKey": "second-key"}}})
	return err
}

// The desk answers for the key it was asked with, which is the old one by then: the subscription stays due.
func TestSiteAKeyReplacedDuringATopicChangeLeavesTheSubscriptionDue(t *testing.T) {
	desk := newTopicDesk()
	desk.signsByKey = true
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskConfirmedID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))
	form.Parameters["queue"] = "priority"
	var replaceErr error
	desk.whileAsked = func() { replaceErr = replaceTopicDeskKey(t, env, desk, fixtures.ConnectionTopicDeskConfirmedID) }

	// test writes: the change of the subscription is the operation under test.
	changed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, replaceErr)
	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "closed")
	assert.Nil(t, stored.ReapplyAt)
}

func TestAKeyReplacedDuringATopicReapplyLeavesTheSubscriptionDue(t *testing.T) {
	for name, tc := range map[string]struct {
		script func(desk *topicDesk, replace func())
		// asked are the keys the changes of the subscription were asked with.
		asked []string
	}{
		"while the change is asked": {func(desk *topicDesk, replace func()) { desk.whileAsked = replace }, []string{"desk-key"}},
		"and the answer is lost": {func(desk *topicDesk, replace func()) {
			desk.whileAsked = replace
			desk.LoseNextSubscriptionResponse()
		}, []string{"desk-key"}},
		// The check is refused, so no change is asked.
		"while the account is checked": {func(desk *topicDesk, replace func()) {
			desk.whileChecked = replace
			desk.checkIssue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}
		}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			desk.signsByKey = true
			env := setupTopicDesk(t, desk)
			var replaceErr error
			tc.script(desk, func() { replaceErr = replaceTopicDeskKey(t, env, desk, fixtures.ConnectionTopicDeskDueID) })

			reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

			require.NoError(t, replaceErr)
			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
			assert.Nil(t, stored.ReapplyAt)
			asked := desk.keysAsked()
			assert.Equal(t, tc.asked, asked, "the service was asked with the old key alone")
		})
	}
}

// keysAsked are the API keys of the changes asked for, in order.
func (d *topicDesk) keysAsked() []string {
	return lo.Map(d.asked, func(req *v1.TopicSubscriptionRequest, _ int) string {
		return req.GetAccount().GetCredentials().GetValues()["apiKey"]
	})
}

// authorizedDesk is the desk whose account a Member authorizes by OAuth, at the AdPlatform.
type authorizedDesk struct {
	*topicDesk

	platform  *integrationstest.AdPlatform
	refreshed int
}

func (d *authorizedDesk) Provider() providerexec.Provider {
	provider, authorized := d.topicDesk.Provider(), d.platform.Manifest()
	provider.Manifest.AccountSchemaJson, provider.Manifest.Oauth = authorized.GetAccountSchemaJson(), authorized.GetOauth()
	provider.OAuth, provider.Connection, provider.Topics = d, d.platform, d
	return provider
}

func (d *authorizedDesk) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if req.GetRefresh() != nil {
		d.refreshed++
	}
	return d.platform.OAuth(ctx, req)
}

func (d *authorizedDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	asked := proto.CloneOf(req)
	asked.Account.Id, asked.Account.Access = "desk-42", providerexec.ByCredentials(map[string]string{"apiKey": "desk-key"})
	return d.topicDesk.SetTopicSubscription(ctx, asked)
}

func setupAuthorizedDesk(t *testing.T) (*testhelper.TestEnv, *authorizedDesk) {
	t.Helper()
	desk := &authorizedDesk{topicDesk: newTopicDesk(), platform: &integrationstest.AdPlatform{}}
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(desk.Provider()), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(topicDeskProvider): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
	}))
	return env, desk
}

func TestSiteANewOAuthAuthorizationMakesTheTopicSubscriptionsDue(t *testing.T) {
	env, _ := setupAuthorizedDesk(t)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.TopicDeskID)}
	callback := url.Values{"code": {"fixture-code"}, "state": {"topic-desk-state"}}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: callback.Encode()}

	// test writes: the completion of the authorization is the operation under test.
	authorized, err := ivy.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.ConnectionTopicDeskAuthorizedID), authorized.ID)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskAuthorizedID, "closed")
	assert.Nil(t, stored.ReapplyAt)
}

// A refreshed token is of the same authorization, and the service signs with nothing new.
func TestSiteARefreshedTokenLeavesTheTopicSubscriptions(t *testing.T) {
	env, desk := setupAuthorizedDesk(t)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskAuthorizedID)}

	// test writes: the check refreshes the token, which is the operation under test.
	report, err := ivy.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Equal(t, 1, desk.refreshed)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskAuthorizedID, "closed")
	assert.WithinDuration(t, env.FixturesNow().Add(5*time.Hour), *stored.ReapplyAt, time.Second)
}
