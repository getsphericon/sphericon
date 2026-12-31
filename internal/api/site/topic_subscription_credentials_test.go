package site_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// keySigningDesk signs its deliveries with the API key of the account, which it returns as the secret of
// a subscription. It takes no key but its current one.
type keySigningDesk struct {
	*integrationstest.ManagedSupportDesk

	key string
	// whileChecked and whileAsked run once while the desk answers a check, which it then refuses, and a
	// change of a subscription.
	whileChecked, whileAsked func()
}

func (d *keySigningDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Connection, provider.Topics = d, d
	return provider
}

// admitted is the credentials the embedded desk takes, none for a key that is not the current one.
func (d *keySigningDesk) admitted(credentials map[string]string) map[string]string {
	if credentials["apiKey"] != d.key {
		return nil
	}
	return map[string]string{"apiKey": "desk-key"}
}

func (d *keySigningDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if d.whileChecked != nil {
		run(&d.whileChecked)
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}}, nil
	}
	asked := proto.CloneOf(req)
	asked.Account.Access = providerexec.ByCredentials(d.admitted(req.GetAccount().GetCredentials().GetValues()))
	return d.ManagedSupportDesk.CheckConnection(ctx, asked)
}

func (d *keySigningDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	made := map[string]string{"secret": req.GetAccount().GetCredentials().GetValues()["apiKey"]}
	asked := proto.CloneOf(req)
	asked.Account.Access = providerexec.ByCredentials(d.admitted(req.GetAccount().GetCredentials().GetValues()))
	asked.VerificationSettings = made
	response, err := d.ManagedSupportDesk.SetTopicSubscription(ctx, asked)
	if err == nil && response.GetIssue() == nil {
		response.VerificationSettings = made
	}
	run(&d.whileAsked)
	return response, err
}

func newKeySigningDesk(t *testing.T) (*madeSecretDesk, *keySigningDesk) {
	t.Helper()
	desk := &keySigningDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}, key: "desk-key"}
	return newMadeSecretDesk(t, desk.Provider(), desk.ManagedSupportDesk), desk
}

func (d *madeSecretDesk) edit(input *siteapi.SiteUpdateConnectionInput) {
	d.t.Helper()
	// test writes: the edit of the account is the operation under test.
	_, err := d.owner.SiteConnectionsUpdate(d.t.Context(), input,
		siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(d.t, err)
}

// replaceKey gives the account a new key at the desk, and then in the app.
func (d *madeSecretDesk) replaceKey(desk *keySigningDesk, key string) {
	d.t.Helper()
	desk.key = key
	d.edit(&siteapi.SiteUpdateConnectionInput{
		Name: "Ticket notifications", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": key}),
	})
}

func TestSiteAReplacedKeyVerifiesDeliveriesAfterTheNextSweep(t *testing.T) {
	d, desk := newKeySigningDesk(t)
	d.set("general")
	before := d.deliver("desk-key", "ticket-1")
	require.Equal(t, http.StatusNoContent, before)

	d.replaceKey(desk, "second-key")
	d.reapply(time.Minute)

	byNew, byOld := d.deliver("second-key", "ticket-2"), d.deliver("desk-key", "ticket-3")
	assert.Equal(t, http.StatusNoContent, byNew)
	assert.Equal(t, http.StatusForbidden, byOld)
	topic := d.topic()
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, topic.State)
}

func TestSiteAnEditThatKeepsTheKeyAppliesNoSubscriptionAgain(t *testing.T) {
	d, _ := newKeySigningDesk(t)
	d.set("general")
	d.remove()

	d.edit(&siteapi.SiteUpdateConnectionInput{Name: "Support tickets", MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14)})
	d.reapply(time.Minute)

	registered := d.desk.Subscription("ticket-closed")
	assert.Nil(t, registered)
}

func TestSiteAReplacedKeyStaysWhenTheServiceDoesNotAnswer(t *testing.T) {
	d, desk := newKeySigningDesk(t)
	d.set("general")
	d.replaceKey(desk, "second-key")

	d.desk.LoseNextSubscriptionResponse()
	d.reapply(time.Minute)
	unanswered := d.topic()
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, unanswered.State)
	assert.True(t, unanswered.Active)

	// The desk takes the new key alone, so the retry shows that it was kept.
	d.reapply(16 * time.Minute)
	delivered := d.deliver("second-key", "ticket-1")
	assert.Equal(t, http.StatusNoContent, delivered)
}

func TestSiteAReplacedKeyOfAPausedConnectionWaitsForItsResume(t *testing.T) {
	d, desk := newKeySigningDesk(t)
	d.set("general")
	d.remove()
	_, err := d.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)

	d.replaceKey(desk, "second-key")
	d.reapply(time.Minute)
	paused := d.desk.Subscription("ticket-closed")
	assert.Nil(t, paused)

	_, err = d.owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	d.reapply(time.Minute)
	delivered := d.deliver("second-key", "ticket-1")
	assert.Equal(t, http.StatusNoContent, delivered)
}

// The desk answers for the key it was asked with, which is the old one by then.
func TestSiteAKeyReplacedWhileTheServiceIsAskedReachesTheSubscription(t *testing.T) {
	for name, ask := range map[string]func(d *madeSecretDesk, desk *keySigningDesk, replace func()){
		"a change": func(d *madeSecretDesk, desk *keySigningDesk, replace func()) {
			desk.whileAsked = replace
			d.set("priority")
		},
		"a re-apply": func(d *madeSecretDesk, desk *keySigningDesk, replace func()) {
			desk.whileAsked = replace
			d.reapplyNow()
		},
		"a re-apply whose answer is lost": func(d *madeSecretDesk, desk *keySigningDesk, replace func()) {
			desk.whileAsked = replace
			desk.LoseNextSubscriptionResponse()
			d.reapplyNow()
		},
		"the check before a re-apply": func(d *madeSecretDesk, desk *keySigningDesk, replace func()) {
			desk.whileChecked = replace
			d.reapplyNow()
		},
	} {
		t.Run(name, func(t *testing.T) {
			d, desk := newKeySigningDesk(t)
			d.set("general")
			ask(d, desk, func() { d.replaceKey(desk, "second-key") })

			d.reapply(time.Minute)

			delivered := d.deliver("second-key", "ticket-1")
			assert.Equal(t, http.StatusNoContent, delivered)
		})
	}
}

// authorizedDesk is the desk whose account a Member authorizes by OAuth, at the AdPlatform.
type authorizedDesk struct {
	*integrationstest.ManagedSupportDesk

	platform  *integrationstest.AdPlatform
	refreshed bool
}

func (d *authorizedDesk) Provider() providerexec.Provider {
	provider, authorized := d.ManagedSupportDesk.Provider(), d.platform.Manifest()
	provider.Manifest.AccountSchemaJson, provider.Manifest.Oauth = authorized.GetAccountSchemaJson(), authorized.GetOauth()
	provider.OAuth, provider.Connection, provider.Topics = d, d.platform, d
	return provider
}

func (d *authorizedDesk) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	d.refreshed = d.refreshed || req.GetRefresh() != nil
	return d.platform.OAuth(ctx, req)
}

func (d *authorizedDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	asked := proto.CloneOf(req)
	asked.Account.Id, asked.Account.Access = "desk-42", providerexec.ByCredentials(map[string]string{"apiKey": "desk-key"})
	return d.ManagedSupportDesk.SetTopicSubscription(ctx, asked)
}

// authorize goes through the authorization of the desk's account: of the Connection once there is one.
func (d *madeSecretDesk) authorize() {
	d.t.Helper()
	input := &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: integrationstest.SupportDeskProviderID, Name: "Ticket notifications",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"login": integrationstest.AdPlatformAccount}),
	}
	if d.connection != "" {
		input = &siteapi.SiteStartConnectionOAuthInput{ProviderID: integrationstest.SupportDeskProviderID, ConnectionID: siteapi.NewOptEntityID(d.connection)}
	}
	// test writes: the authorization of the account is the operation under test.
	start, err := d.owner.SiteConnectionsCreateOAuthAttempt(d.t.Context(), input, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme()})
	require.NoError(d.t, err)
	target, err := url.Parse(start.AuthorizationURL)
	require.NoError(d.t, err)
	callback := url.Values{"code": {"fixture-code"}, "state": {target.Query().Get("state")}}
	// test writes: the completion of the authorization is the operation under test.
	row, err := d.owner.SiteConnectionsCreateOAuthAttemptCompletion(d.t.Context(),
		&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: callback.Encode()},
		siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme()})
	require.NoError(d.t, err)
	d.connection = row.ID
}

func TestSiteANewAuthorizationAppliesTheSubscriptionsAgainAndARefreshedTokenDoesNot(t *testing.T) {
	desk := &authorizedDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}, platform: &integrationstest.AdPlatform{}}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, subscriptionExecution(t, desk.Provider(), "embedded"), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(integrationstest.SupportDeskProviderID): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
		}))
	d := &madeSecretDesk{t: t, env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), desk: desk.ManagedSupportDesk, clock: clock}
	d.authorize()
	d.set("general")
	// The token lasts a day, and the last re-apply is an hour old when it ends.
	d.reapply(23 * time.Hour)
	d.remove()

	d.clock.Advance(time.Hour)
	// test writes: the check refreshes the token, which is the operation under test.
	_, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	require.True(t, desk.refreshed)
	d.reapply(time.Minute)
	afterRefresh := d.desk.Subscription("ticket-closed")
	assert.Nil(t, afterRefresh)

	d.authorize()
	d.reapply(time.Minute)
	afterAuthorization := d.desk.Subscription("ticket-closed")
	assert.NotNil(t, afterAuthorization)
}
