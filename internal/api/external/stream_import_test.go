package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// connectImportStore authorizes an account of testhelper.ImportStore in Acme.
func connectImportStore(t *testing.T, env *testhelper.TestEnv) externalapi.EntityID {
	t.Helper()
	// test writes: authorize the store the test imports from.
	account, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite).ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		ProviderID: testhelper.ImportStore{}.Manifest().GetProviderId(), Name: "Store",
		Authorization: externalapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return account.Response.ID
}

func importSettingsOf(stream string) *externalapi.SetStreamImportInput {
	in := &externalapi.SetStreamImportInput{SyncMode: "backfill", Parameters: externalapi.ImportStreamParameters{}}
	if stream == testhelper.ImportStoreCustomers {
		in.Parameters = externalapi.ImportStreamParameters{"group": "members"}
		in.Mode = externalapi.NewOptCustomerImportMode(externalapi.CustomerImportModeAll)
	}
	return in
}

// importKind is a kind of import and the scopes a token takes it with.
type importKind struct {
	stream string
	scopes []apitokens.Scope
	want   externalapi.StreamImportProgress
}

func importKinds() []importKind {
	return []importKind{
		{testhelper.ImportStoreCustomers, []apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport}, externalapi.StreamImportProgress{Created: 1, Updated: 2}},
		{testhelper.ImportStoreEvents, []apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite}, externalapi.StreamImportProgress{Created: 1}},
		{testhelper.ImportStoreOrders, []apitokens.Scope{apitokens.ScopeIntegrationsWrite}, externalapi.StreamImportProgress{Processed: 1}},
	}
}

func TestAScriptStartsAnImportAndReadsItsResult(t *testing.T) {
	for _, kind := range importKinds() {
		t.Run(kind.stream, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
			ctx := t.Context()
			client := env.ExternalScoped(t, kind.scopes...)
			connection := connectImportStore(t, env)
			// test writes: configure and start the import under test.
			saved, err := client.StreamImportsUpdate(ctx, importSettingsOf(kind.stream), externalapi.StreamImportsUpdateParams{ConnectionID: connection, StreamID: kind.stream})
			require.NoError(t, err)
			assert.Equal(t, externalapi.StreamImportStateIdle, saved.State)

			start := externalapi.StreamImportsStartParams{ConnectionID: connection, StreamID: kind.stream, IdempotencyKey: externalapi.NewOptString("start-" + kind.stream)}
			started, err := client.StreamImportsStart(ctx, start)
			require.NoError(t, err)
			assert.Equal(t, externalapi.StreamImportStateRunning, started.State)
			_, err = client.StreamImportsStart(ctx, externalapi.StreamImportsStartParams{ConnectionID: connection, StreamID: kind.stream})
			testhelper.ExternalRefusal(t, err, http.StatusConflict)

			env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
			done, err := client.StreamImportsGet(ctx, externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: kind.stream})
			require.NoError(t, err)
			assert.Equal(t, externalapi.StreamImportStateComplete, done.State)
			assert.Equal(t, kind.want, done.Progress)

			runs, err := client.StreamImportsListSyncRuns(ctx, externalapi.StreamImportsListSyncRunsParams{ConnectionID: connection, StreamID: kind.stream})
			require.NoError(t, err)
			listed := lo.Map(runs.Items, func(run externalapi.SyncRun, _ int) externalapi.StreamImportProgress {
				assert.Equal(t, externalapi.SyncRunKindImport, run.Kind)
				assert.Equal(t, externalapi.SyncRunStateSucceeded, run.RunState)
				return run.Counts
			})
			assert.Equal(t, []externalapi.StreamImportProgress{kind.want}, listed)

			replayed, err := client.StreamImportsStart(ctx, start)
			require.NoError(t, err)
			assert.Equal(t, started, replayed, "a repeat with the same key gets the first answer")
			after, err := client.StreamImportsGet(ctx, externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: kind.stream})
			require.NoError(t, err)
			assert.Equal(t, done, after, "and starts nothing")
		})
	}
}

func TestAnImportTakesTheScopesOfItsKind(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	ctx := t.Context()
	connection := connectImportStore(t, env)
	// A stream the Provider no longer offers takes the scopes of every kind.
	const gone = "gone"
	// The scopes a token holds, and the kinds of import they do not reach.
	for name, token := range map[string]struct {
		scopes  []apitokens.Scope
		refused []string
	}{
		"reading integrations": {[]apitokens.Scope{apitokens.ScopeIntegrationsRead}, []string{testhelper.ImportStoreCustomers, testhelper.ImportStoreEvents, testhelper.ImportStoreOrders, gone}},
		"writing integrations": {[]apitokens.Scope{apitokens.ScopeIntegrationsWrite}, []string{testhelper.ImportStoreCustomers, testhelper.ImportStoreEvents, gone}},
		"importing contacts":   {[]apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport}, []string{testhelper.ImportStoreEvents, gone}},
		"writing events":       {[]apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite}, []string{testhelper.ImportStoreCustomers, gone}},
	} {
		client := env.ExternalScoped(t, token.scopes...)
		for _, stream := range token.refused {
			t.Run(name+" "+stream, func(t *testing.T) {
				at := externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: stream}
				_, err := client.StreamImportsGet(ctx, at)
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
				_, err = client.StreamImportsUpdate(ctx, importSettingsOf(stream), externalapi.StreamImportsUpdateParams(at))
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
				_, err = client.StreamImportsStart(ctx, externalapi.StreamImportsStartParams{ConnectionID: connection, StreamID: stream})
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
				_, err = client.StreamImportsPause(ctx, externalapi.StreamImportsPauseParams{ConnectionID: connection, StreamID: stream})
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
				_, err = client.StreamImportsResume(ctx, externalapi.StreamImportsResumeParams{ConnectionID: connection, StreamID: stream})
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
				_, err = client.StreamImportsListSyncRuns(ctx, externalapi.StreamImportsListSyncRunsParams{ConnectionID: connection, StreamID: stream})
				testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			})
		}
	}
}

func TestAScriptPausesAndResumesAnImportStartedInTheFrontend(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	ctx := t.Context()
	connection := connectImportStore(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	frontend := siteapi.SiteStreamImportsStartParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: siteapi.EntityID(connection), StreamID: testhelper.ImportStoreEvents,
	}
	// test writes: a Member configures and starts the import in the frontend.
	_, err := owner.SiteStreamImportsUpdate(ctx, &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}},
		siteapi.SiteStreamImportsUpdateParams(frontend))
	require.NoError(t, err)
	// test writes: the run the script pauses is started in the frontend.
	_, err = owner.SiteStreamImportsStart(ctx, frontend)
	require.NoError(t, err)

	at := externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: testhelper.ImportStoreEvents}
	running, err := client.StreamImportsGet(ctx, at)
	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateRunning, running.State)
	// test writes: the pause and the resume under test.
	paused, err := client.StreamImportsPause(ctx, externalapi.StreamImportsPauseParams{ConnectionID: connection, StreamID: testhelper.ImportStoreEvents})
	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStatePaused, paused.State)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	still, err := client.StreamImportsGet(ctx, at)
	require.NoError(t, err)
	assert.Equal(t, paused, still)

	resumed, err := client.StreamImportsResume(ctx, externalapi.StreamImportsResumeParams{ConnectionID: connection, StreamID: testhelper.ImportStoreEvents})
	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateRunning, resumed.State)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	done, err := client.StreamImportsGet(ctx, at)
	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateComplete, done.State)
}

// A store's record that a customer subscribed lifts neither their opt-out nor a Suppression
// (ADR 0339).
func TestAnImportLiftsNoUnsubscribeOrSuppression(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	ctx := t.Context()
	connection := connectImportStore(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	reader := env.ExternalAnchor(t)
	refusals := func(email string) []any {
		t.Helper()
		state, err := reader.DestinationLookupsCreate(ctx, &externalapi.LookupDestinationInput{Destination: email})
		require.NoError(t, err)
		return []any{state.Unsubscribes, state.Suppression}
	}
	unsubscribed, suppressed := refusals(fixtures.ContactUnsubscribedEverythingEmail), refusals(fixtures.ContactBouncedEmail)
	at := externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: testhelper.ImportStoreCustomers}
	// test writes: the import under test.
	_, err := client.StreamImportsUpdate(ctx, importSettingsOf(at.StreamID), externalapi.StreamImportsUpdateParams(at))
	require.NoError(t, err)
	_, err = client.StreamImportsStart(ctx, externalapi.StreamImportsStartParams{ConnectionID: connection, StreamID: at.StreamID})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	done, err := client.StreamImportsGet(ctx, at)
	require.NoError(t, err)
	require.Equal(t, int64(2), done.Progress.Updated)
	assert.Equal(t, unsubscribed, refusals(fixtures.ContactUnsubscribedEverythingEmail))
	assert.Equal(t, suppressed, refusals(fixtures.ContactBouncedEmail))
}

// The scopes of every kind reach a stream the Provider no longer offers.
func TestAScriptReadsAnImportTheProviderNoLongerOffers(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	connection := connectImportStore(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport, apitokens.ScopeEventsWrite)

	read, err := client.StreamImportsGet(t.Context(), externalapi.StreamImportsGetParams{ConnectionID: connection, StreamID: "gone"})

	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateIdle, read.State)
}

// A merge patch keeps the fields it leaves out (RFC 7396).
func TestSavingAnImportKeepsTheModeAndFieldsLeftOut(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	ctx := t.Context()
	connection := connectImportStore(t, env)
	client := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	at := externalapi.StreamImportsUpdateParams{ConnectionID: connection, StreamID: testhelper.ImportStoreCustomers}
	in := importSettingsOf(at.StreamID)
	in.Mode = externalapi.NewOptCustomerImportMode(externalapi.CustomerImportModeManual)
	in.Fields = []string{"email"}
	// test writes: the saves under test.
	_, err := client.StreamImportsUpdate(ctx, in, at)
	require.NoError(t, err)
	in.Mode, in.Fields = externalapi.OptCustomerImportMode{}, nil
	saved, err := client.StreamImportsUpdate(ctx, in, at)
	require.NoError(t, err)
	assert.Equal(t, externalapi.CustomerImportModeManual, saved.Mode)
	assert.Equal(t, []string{"email"}, saved.Fields)
}
