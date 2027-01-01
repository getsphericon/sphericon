package external_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// importStore is the application with testhelper.ImportStore, whose accounts in Relay are one per state
// of their streams (fixtures), and a client of a Relay token with exactly scopes.
func importStore(t *testing.T, scopes ...apitokens.Scope) (*testhelper.TestEnv, *externalapi.Client) {
	t.Helper()
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, scopes...))
	return env, c
}

func importSettingsOf(stream string) *externalapi.SetStreamImportInput {
	in := &externalapi.SetStreamImportInput{SyncMode: "backfill", Parameters: externalapi.ImportStreamParameters{}}
	if stream == testhelper.ImportStoreCustomers {
		in.Parameters = externalapi.ImportStreamParameters{"group": "members"}
		in.Mode = externalapi.NewOptCustomerImportMode(externalapi.CustomerImportModeAll)
	}
	return in
}

func storedImportStream(t *testing.T, env *testhelper.TestEnv, connection int64, stream string) *ent.ConnectionImportStream {
	t.Helper()
	row, err := env.Unscoped.ConnectionImportStream.Query().
		Where(connectionimportstream.ConnectionID(connection), connectionimportstream.StreamID(stream)).Only(t.Context())
	require.NoError(t, err)
	return row
}

// importKind is a kind of import and the scopes a token takes it with.
type importKind struct {
	stream string
	scopes []apitokens.Scope
	want   externalapi.StreamImportProgress
	// mode is the Contact mode a save keeps, which orders have none of.
	mode string
}

func importKinds() []importKind {
	return []importKind{
		{testhelper.ImportStoreCustomers, []apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport}, externalapi.StreamImportProgress{Created: 1, Updated: 2}, "all"},
		{testhelper.ImportStoreEvents, []apitokens.Scope{apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite}, externalapi.StreamImportProgress{Created: 1}, "all"},
		{testhelper.ImportStoreOrders, []apitokens.Scope{apitokens.ScopeIntegrationsWrite}, externalapi.StreamImportProgress{Processed: 1}, ""},
	}
}

func TestAScriptConfiguresAnImport(t *testing.T) {
	for _, kind := range importKinds() {
		t.Run(kind.stream, func(t *testing.T) {
			env, client := importStore(t, kind.scopes...)
			params := externalapi.StreamImportsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionRelayFreshStoreID), StreamID: kind.stream}
			form := importSettingsOf(kind.stream)

			saved, err := client.StreamImportsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, externalapi.StreamImportStateIdle, saved.State)
			stored := storedImportStream(t, env, fixtures.ConnectionRelayFreshStoreID, kind.stream)
			assert.Equal(t, form.SyncMode, stored.Settings.SyncMode)
			assert.Equal(t, map[string]string(form.Parameters), stored.Settings.Parameters)
			assert.Equal(t, kind.mode, string(stored.Settings.Mode))
		})
	}
}

// A started import reads the store's pages in the background and records its run.
func TestAScriptStartsAnImport(t *testing.T) {
	for _, kind := range importKinds() {
		t.Run(kind.stream, func(t *testing.T) {
			env, client := importStore(t, kind.scopes...)
			params := externalapi.StreamImportsStartParams{ConnectionID: entityIDString(fixtures.ConnectionRelayStoreID), StreamID: kind.stream}

			started, err := client.StreamImportsStart(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, externalapi.StreamImportStateRunning, started.State)
			env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
			stored := storedImportStream(t, env, fixtures.ConnectionRelayStoreID, kind.stream)
			assert.Equal(t, importstream.Complete, stored.ImportState)
			assert.Equal(t, kind.want.Created, stored.Progress.Created)
			assert.Equal(t, kind.want.Updated, stored.Progress.Updated)
			assert.Equal(t, kind.want.Processed, stored.Progress.Processed)
			runs := env.Unscoped.ConnectionSyncRun.Query().
				Where(connectionsyncrun.ConnectionID(fixtures.ConnectionRelayStoreID), connectionsyncrun.StreamID(kind.stream)).AllX(t.Context())
			recorded := lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) string {
				return fmt.Sprintf("%s %s: %d created, %d updated, %d processed", run.Kind, run.RunState, run.Created, run.Updated, run.Processed)
			})
			want := fmt.Sprintf("import succeeded: %d created, %d updated, %d processed", kind.want.Created, kind.want.Updated, kind.want.Processed)
			assert.Equal(t, []string{want}, recorded)
		})
	}
}

func TestAScriptCannotStartARunningImport(t *testing.T) {
	env, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite)
	params := externalapi.StreamImportsStartParams{ConnectionID: entityIDString(fixtures.ConnectionRelayBusyStoreID), StreamID: testhelper.ImportStoreEvents}

	_, err := client.StreamImportsStart(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored := storedImportStream(t, env, fixtures.ConnectionRelayBusyStoreID, testhelper.ImportStoreEvents)
	assert.Equal(t, importstream.InProgress, stored.ImportState)
	queued := env.JobSchedules(t, connections.StreamReadArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestAScriptReadsAnImportsResult(t *testing.T) {
	_, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	params := externalapi.StreamImportsGetParams{ConnectionID: entityIDString(fixtures.ConnectionRelayReadStoreID), StreamID: testhelper.ImportStoreCustomers}

	done, err := client.StreamImportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateComplete, done.State)
	assert.Equal(t, externalapi.StreamImportProgress{Created: 1, Updated: 2}, done.Progress)
}

func TestAScriptListsAnImportsRuns(t *testing.T) {
	_, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	params := externalapi.StreamImportsListSyncRunsParams{ConnectionID: entityIDString(fixtures.ConnectionRelayReadStoreID), StreamID: testhelper.ImportStoreCustomers}

	runs, err := client.StreamImportsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(runs.Items, func(run externalapi.SyncRun, _ int) externalapi.SyncRunKind { return run.Kind })
	require.Equal(t, []externalapi.SyncRunKind{externalapi.SyncRunKindImport}, kinds)
	assert.Equal(t, externalapi.SyncRunStateSucceeded, runs.Items[0].RunState)
	assert.Equal(t, externalapi.StreamImportProgress{Created: 1, Updated: 2}, runs.Items[0].Counts)
}

func TestAnImportTakesTheScopesOfItsKind(t *testing.T) {
	// A stream the Provider no longer offers takes the scopes of every kind.
	const gone = "gone"
	operations := map[string]func(context.Context, *externalapi.Client, externalapi.StreamImportsGetParams) error{
		"read": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsGet(ctx, at)
			return err
		},
		"save": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsUpdate(ctx, importSettingsOf(at.StreamID), externalapi.StreamImportsUpdateParams(at))
			return err
		},
		"start": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsStart(ctx, externalapi.StreamImportsStartParams{ConnectionID: at.ConnectionID, StreamID: at.StreamID})
			return err
		},
		"pause": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsPause(ctx, externalapi.StreamImportsPauseParams{ConnectionID: at.ConnectionID, StreamID: at.StreamID})
			return err
		},
		"resume": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsResume(ctx, externalapi.StreamImportsResumeParams{ConnectionID: at.ConnectionID, StreamID: at.StreamID})
			return err
		},
		"list runs": func(ctx context.Context, c *externalapi.Client, at externalapi.StreamImportsGetParams) error {
			_, err := c.StreamImportsListSyncRuns(ctx, externalapi.StreamImportsListSyncRunsParams{ConnectionID: at.ConnectionID, StreamID: at.StreamID})
			return err
		},
	}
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
		for _, stream := range token.refused {
			for operation, call := range operations {
				t.Run(name+" "+stream+" "+operation, func(t *testing.T) {
					env, client := importStore(t, token.scopes...)
					at := externalapi.StreamImportsGetParams{ConnectionID: entityIDString(fixtures.ConnectionRelayFreshStoreID), StreamID: stream}

					err := call(t.Context(), client, at)

					testhelper.ExternalRefusal(t, err, http.StatusForbidden)
					saved := env.Unscoped.ConnectionImportStream.Query().
						Where(connectionimportstream.ConnectionID(fixtures.ConnectionRelayFreshStoreID)).IDsX(t.Context())
					assert.Empty(t, saved)
					queued := env.JobSchedules(t, connections.StreamReadArgs{}.Kind())
					assert.Empty(t, queued)
				})
			}
		}
	}
}

// The scopes of every kind reach a stream the Provider no longer offers.
func TestAScriptReadsAnImportTheProviderNoLongerOffers(t *testing.T) {
	_, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport, apitokens.ScopeEventsWrite)
	params := externalapi.StreamImportsGetParams{ConnectionID: entityIDString(fixtures.ConnectionRelayFreshStoreID), StreamID: "gone"}

	read, err := client.StreamImportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateIdle, read.State)
}

func TestAScriptPausesARunningImport(t *testing.T) {
	env, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite)
	params := externalapi.StreamImportsPauseParams{ConnectionID: entityIDString(fixtures.ConnectionRelayBusyStoreID), StreamID: testhelper.ImportStoreEvents}

	paused, err := client.StreamImportsPause(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStatePaused, paused.State)
	stored := storedImportStream(t, env, fixtures.ConnectionRelayBusyStoreID, testhelper.ImportStoreEvents)
	assert.Equal(t, importstream.Paused, stored.ImportState)
}

// Fixtures: the history import of ConnectionRelayHeldStore is paused, with a read still queued.
func TestAPausedImportsQueuedReadImportsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	env.EnqueueJob(t, connections.StreamReadArgs{
		WorkspaceID: fixtures.RelayID, ConnectionID: fixtures.ConnectionRelayHeldStoreID, StreamID: testhelper.ImportStoreEvents,
	})

	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})

	stored := storedImportStream(t, env, fixtures.ConnectionRelayHeldStoreID, testhelper.ImportStoreEvents)
	assert.Equal(t, importstream.Paused, stored.ImportState)
	assert.Zero(t, stored.Progress.Created)
	recorded := env.StoredEvents(t, "Store Visited")
	assert.Empty(t, recorded)
}

func TestAScriptResumesAPausedImport(t *testing.T) {
	env, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeEventsWrite)
	params := externalapi.StreamImportsResumeParams{ConnectionID: entityIDString(fixtures.ConnectionRelayHeldStoreID), StreamID: testhelper.ImportStoreEvents}

	resumed, err := client.StreamImportsResume(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.StreamImportStateRunning, resumed.State)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	stored := storedImportStream(t, env, fixtures.ConnectionRelayHeldStoreID, testhelper.ImportStoreEvents)
	assert.Equal(t, importstream.Complete, stored.ImportState)
	// The paused run itself is continued, and no other takes its place.
	runs := env.Unscoped.ConnectionSyncRun.Query().
		Where(connectionsyncrun.ConnectionID(fixtures.ConnectionRelayHeldStoreID)).AllX(t.Context())
	continued := lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) string { return fmt.Sprintf("%d %s", run.ID, run.RunState) })
	assert.Equal(t, []string{fmt.Sprintf("%d succeeded", fixtures.SyncRunRelayHeldID)}, continued)
}

// A store's record that a customer subscribed lifts neither their opt-out nor a Suppression
// (ADR 0339).
func TestAnImportLiftsNoUnsubscribeOrSuppression(t *testing.T) {
	env, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	params := externalapi.StreamImportsStartParams{ConnectionID: entityIDString(fixtures.ConnectionRelayStoreID), StreamID: testhelper.ImportStoreCustomers}
	optOuts := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.RelayID))
	suppressions := env.Unscoped.Suppression.Query().Where(suppression.WorkspaceID(fixtures.RelayID))

	_, err := client.StreamImportsStart(t.Context(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	stored := storedImportStream(t, env, fixtures.ConnectionRelayStoreID, testhelper.ImportStoreCustomers)
	require.Equal(t, int64(2), stored.Progress.Updated)
	optedOut := lo.Map(optOuts.AllX(t.Context()), func(u *ent.Unsubscribe, _ int) string { return u.Destination })
	assert.Equal(t, []string{fixtures.ContactUnsubscribedEverythingEmail}, optedOut)
	suppressed := lo.Map(suppressions.AllX(t.Context()), func(s *ent.Suppression, _ int) string {
		return fmt.Sprintf("%s of contact %d, %s, lifted %t", s.Destination, lo.FromPtr(s.ContactID), s.Reason, s.LiftedAt != nil)
	})
	assert.Equal(t, []string{"ethan.data@codebasics.dev of contact 4830002, bounce, lifted false"}, suppressed)
}

// A merge patch keeps the fields it leaves out (RFC 7396).
func TestSavingAnImportKeepsTheModeAndFieldsLeftOut(t *testing.T) {
	env, client := importStore(t, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport)
	params := externalapi.StreamImportsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionRelayManualStoreID), StreamID: testhelper.ImportStoreCustomers}
	form := &externalapi.SetStreamImportInput{SyncMode: "backfill", Parameters: externalapi.ImportStreamParameters{"group": "guests"}}

	saved, err := client.StreamImportsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.CustomerImportModeManual, saved.Mode)
	assert.Equal(t, []string{"email"}, saved.Fields)
	stored := storedImportStream(t, env, fixtures.ConnectionRelayManualStoreID, testhelper.ImportStoreCustomers)
	assert.Equal(t, map[string]string{"group": "guests"}, stored.Settings.Parameters)
	assert.Equal(t, []string{"email"}, stored.Settings.Fields)
}
