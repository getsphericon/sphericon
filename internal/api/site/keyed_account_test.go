package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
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

// newKeyedFeed is the feed after it has issued the token fixture-access-1, which the keyed accounts of Tidewater have.
func newKeyedFeed(t *testing.T, feed *integrationstest.KeyedFeed) *integrationstest.KeyedFeed {
	t.Helper()
	feed.Interval = time.Hour
	issued, err := feed.OAuth(t.Context(), &v1.OAuthRequest{
		Account: &v1.Account{Id: integrationstest.KeyedFeedClientID, Access: &v1.Account_OauthClient{
			OauthClient: &v1.OAuthClient{ClientId: integrationstest.KeyedFeedClientID, ClientSecret: integrationstest.KeyedFeedClientSecret},
		}},
		Operation: &v1.OAuthRequest_ClientCredentials{ClientCredentials: &v1.OAuthClientCredentials{}},
	})
	require.NoError(t, err)
	require.Equal(t, "fixture-access-1", issued.GetTokens().GetAccessToken())
	return feed
}

func keyedAt(connectionID int64) siteapi.SiteConnectionsCheckParams {
	return siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(connectionID)}
}

func fakeNewKeyedForm(faker *gofakeit.Faker, secret string) *siteapi.SiteCreateConnectionInput {
	return fakeNewSourceForm(faker, integrationstest.KeyedFeedID, testhelper.SiteAccess(map[string]string{"clientId": integrationstest.KeyedFeedClientID}, map[string]string{"clientSecret": secret}))
}

// The reads of an account with keys share its token, and an expired one is refreshed, which a limit of one
// token allows.
func TestAnAccountWithKeysReadsItsLeadsByOneToken(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		issued       int
	}{
		"in force": {fixtures.ConnectionTidewaterKeyedID, 1},
		"expired":  {fixtures.ConnectionTidewaterKeyedExpiredID, 2},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				feed := newKeyedFeed(t, &integrationstest.KeyedFeed{Limit: 1})
				env := newTideEnv(t, adapterExecution(t, keyedFeed{feed}.Provider(), mode))
				env.clock.Set(*env.streamRow(t, tc.connectionID, integrationstest.ChangingFeedHistory).ReconcileAt)
				feed.RecordEvent("lead-1", "first-lead@example.com", "Lead submitted", env.clock.Now().Add(-time.Hour))

				outcome := env.work(t.Context(), tc.connectionID, integrationstest.ChangingFeedHistory)

				assert.Equal(t, jobrun.Outcome{}, outcome)
				leads, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TidewaterID), event.Action("Lead submitted")).
					QueryContact().Select(contact.FieldEmail).Strings(t.Context())
				require.NoError(t, err)
				assert.Equal(t, []string{"first-lead@example.com"}, leads)
				issued := feed.Issued()
				assert.Equal(t, tc.issued, issued)
			})
		}
	}
}

func TestATokenThatCannotBeRefreshedIsReplacedByTheKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		feed         *integrationstest.KeyedFeed
		connectionID int64
	}{
		"ended by its owner before it expires":          {&integrationstest.KeyedFeed{}, fixtures.ConnectionTidewaterKeyedID},
		"expired and ended":                             {&integrationstest.KeyedFeed{}, fixtures.ConnectionTidewaterKeyedExpiredID},
		"never had a refresh token":                     {&integrationstest.KeyedFeed{NoRefresh: true}, fixtures.ConnectionTidewaterKeyedSpentID},
		"ended at the provider, which allows one token": {&integrationstest.KeyedFeed{NoRefresh: true, Limit: 1}, fixtures.ConnectionTidewaterKeyedSpentID},
	} {
		t.Run(name, func(t *testing.T) {
			feed := newKeyedFeed(t, tc.feed)
			feed.EndTokens()
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(keyedFeed{feed}.Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			report, err := owner.SiteConnectionsCheck(t.Context(), keyedAt(tc.connectionID))

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			issued := feed.Issued()
			assert.Equal(t, 2, issued)
		})
	}
}

// The token the keys were checked with is the one the new account goes on with: its provider may allow no other.
func TestSiteConnectionsCreateByKeysKeepsTheTokenOfItsCheck(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			feed := &integrationstest.KeyedFeed{Limit: 1, Interval: time.Hour}
			env := newTideEnv(t, adapterExecution(t, keyedFeed{feed}.Provider(), mode))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			form := fakeNewKeyedForm(gofakeit.New(1), integrationstest.KeyedFeedClientSecret)

			_, err := owner.SiteConnectionsCreate(t.Context(), form, siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.TidewaterID)})

			require.NoError(t, err)
			made, err := scoped.New(env.DB, fixtures.TidewaterID).Connection().Query().Where(connection.Name(string(form.Name))).OnlyID(t.Context())
			require.NoError(t, err)
			token := env.storedGrant(t, made)
			assert.Equal(t, "fixture-access-1", token.AccessToken)
			issued := feed.Issued()
			assert.Equal(t, 1, issued)
		})
	}
}

func TestSiteConnectionsCreateByKeysIsRefused(t *testing.T) {
	refuses := &atomic.Bool{}
	refuses.Store(true)
	full := newKeyedFeed(t, &integrationstest.KeyedFeed{Limit: 1})
	for name, tc := range map[string]struct {
		provider integrations.Provider
		secret   string
		status   int
		message  string
	}{
		"at the limit of the account's tokens": {keyedFeed{full}.Provider(), integrationstest.KeyedFeedClientSecret, http.StatusBadRequest, "issues no more access tokens"},
		"when the provider refuses the request": {refusingFeed{keyedFeed{&integrationstest.KeyedFeed{}}, refuses}.Provider(),
			integrationstest.KeyedFeedClientSecret, http.StatusServiceUnavailable, "refused the request"},
		"with wrong keys": {keyedFeed{&integrationstest.KeyedFeed{}}.Provider(), "wrong", http.StatusBadRequest, "refused access with these credentials"},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(tc.provider))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			form := fakeNewKeyedForm(gofakeit.New(1), tc.secret)

			_, err := owner.SiteConnectionsCreate(t.Context(), form, siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.TidewaterID)})

			refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, tc.status))
			assert.Contains(t, refusal, tc.message)
			made := accountsNamed(t, env.TestEnv, fixtures.TidewaterID, string(form.Name))
			assert.Empty(t, made)
		})
	}
}

// The check says what keeps the keys from bringing a token, which is no outage.
func TestACheckSaysWhyTheKeysBringNoToken(t *testing.T) {
	refuses := &atomic.Bool{}
	refuses.Store(true)
	full := newKeyedFeed(t, &integrationstest.KeyedFeed{Limit: 1, NoRefresh: true})
	for name, tc := range map[string]struct {
		provider integrations.Provider
		access   siteapi.ConnectionCheckState
		issue    siteapi.ConnectionCheckIssue
	}{
		"the limit of its tokens": {keyedFeed{full}.Provider(), siteapi.ConnectionCheckStateUnavailable, siteapi.ConnectionCheckIssueSetupRequired},
		"a refused request": {refusingFeed{keyedFeed{&integrationstest.KeyedFeed{}}, refuses}.Provider(),
			siteapi.ConnectionCheckStateUnknown, siteapi.ConnectionCheckIssueRequestRefused},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(tc.provider))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			report, err := owner.SiteConnectionsCheck(t.Context(), keyedAt(fixtures.ConnectionTidewaterKeyedSpentID))

			require.NoError(t, err)
			assert.Equal(t, tc.access, report.Access)
			assert.Equal(t, siteapi.NewOptConnectionCheckIssue(tc.issue), report.Issue)
		})
	}
}

func replacedSecret(secret string) *siteapi.SiteUpdateConnectionInput {
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"clientSecret": secret}))
	return form
}

func TestSiteConnectionsUpdateWithAWrongKeyReplacesNothing(t *testing.T) {
	feed := newKeyedFeed(t, &integrationstest.KeyedFeed{})
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(keyedFeed{feed}.Provider()))
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterKeyedID)
	require.NoError(t, err)

	_, err = owner.SiteConnectionsUpdate(t.Context(), replacedSecret("wrong"), siteapi.SiteConnectionsUpdateParams(keyedAt(fixtures.ConnectionTidewaterKeyedID)))

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
	assert.Contains(t, refusal, "refused access with these credentials")
	after, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterKeyedID)
	require.NoError(t, err)
	assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
	assert.Equal(t, before.Name, after.Name)
	assert.Equal(t, before.Revision, after.Revision)
}

// Keys that stay keep the token they brought. One its owner ended is replaced, and the account keeps the token
// the edit was checked with.
func TestSiteConnectionsUpdateWithTheSameKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(*integrationstest.KeyedFeed)
		token   string
		issued  int
	}{
		"while their token serves": {func(*integrationstest.KeyedFeed) {}, "fixture-access-1", 1},
		"after their token ended":  {(*integrationstest.KeyedFeed).EndTokens, "fixture-access-2", 2},
	} {
		t.Run(name, func(t *testing.T) {
			feed := newKeyedFeed(t, &integrationstest.KeyedFeed{})
			tc.prepare(feed)
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(keyedFeed{feed}.Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			_, err := owner.SiteConnectionsUpdate(t.Context(), replacedSecret(integrationstest.KeyedFeedClientSecret),
				siteapi.SiteConnectionsUpdateParams(keyedAt(fixtures.ConnectionTidewaterKeyedID)))

			require.NoError(t, err)
			token := env.storedGrant(t, fixtures.ConnectionTidewaterKeyedID)
			assert.Equal(t, tc.token, token.AccessToken)
			issued := feed.Issued()
			assert.Equal(t, tc.issued, issued)
		})
	}
}

type keyedGrant struct {
	AccessToken  string `json:"AccessToken"`
	RefreshToken string `json:"RefreshToken"`
}

// storedGrant is the token the app keeps of the account beside its authorization.
func (e *tideEnv) storedGrant(t *testing.T, connectionID int64) keyedGrant {
	t.Helper()
	state, err := e.Unscoped.ConnectionSystemState.Query().Where(connectionsystemstate.ConnectionID(connectionID)).Only(t.Context())
	require.NoError(t, err)
	sealed, err := e.Cipher.Decrypt(state.RefreshedAuthorizationEncrypted)
	require.NoError(t, err)
	var grant keyedGrant
	require.NoError(t, json.Unmarshal(sealed, &grant))
	return grant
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
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(twoKeyedAccounts{keyedFeed{&integrationstest.KeyedFeed{}}}.Provider()))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionInitechUnreadableKeysID)
	require.NoError(t, err)

	_, err = owner.SiteConnectionsUpdate(t.Context(), unreadableKeys(otherClientID), unreadableAccount)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, refusal, "different account")
	after, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionInitechUnreadableKeysID)
	require.NoError(t, err)
	assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
	assert.Equal(t, before.Name, after.Name)
}

func TestNewKeysOfTheSameAccountAreTaken(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(twoKeyedAccounts{keyedFeed{&integrationstest.KeyedFeed{}}}.Provider()))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	updated, err := owner.SiteConnectionsUpdate(t.Context(), unreadableKeys(integrationstest.KeyedFeedClientID), unreadableAccount)

	require.NoError(t, err)
	assertSettingsFault(t, "", updated.Standing)
}

// unreadableAccount is the account whose keys the app cannot read.
var unreadableAccount = siteapi.SiteConnectionsUpdateParams{
	WorkspaceID: eid(fixtures.InitechID), ConnectionID: eid(fixtures.ConnectionInitechUnreadableKeysID),
}

func unreadableKeys(clientID string) *siteapi.SiteUpdateConnectionInput {
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"clientId": clientID}, map[string]string{"clientSecret": integrationstest.KeyedFeedClientSecret}))
	return form
}

// A token that took the place of a refused one is not replaced at once, so an account whose every token is
// refused does not use them up. An hour later it is.
func TestAnAccountWhoseEveryTokenIsRefusedDoesNotUseThemUp(t *testing.T) {
	for name, tc := range map[string]struct {
		later  time.Duration
		access siteapi.ConnectionCheckState
		issued int
	}{
		"at once":       {24 * time.Hour, siteapi.ConnectionCheckStateUnavailable, 1},
		"an hour later": {25 * time.Hour, siteapi.ConnectionCheckStateAvailable, 2},
	} {
		t.Run(name, func(t *testing.T) {
			feed := newKeyedFeed(t, &integrationstest.KeyedFeed{NoRefresh: true})
			feed.EndTokens()
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(keyedFeed{feed}.Provider()))
			env.clock.Set(env.FixturesNow().Add(tc.later))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			report, err := owner.SiteConnectionsCheck(t.Context(), keyedAt(fixtures.ConnectionTidewaterKeyedReplacedID))

			require.NoError(t, err)
			assert.Equal(t, tc.access, report.Access)
			issued := feed.Issued()
			assert.Equal(t, tc.issued, issued)
		})
	}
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

// The owner ended the token at the platform before it expires: the next list goes with another one, unless the
// ended one took the place of a refused one lately, which is shown. The one reader of the Segment is too few for
// the platform, which then keeps no audience: that is how a list that arrived shows.
func TestAnAdAudienceOfAnAccountWithKeysGoesOnWithAnotherToken(t *testing.T) {
	held := []string{"first@before.test", "second@before.test"}
	for name, tc := range map[string]struct {
		audience int64
		later    time.Duration
		issue    *adaudiencestate.Issue
		issued   int
		list     []string
		sent     bool
	}{
		"a token the keys brought":               {fixtures.AdAudienceTidewaterKeyedID, 90 * time.Minute, nil, 2, []string{}, true},
		"a token that replaced another lately":   {fixtures.AdAudienceTidewaterReplacedID, 24*time.Hour + 30*time.Minute, new(adaudiencestate.IssueInvalidCredentials), 1, held, false},
		"a token that replaced another long ago": {fixtures.AdAudienceTidewaterReplacedID, 26 * time.Hour, nil, 2, []string{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			platform := keyedAds{keyedFeed: keyedFeed{newKeyedFeed(t, &integrationstest.KeyedFeed{})}, ads: &integrationstest.AdPlatform{}}
			platform.EndTokens()
			platform.holdAudience(t, "Tidewater keyed")
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(platform.Provider()))
			env.clock.Set(env.FixturesNow().Add(tc.later))
			before, err := env.Unscoped.AdAudience.Get(t.Context(), tc.audience)
			require.NoError(t, err)

			err = env.syncAudience(t.Context(), tc.audience)

			require.NoError(t, err)
			row, err := env.Unscoped.AdAudience.Get(t.Context(), tc.audience)
			require.NoError(t, err)
			assert.Equal(t, tc.issue, row.Issue)
			assert.Equal(t, tc.sent, row.SentAt.After(*before.SentAt))
			listed := platform.listed()
			assert.ElementsMatch(t, tc.list, listed)
			issued := platform.Issued()
			assert.Equal(t, tc.issued, issued)
		})
	}
}

// holdAudience has the platform hold the audience of a fixture, under the id its row has, with two people who
// are no Contacts.
func (p keyedAds) holdAudience(t *testing.T, name string) {
	t.Helper()
	made, err := p.ads.ReplaceAdAudience(t.Context(), &v1.AdAudienceTarget{
		Name: name, Account: &v1.Account{Access: &v1.Account_Oauth{Oauth: &v1.OAuthAccess{AccessToken: "fixture-ad-access"}}},
	}, func(yield func(*v1.AdAudienceMember, error) bool) {
		_ = yield(&v1.AdAudienceMember{Email: "first@before.test"}, nil) && yield(&v1.AdAudienceMember{Email: "second@before.test"}, nil)
	})
	require.NoError(t, err)
	require.Equal(t, "1", made.GetExternalId())
}

// listed are the addresses of every audience the platform holds.
func (p keyedAds) listed() []string {
	return lo.FlatMap(lo.Values(p.ads.Audiences()), func(audience integrationstest.AdAudience, _ int) []string {
		return lo.Map(audience.Members, func(member *v1.AdAudienceMember, _ int) string { return member.GetEmail() })
	})
}

func (e *tideEnv) syncAudience(ctx context.Context, audienceID int64) error {
	ctx = providerexecutor.InWorkers(ctx, jobkind.QueueAdAudiences, jobs.Queues()[jobkind.QueueAdAudiences].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*adaudiences.Module](e.TestEnv).Sync(ctx, scoped.New(e.DB, fixtures.TidewaterID), audienceID)
}

func TestAnAdAudienceOfAnAccountWithKeysIsDeletedWithARefreshedToken(t *testing.T) {
	platform := keyedAds{keyedFeed: keyedFeed{newKeyedFeed(t, &integrationstest.KeyedFeed{})}, ads: &integrationstest.AdPlatform{}}
	platform.holdAudience(t, "Tidewater leaving")
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(platform.Provider()))

	err := env.syncAudience(t.Context(), fixtures.AdAudienceTidewaterLeavingID)

	require.NoError(t, err)
	standing := platform.ads.Audiences()
	assert.Empty(t, standing)
	issued := platform.Issued()
	assert.Equal(t, 2, issued)
	left, err := env.Unscoped.AdAudience.Query().Where(adaudience.ID(fixtures.AdAudienceTidewaterLeavingID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}
