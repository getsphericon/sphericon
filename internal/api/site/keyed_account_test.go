package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// keyedFeed is the adapter whose accounts have keys of their own. It answers no operation that carries
// them beside the one that brings a token.
type keyedFeed struct{ *integrationstest.KeyedFeed }

func (f keyedFeed) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if len(req.GetCredentials()) != 0 || req.GetOauth().GetSettings()["clientSecret"] != "" {
		return &v1.CheckConnectionResponse{Issue: v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}, nil
	}
	return f.KeyedFeed.CheckConnection(ctx, req)
}

func (f keyedFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if len(req.GetCredentials()) != 0 || req.GetOauth().GetSettings()["clientSecret"] != "" {
		return &v1.ReadImportPageResponse{Issue: v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}, nil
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
	execution := testhelper.WithEmbeddedProvider(keyedFeed{keyed})
	if mode == "grpc" {
		execution = configuredProviderExecution(t, keyedFeed{keyed})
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
		f.contact(t, "first-lead@example.com")
		assert.Equal(t, 1, f.keyed.Issued(), "the import, its checks and the reconciliation share the token of the connection")

		f.clock.Advance(24 * time.Hour)
		f.lead("lead-2", "second-lead@example.com")
		f.later(t, time.Hour)
		f.contact(t, "second-lead@example.com")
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
			f.contact(t, "first-lead@example.com")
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
