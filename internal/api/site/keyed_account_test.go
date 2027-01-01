package site_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// keyedFeed is the adapter whose accounts have keys of their own. It answers no operation that carries
// them beside the one that brings a token.
type keyedFeed struct{ *integrationstest.KeyedFeed }

func (f keyedFeed) Provider() integrations.Provider {
	provider := f.KeyedFeed.Provider()
	provider.Connection, provider.ImportStreams = f, f
	return provider
}

func (f keyedFeed) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if len(req.GetAccount().GetCredentials().GetValues()) != 0 || req.GetAccount().GetOauth().GetSettings()["clientSecret"] != "" {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}}, nil
	}
	return f.KeyedFeed.CheckConnection(ctx, req)
}

// refusingFeed refuses every request for a token without saying why.
type refusingFeed struct {
	keyedFeed

	refuses *atomic.Bool
}

func (f refusingFeed) Provider() integrations.Provider {
	provider := f.keyedFeed.Provider()
	provider.OAuth = f
	return provider
}

func (f refusingFeed) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if f.refuses.Load() {
		return &v1.OAuthResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}}, nil
	}
	return f.keyedFeed.OAuth(ctx, req)
}

func (f keyedFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if len(req.GetAccount().GetCredentials().GetValues()) != 0 || req.GetAccount().GetOauth().GetSettings()["clientSecret"] != "" {
		return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}}, nil
	}
	return f.KeyedFeed.ReadImportPage(ctx, req)
}

type keyedImport struct {
	*feedImport

	keyed *integrationstest.KeyedFeed
}

func setupKeyed(t *testing.T, mode string, keyed *integrationstest.KeyedFeed) *keyedImport {
	t.Helper()
	keyed.Interval = time.Hour
	execution := testhelper.WithEmbeddedProvider(keyedFeed{keyed}.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, keyedFeed{keyed}.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now))
	return &keyedImport{keyed: keyed, feedImport: &feedImport{
		env: env, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	}}
}

// connect enters the keys of the account and says how the app answered.
func (f *keyedImport) connect(t *testing.T, secret string) error {
	t.Helper()
	// test writes: authorize the account by the keys a member copied.
	account, err := f.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.KeyedFeedID, Name: "Ads",
		Authorization: siteapi.ConnectionSettings{"clientId": integrationstest.KeyedFeedClientID, "clientSecret": secret},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: f.workspace})
	if err == nil {
		f.connection = account.ID
	}
	return err
}

func (f *keyedImport) check(t *testing.T) *siteapi.ConnectionCheck {
	t.Helper()
	// test writes: the check may replace the token, which its callers count.
	report, err := f.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: f.workspace, ConnectionID: f.connection})
	require.NoError(t, err)
	return report
}

func (f *keyedImport) lead(id, email string) {
	f.keyed.RecordEvent(id, email, "Lead submitted", f.clock.Now().Truncate(time.Second))
}

func TestAnAccountWithKeysReadsItsLeadsByOneToken(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupKeyed(t, mode, &integrationstest.KeyedFeed{Limit: 1})
		err := f.connect(t, integrationstest.KeyedFeedClientSecret)
		require.NoError(t, err)
		f.importAll(t, integrationstest.ChangingFeedHistory)

		f.clock.Advance(time.Minute)
		f.lead("lead-1", "first-lead@example.com")
		f.later(t, time.Hour)
		f.assertContact(t, "first-lead@example.com")
		assert.Equal(t, 1, f.keyed.Issued(), "the import, its checks and the reconciliation share the token of the connection")

		f.clock.Advance(24 * time.Hour)
		f.lead("lead-2", "second-lead@example.com")
		f.later(t, time.Hour)
		f.assertContact(t, "second-lead@example.com")
		assert.Equal(t, 2, f.keyed.Issued(), "an expired token is refreshed, which the limit of one allows")
	})
}

func TestATokenThatCannotBeRefreshedIsReplacedByTheKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		feed *integrationstest.KeyedFeed
		wait time.Duration
	}{
		"ended by its owner before it expires": {&integrationstest.KeyedFeed{}, time.Hour},
		"expired and ended":                    {&integrationstest.KeyedFeed{}, 25 * time.Hour},
		"never had a refresh token":            {&integrationstest.KeyedFeed{NoRefresh: true}, 25 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			f := setupKeyed(t, "embedded", tc.feed)
			err := f.connect(t, integrationstest.KeyedFeedClientSecret)
			require.NoError(t, err)
			f.importAll(t, integrationstest.ChangingFeedHistory)

			f.keyed.EndTokens()
			f.clock.Advance(tc.wait)
			f.lead("lead-1", "first-lead@example.com")
			f.later(t, time.Hour)
			f.assertContact(t, "first-lead@example.com")
			report := f.check(t)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, 2, f.keyed.Issued())
		})
	}
}

func TestAnAccountAtTheLimitOfItsTokensSaysSo(t *testing.T) {
	f := setupKeyed(t, "embedded", &integrationstest.KeyedFeed{Limit: 1, NoRefresh: true})
	err := f.connect(t, integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)

	refused := testhelper.SiteRefusal(t, f.connect(t, integrationstest.KeyedFeedClientSecret), http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "issues no more access tokens")

	f.clock.Advance(25 * time.Hour)
	report := f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateUnavailable, report.Access)
	assert.Equal(t, siteapi.ConnectionCheckIssueSetupRequired, report.Issue.Value)

	// The owner revokes the token nobody uses at the provider.
	f.keyed.EndTokens()
	report = f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
}

func TestARefusedTokenRequestIsNotToldAsAnOutage(t *testing.T) {
	keyed := &integrationstest.KeyedFeed{NoRefresh: true, Interval: time.Hour}
	refuses := &atomic.Bool{}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(refusingFeed{keyedFeed{keyed}, refuses}.Provider()), testhelper.WithClock(clock.Now))
	f := &keyedImport{keyed: keyed, feedImport: &feedImport{
		env: env, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	}}
	err := f.connect(t, integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)

	refuses.Store(true)
	refused := testhelper.SiteRefusal(t, f.connect(t, integrationstest.KeyedFeedClientSecret), http.StatusServiceUnavailable)
	assert.Contains(t, testhelper.SiteMessage(refused), "refused the request")
	f.clock.Advance(25 * time.Hour)
	report := f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateUnknown, report.Access)
	assert.Equal(t, siteapi.ConnectionCheckIssueRequestRefused, report.Issue.Value)
}

func TestWrongKeysConnectNothingAndReplaceNothing(t *testing.T) {
	f := setupKeyed(t, "embedded", &integrationstest.KeyedFeed{})
	refused := testhelper.SiteRefusal(t, f.connect(t, "wrong"), http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "refused access with these credentials")
	err := f.connect(t, integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)

	replace := func(secret string) error {
		// test writes: replace the secret of the account.
		_, err := f.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
			Name: "Ads", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"clientSecret": secret}),
		}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: f.workspace, ConnectionID: f.connection})
		return err
	}
	refused = testhelper.SiteRefusal(t, replace("wrong"), http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "refused access with these credentials")
	report := f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access, "the saved keys still serve")

	issued := f.keyed.Issued()
	err = replace(integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)
	assert.Equal(t, issued, f.keyed.Issued(), "keys that stay keep their token")

	f.keyed.EndTokens()
	err = replace(integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)
	report = f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Equal(t, issued+1, f.keyed.Issued(), "the token the edit was checked with is kept")
}

// twoKeyedAccounts is keyedFeed with a second account at the Provider, under otherClientID. Its check names the
// account it was asked about.
type twoKeyedAccounts struct{ keyedFeed }

const otherClientID = "other-client"

func (f twoKeyedAccounts) Provider() integrations.Provider {
	provider := f.keyedFeed.Provider()
	provider.OAuth, provider.Connection = f, f
	return provider
}

func (f twoKeyedAccounts) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if req.GetAccount().GetOauthClient().GetClientId() == otherClientID {
		req = proto.CloneOf(req)
		req.Account.Id, req.Account.GetOauthClient().ClientId = integrationstest.KeyedFeedClientID, integrationstest.KeyedFeedClientID
	}
	return f.keyedFeed.OAuth(ctx, req)
}

func (f twoKeyedAccounts) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	known := proto.CloneOf(req)
	known.Account.Id = integrationstest.KeyedFeedClientID
	response, err := f.keyedFeed.CheckConnection(ctx, known)
	response.AccountId = req.GetAccount().GetId()
	return response, err
}

// Settings the app cannot use are replaced without a look at whose they were, so the check of the new keys alone
// tells their account: it is asked about the account of those keys, not about the saved one.
func TestNewKeysOfAnotherAccountAreRefused(t *testing.T) {
	keyed := &integrationstest.KeyedFeed{Interval: time.Hour}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(twoKeyedAccounts{keyedFeed{keyed}}.Provider()), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	account := siteapi.SiteConnectionsUpdateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID), ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionInitechUnreadableKeysID),
	}
	enter := func(clientID string) error {
		// test writes: the new keys are the operation under test.
		_, err := owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
			Name: "Ads", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{
				"clientId": clientID, "clientSecret": integrationstest.KeyedFeedClientSecret,
			}),
		}, account)
		return err
	}

	err := enter(otherClientID)
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refused), "different account")

	err = enter(integrationstest.KeyedFeedClientID)
	require.NoError(t, err, "the keys of the same account are taken")
}

func TestAnAccountWhoseEveryTokenIsRefusedDoesNotUseThemUp(t *testing.T) {
	f := setupKeyed(t, "embedded", &integrationstest.KeyedFeed{NoRefresh: true})
	err := f.connect(t, integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)

	f.keyed.EndTokens()
	report := f.check(t)
	require.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)

	f.keyed.EndTokens()
	report = f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckIssueInvalidCredentials, report.Issue.Value)
	assert.Equal(t, 2, f.keyed.Issued(), "a token that took the place of a refused one is not replaced at once")

	f.clock.Advance(time.Hour)
	report = f.check(t)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
}

// keyedAds is keyedFeed whose accounts keep audiences too, as one Provider may.
type keyedAds struct {
	keyedFeed

	ads *integrationstest.AdPlatform
}

func (p keyedAds) Provider() integrations.Provider {
	provider := p.keyedFeed.Provider()
	provider.Manifest = p.Manifest()
	provider.AdAudiences = p
	return provider
}

func (p keyedAds) Manifest() *v1.ProviderManifest {
	manifest := p.keyedFeed.Manifest()
	manifest.AdAudiences = p.ads.Manifest().GetAdAudiences()
	return manifest
}

// admitted is account as the platform knows it, or why an operation is refused.
func (p keyedAds) admitted(ctx context.Context, account *v1.Account) (*v1.Account, *v1.Issue) {
	report, err := p.CheckConnection(ctx, &v1.CheckConnectionRequest{Account: account})
	if err != nil || report.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return nil, report.GetIssue()
	}
	known, err := p.ads.OAuth(ctx, &v1.OAuthRequest{Operation: &v1.OAuthRequest_Refresh{}})
	if err != nil {
		return nil, &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}
	}
	return &v1.Account{Id: account.GetId(), Access: &v1.Account_Oauth{Oauth: &v1.OAuthAccess{AccessToken: known.GetTokens().GetAccessToken()}}}, nil
}

func (p keyedAds) ReplaceAdAudience(ctx context.Context, target *v1.AdAudienceTarget, members integrations.AdAudienceList) (*v1.ReplaceAdAudienceResponse, error) {
	account, issue := p.admitted(ctx, target.GetAccount())
	if account == nil {
		return &v1.ReplaceAdAudienceResponse{ExternalId: target.GetExternalId(), Issue: issue}, nil
	}
	known := proto.CloneOf(target)
	known.Account = account
	return p.ads.ReplaceAdAudience(ctx, known, members)
}

func (p keyedAds) ReadAdAudience(ctx context.Context, req *v1.ReadAdAudienceRequest) (*v1.ReadAdAudienceResponse, error) {
	account, issue := p.admitted(ctx, req.GetAccount())
	if account == nil {
		return &v1.ReadAdAudienceResponse{Issue: issue}, nil
	}
	return p.ads.ReadAdAudience(ctx, &v1.ReadAdAudienceRequest{Account: account, ExternalId: req.GetExternalId()})
}

func (p keyedAds) DeleteAdAudience(ctx context.Context, req *v1.DeleteAdAudienceRequest) (*v1.DeleteAdAudienceResponse, error) {
	account, issue := p.admitted(ctx, req.GetAccount())
	if account == nil {
		return &v1.DeleteAdAudienceResponse{Issue: issue}, nil
	}
	return p.ads.DeleteAdAudience(ctx, &v1.DeleteAdAudienceRequest{Account: account, ExternalId: req.GetExternalId()})
}

func TestAnAccountWithKeysKeepsAnAdAudience(t *testing.T) {
	platform := keyedAds{keyedFeed: keyedFeed{&integrationstest.KeyedFeed{}}, ads: &integrationstest.AdPlatform{}}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithEmbeddedProvider(platform.Provider()), testhelper.WithClock(clock.Now))
	owner, acme := env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	account := &keyedImport{keyed: platform.KeyedFeed, feedImport: &feedImport{env: env, clock: clock, owner: owner, workspace: acme}}
	err := account.connect(t, integrationstest.KeyedFeedClientSecret)
	require.NoError(t, err)
	d := &adDriver{t: t, env: env, clock: clock, platform: &processingPlatform{AdPlatform: platform.ads}, owner: owner, acme: acme}
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, account.connection)
	require.NoError(t, err)
	d.work()
	first := d.only(segment)
	require.Equal(t, siteapi.SiteAdAudienceStateReady, first.State)

	// The owner ends the token at the platform before it expires. The next list goes with another one.
	platform.EndTokens()
	d.syncDue(segment, 23*time.Hour)
	row := d.only(segment)
	assert.True(t, row.Issue.Null)
	assert.NotEqual(t, first.LastListAt, row.LastListAt)
	assert.Equal(t, 2, platform.Issued())
	assert.NotEmpty(t, d.emails(), "the list is read anew for the second call")

	// One that replaced a refused token lately stays, and the refusal is shown.
	platform.EndTokens()
	d.syncNow(turned.ID)
	d.work()
	assert.Equal(t, siteapi.SiteAdAudienceIssueInvalidCredentials, d.only(segment).Issue.Value)
	assert.Equal(t, 2, platform.Issued())

	d.clock.Advance(2 * time.Hour)
	d.turnOff(turned.ID)
	d.work()
	assert.Empty(t, d.standing())
	assert.Empty(t, d.list(segment).Items)
	assert.Equal(t, 3, platform.Issued())
}
