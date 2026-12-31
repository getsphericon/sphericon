package external_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// connectAds connects the AdPlatform to Acme. A person authorizes it in a browser, so it takes the frontend.
func connectAds(t *testing.T, env *testhelper.TestEnv) externalapi.EntityID {
	t.Helper()
	owner, acme := env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: no fixture row authorizes an ad platform
	start, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: integrationstest.AdPlatformID, Name: "Example ads",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"login": integrationstest.AdPlatformAccount}),
	}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme})
	require.NoError(t, err)
	authorization, err := url.Parse(start.AuthorizationURL)
	require.NoError(t, err)
	query := url.Values{"code": {"fixture-code"}, "state": {authorization.Query().Get("state")}}
	// test writes: the other half of the same authorization
	made, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(),
		&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: query.Encode()},
		siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: acme})
	require.NoError(t, err)
	return externalapi.EntityID(made.ID)
}

func adPlatformEnv(t *testing.T) (*testhelper.TestEnv, *integrationstest.AdPlatform) {
	t.Helper()
	platform := &integrationstest.AdPlatform{}
	return testhelper.Setup(t, testhelper.WithEmbeddedProvider(platform.Provider()), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(integrationstest.AdPlatformID): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
	})), platform
}

func TestAScriptReadsTheAdSpendOfAConnection(t *testing.T) {
	env, platform := adPlatformEnv(t)
	ctx := t.Context()
	connection := connectAds(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite)
	day := time.Now().UTC().AddDate(0, 0, -3).Format(time.DateOnly)
	platform.SetSpend(&v1.AdSpendRow{CampaignId: "1", CampaignName: "Brand search", Day: day, Currency: "USD", Spend: "8"})
	older := spendRow(t, "1", day, "7")
	sendSpend(t, client, older)

	// test writes: each change of the reading is the operation under test
	on, err := client.AdSpendReadingsTurnOn(ctx, externalapi.AdSpendReadingsTurnOnParams{ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AdSpendReadingStateHistory, on.Reading.Value.State)
	env.PerformEnqueuedJobs(t, adspendreadings.ReadArgs{})

	waits, err := client.AdSpendReadingsGet(ctx, externalapi.AdSpendReadingsGetParams{ConnectionID: connection})
	require.NoError(t, err)
	require.Equal(t, externalapi.AdSpendReadingStateOverlap, waits.Reading.Value.State)
	assert.Equal(t, []externalapi.AdSpendOrigin{externalapi.AdSpendOriginAPI},
		lo.Map(waits.Reading.Value.Overlap, func(o externalapi.AdSpendOverlap, _ int) externalapi.AdSpendOrigin { return o.Origin }))
	// test writes: a read asked for while a choice is awaited is the refusal under test
	_, err = client.AdSpendReadingsRead(ctx, externalapi.AdSpendReadingsReadParams{ConnectionID: connection})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	settle := func(places ...externalapi.AdSpendPlace) error {
		// test writes: each change of the reading is the operation under test
		_, err := client.AdSpendReadingsSettleOverlap(ctx, &externalapi.SettleAdSpendOverlapInput{Places: places, Choice: externalapi.AdSpendOverlapChoiceReplace},
			externalapi.AdSpendReadingsSettleOverlapParams{ConnectionID: connection})
		return err
	}
	noAccount := externalapi.AdSpendPlace{Origin: externalapi.AdSpendOriginAPI, AccountID: externalapi.NilAdPlatformID{Null: true}}
	testhelper.ExternalRefusal(t, settle(noAccount), http.StatusConflict)
	shown := lo.Map(waits.Reading.Value.Overlap, func(o externalapi.AdSpendOverlap, _ int) externalapi.AdSpendPlace {
		return externalapi.AdSpendPlace{Origin: o.Origin, AccountID: externalapi.NilAdPlatformID{Value: externalapi.AdPlatformID(o.AccountID.Value), Null: o.AccountID.Null}}
	})
	require.NoError(t, settle(shown...))
	env.PerformEnqueuedJobs(t, adspendreadings.ReadArgs{})

	recent := lo.Filter(listedSpend(t, client, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) bool { return r.Day.Equal(older.Day) })
	assert.Equal(t, []externalapi.AdSpendOrigin{externalapi.AdSpendOriginConnection},
		lo.Map(recent, func(r externalapi.AdSpendResource, _ int) externalapi.AdSpendOrigin { return r.Origin }))
	runs, err := client.AdSpendReadingsListSyncRuns(ctx, externalapi.AdSpendReadingsListSyncRunsParams{ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, []externalapi.SyncRunState{externalapi.SyncRunStateSucceeded},
		lo.Map(runs.Items, func(r externalapi.SyncRun, _ int) externalapi.SyncRunState { return r.RunState }))

	// test writes: each change of the reading is the operation under test
	off, err := client.AdSpendReadingsTurnOff(ctx, externalapi.AdSpendReadingsTurnOffParams{ConnectionID: connection})
	require.NoError(t, err)
	assert.True(t, off.Reading.Null)
}

// A token that may write integrations and has no scope of ad spend may not have spend written, or deleted, for it,
// nor read the reading, which names campaigns.
func TestAScriptWithoutTheScopeOfAdSpendReachesNoReading(t *testing.T) {
	env, _ := adPlatformEnv(t)
	connection := connectAds(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	// test writes: the refusal is what is under test
	_, err := client.AdSpendReadingsTurnOn(t.Context(), externalapi.AdSpendReadingsTurnOnParams{ConnectionID: connection})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = client.AdSpendReadingsGet(t.Context(), externalapi.AdSpendReadingsGetParams{ConnectionID: connection})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
