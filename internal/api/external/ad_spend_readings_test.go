package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Each test starts from one reading of Adspend (fixtures/ad_spend_readings.yml).
func adPlatformEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	platform := &integrationstest.AdPlatform{}
	return testhelper.Setup(t, testhelper.WithEmbeddedProvider(platform.Provider()), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(integrationstest.AdPlatformID): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
	}))
}

// adspendClient is the script of Adspend that reads ad spend and manages integrations.
func adspendClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdspendID,
		apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite))
}

// adSpendReadsQueued are the readings that a page is queued for.
func adSpendReadsQueued(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return lo.Map(env.JobRowsOf(t, adspendreadings.ReadArgs{}.Kind()), func(row *rivertype.JobRow, _ int) int64 {
		var args adspendreadings.ReadArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.ReadingID
	})
}

// adspendPlacesThatWait are the places the Waiting reading asks about.
func adspendPlacesThatWait() []externalapi.AdSpendPlace {
	return []externalapi.AdSpendPlace{
		{Origin: externalapi.AdSpendOriginManual, AccountID: externalapi.NilAdPlatformID{Null: true}},
		{Origin: externalapi.AdSpendOriginFile, AccountID: externalapi.NewNilAdPlatformID("act-2")},
	}
}

func TestExternalAdSpendReadingsTurnOnQueuesTheHistory(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	params := externalapi.AdSpendReadingsTurnOnParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendOffID)}

	// test writes: turning the reading on is the operation under test
	got, err := c.AdSpendReadingsTurnOn(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AdSpendReadingStateHistory, got.Reading.Value.State)
	stored, err := env.Unscoped.AdSpendReading.Query().Where(adspendreading.ConnectionID(fixtures.ConnectionAdspendOffID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AdspendID), stored.WorkspaceID)
	queued := adSpendReadsQueued(t, env)
	assert.Equal(t, []int64{stored.ID}, queued)
}

func TestExternalAdSpendReadingsGetNamesThePlacesThatWait(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	params := externalapi.AdSpendReadingsGetParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendWaitingID)}

	got, err := c.AdSpendReadingsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AdSpendReadingStateOverlap, got.Reading.Value.State)
	assert.Equal(t, []externalapi.AdSpendOverlap{
		{Origin: externalapi.AdSpendOriginFile, AccountID: externalapi.NewNilString("act-2"), Campaigns: []string{"Abroad"}},
		{Origin: externalapi.AdSpendOriginManual, AccountID: externalapi.NilString{Null: true}, Campaigns: []string{"Autumn"}},
	}, got.Reading.Value.Overlap)
}

func TestExternalAdSpendReadingsReadIsRefusedWhileAChoiceIsAwaited(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	params := externalapi.AdSpendReadingsReadParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendWaitingID)}
	before := env.Unscoped.AdSpendReading.GetX(t.Context(), fixtures.AdSpendReadingAdspendWaitingID).String()

	// test writes: the refusal of the read is under test
	_, err := c.AdSpendReadingsRead(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after := env.Unscoped.AdSpendReading.GetX(t.Context(), fixtures.AdSpendReadingAdspendWaitingID).String()
	assert.Equal(t, before, after)
	queued := adSpendReadsQueued(t, env)
	assert.Empty(t, queued)
}

func TestExternalAdSpendReadingsSettleOverlapIsRefusedForPlacesThatDoNotWait(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	form := &externalapi.SettleAdSpendOverlapInput{
		Places: []externalapi.AdSpendPlace{{Origin: externalapi.AdSpendOriginAPI, AccountID: externalapi.NilAdPlatformID{Null: true}}},
		Choice: externalapi.AdSpendOverlapChoiceReplace,
	}
	params := externalapi.AdSpendReadingsSettleOverlapParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendWaitingID)}
	before := env.Unscoped.AdSpendReading.GetX(t.Context(), fixtures.AdSpendReadingAdspendWaitingID).String()

	// test writes: the refusal of the choice is under test
	_, err := c.AdSpendReadingsSettleOverlap(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after := env.Unscoped.AdSpendReading.GetX(t.Context(), fixtures.AdSpendReadingAdspendWaitingID).String()
	assert.Equal(t, before, after)
}

func TestExternalAdSpendReadingsSettleOverlapGoesOnWithTheRead(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	form := &externalapi.SettleAdSpendOverlapInput{Places: adspendPlacesThatWait(), Choice: externalapi.AdSpendOverlapChoiceReplace}
	params := externalapi.AdSpendReadingsSettleOverlapParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendWaitingID)}

	// test writes: the choice is the operation under test
	got, err := c.AdSpendReadingsSettleOverlap(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AdSpendReadingStateHistory, got.Reading.Value.State)
	assert.Empty(t, got.Reading.Value.Overlap)
	stored := env.Unscoped.AdSpendReading.GetX(t.Context(), fixtures.AdSpendReadingAdspendWaitingID)
	assert.Equal(t, []adspendoverlap.Settled{
		{Origin: adspendorigin.API, Choice: adspendoverlap.Add},
		{Origin: adspendorigin.File, AccountID: "act-2", Choice: adspendoverlap.Replace}, {Origin: adspendorigin.Manual, Choice: adspendoverlap.Replace},
	}, stored.OverlapChoices)
}

func TestExternalAdSpendReadingsListSyncRunsNewestFirst(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	params := externalapi.AdSpendReadingsListSyncRunsParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendRestingID)}

	runs, err := c.AdSpendReadingsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	shown := lo.Map(runs.Items, func(r externalapi.SyncRun, _ int) lo.Tuple2[externalapi.EntityID, externalapi.SyncRunState] {
		return lo.T2(r.ID, r.RunState)
	})
	assert.Equal(t, []lo.Tuple2[externalapi.EntityID, externalapi.SyncRunState]{
		lo.T2(entityIDString(fixtures.SyncRunAdspendRestingLastID), externalapi.SyncRunStateSucceeded),
		lo.T2(entityIDString(fixtures.SyncRunAdspendRestingFailedID), externalapi.SyncRunStateFailed),
		lo.T2(entityIDString(fixtures.SyncRunAdspendRestingFirstID), externalapi.SyncRunStateSucceeded),
	}, shown)
}

func TestExternalAdSpendReadingsTurnOffEndsTheReading(t *testing.T) {
	env := adPlatformEnv(t)
	c := adspendClient(t, env)
	params := externalapi.AdSpendReadingsTurnOffParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendHalfwayID)}

	// test writes: turning the reading off is the operation under test
	got, err := c.AdSpendReadingsTurnOff(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Reading.Null)
	_, err = env.Unscoped.AdSpendReading.Get(t.Context(), fixtures.AdSpendReadingAdspendHalfwayID)
	assert.True(t, ent.IsNotFound(err), "the reading is gone: %v", err)
}

// A token that may write integrations and has no scope of ad spend may not have spend written, or deleted, for it.
func TestExternalAdSpendReadingsTurnOnNeedsTheScopeOfAdSpend(t *testing.T) {
	env := adPlatformEnv(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdspendID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))
	params := externalapi.AdSpendReadingsTurnOnParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendOffID)}

	// test writes: the refusal is what is under test
	_, err := c.AdSpendReadingsTurnOn(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	made, err := env.Unscoped.AdSpendReading.Query().Where(adspendreading.ConnectionID(fixtures.ConnectionAdspendOffID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, made)
}

// Nor read the reading, which names campaigns.
func TestExternalAdSpendReadingsGetNeedsTheScopeOfAdSpend(t *testing.T) {
	env := adPlatformEnv(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdspendID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))
	params := externalapi.AdSpendReadingsGetParams{ConnectionID: entityIDString(fixtures.ConnectionAdspendRestingID)}

	_, err := c.AdSpendReadingsGet(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
