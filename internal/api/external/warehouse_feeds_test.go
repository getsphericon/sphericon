package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const feedDatabase = "reports"

// connectReports connects the customer's database to Acme.
func connectReports(t *testing.T, client *externalapi.Client) externalapi.EntityID {
	t.Helper()
	// test writes: a Connection's settings are sealed by the operation, so no fixture row has them
	account, err := client.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		ProviderID: integrationstest.WarehouseID, Name: "Reports",
		Authorization: externalapi.ConnectionSettings{"database": feedDatabase, "password": "fixture-warehouse-password"},
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return account.Response.ID
}

// feedOperation is one change of a feed, through the API and as the frontend makes it.
type feedOperation struct {
	name     string
	script   func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error)
	frontend func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error)
}

// feedOperations are all of them, in an order a Connection without a feed takes.
func feedOperations(id externalapi.EntityID) []feedOperation {
	workspace, connection := testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.EntityID(id)
	return []feedOperation{
		{"turn on", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsTurnOn(ctx, &externalapi.TurnOnWarehouseFeedInput{Interval: externalapi.WarehouseFeedInterval3h}, externalapi.WarehouseFeedsTurnOnParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsTurnOn(ctx, &siteapi.SiteTurnOnWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval3h}, siteapi.SiteWarehouseFeedsTurnOnParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"load now", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsLoad(ctx, externalapi.WarehouseFeedsLoadParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsLoad(ctx, siteapi.SiteWarehouseFeedsLoadParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"change the interval", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsUpdate(ctx, &externalapi.UpdateWarehouseFeedInput{Interval: externalapi.WarehouseFeedInterval30m}, externalapi.WarehouseFeedsUpdateParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsUpdate(ctx, &siteapi.SiteUpdateWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval30m}, siteapi.SiteWarehouseFeedsUpdateParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"pause", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsPause(ctx, externalapi.WarehouseFeedsPauseParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsPause(ctx, siteapi.SiteWarehouseFeedsPauseParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"resume", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsResume(ctx, externalapi.WarehouseFeedsResumeParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsResume(ctx, siteapi.SiteWarehouseFeedsResumeParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"start over", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsStartOver(ctx, externalapi.WarehouseFeedsStartOverParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsStartOver(ctx, siteapi.SiteWarehouseFeedsStartOverParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"turn off", func(ctx context.Context, client *externalapi.Client) (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.WarehouseFeedsTurnOff(ctx, externalapi.WarehouseFeedsTurnOffParams{ConnectionID: id})
		}, func(ctx context.Context, client *siteapi.Client) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsTurnOff(ctx, siteapi.SiteWarehouseFeedsTurnOffParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
	}
}

func TestAScriptRunsAWarehouseFeed(t *testing.T) {
	database := &integrationstest.Warehouse{}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithEmbeddedProvider(database.Provider()))
	ctx := t.Context()
	writer, reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite), env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	connection := connectReports(t, writer)
	read := func() externalapi.NilWarehouseFeedSettings {
		state, err := reader.WarehouseFeedsGet(ctx, externalapi.WarehouseFeedsGetParams{ConnectionID: connection})
		require.NoError(t, err)
		return state.Feed
	}
	assert.True(t, read().Null)

	answered := map[string]func(feed externalapi.NilWarehouseFeedSettings){
		"turn on": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.True(t, feed.Value.Loading)
			assert.Equal(t, externalapi.WarehouseFeedInterval3h, feed.Value.Interval)
		},
		"load now": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.True(t, feed.Value.Loading)
		},
		"change the interval": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.Equal(t, externalapi.WarehouseFeedInterval30m, feed.Value.Interval)
		},
		"pause": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.Equal(t, externalapi.WarehouseFeedStatePaused, feed.Value.State)
		},
		"resume": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.Equal(t, externalapi.WarehouseFeedStateRunning, feed.Value.State)
		},
		"start over": func(feed externalapi.NilWarehouseFeedSettings) {
			for _, table := range feed.Value.Tables {
				assert.Equal(t, externalapi.WarehouseFeedLoadStateAgain, table.State, table.Name)
				assert.Equal(t, externalapi.WarehouseFeedStartOverReasonByHand, table.StartOverReason.Value, table.Name)
			}
		},
		"turn off": func(feed externalapi.NilWarehouseFeedSettings) {
			assert.True(t, feed.Null)
			assert.NotEmpty(t, database.Database(feedDatabase).Rows("events"), "the customer keeps the tables")
		},
	}
	loaded := map[string]func(){
		"turn on": func() {
			assert.NotEmpty(t, database.Database(feedDatabase).Rows("events"))
		},
		"load now": func() {
			runs, err := writer.WarehouseFeedsListSyncRuns(ctx, externalapi.WarehouseFeedsListSyncRunsParams{ConnectionID: connection, Table: externalapi.WarehouseFeedTableNameEvents})
			require.NoError(t, err)
			latest, found := lo.First(runs.Items)
			require.True(t, found)
			assert.Equal(t, externalapi.SyncRunKindWarehouseFeed, latest.Kind)
			assert.Equal(t, externalapi.SyncRunStateSucceeded, latest.RunState)
		},
		"start over": func() {
			for _, table := range read().Value.Tables {
				assert.Equal(t, externalapi.WarehouseFeedLoadStateFollowing, table.State, table.Name)
				assert.True(t, table.StartOverReason.Null, table.Name)
			}
		},
	}
	for _, operation := range feedOperations(connection) {
		_, err := operation.script(ctx, reader)
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, operation.name)

		// test writes: the operation under test, on the feed the one before it left
		changed, err := operation.script(ctx, writer)
		require.NoError(t, err, operation.name)
		assert.Equal(t, changed.Feed, read(), operation.name)
		answered[operation.name](changed.Feed)
		env.PerformEnqueuedJobs(t, warehousefeeds.LoadArgs{})
		assert.False(t, read().Value.Loading, operation.name)
		lo.ValueOr(loaded, operation.name, func() {})()
	}
}

func TestAScriptIsRefusedAWarehouseFeedAsAMemberIs(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider((&integrationstest.Warehouse{}).Provider()))
	ctx := t.Context()
	client, owner := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite), env.SiteActor(t, fixtures.OwnerJohnEmail)
	connection := connectReports(t, client)
	operations := map[string]feedOperation{}
	for _, operation := range feedOperations(connection) {
		operations[operation.name] = operation
	}
	refused := func(name string) {
		_, err := operations[name].script(ctx, client)
		problem := testhelper.ExternalRefusal(t, err, http.StatusConflict, name)
		_, err = operations[name].frontend(ctx, owner)
		page := testhelper.SiteRefusal(t, err, http.StatusConflict, name)
		assert.NotEmpty(t, problem.Detail.Value, name)
		assert.Equal(t, testhelper.SiteMessage(page), problem.Detail.Value, name)
	}
	do := func(name string) {
		// test writes: the state whose refusals are the subject
		_, err := operations[name].script(ctx, client)
		require.NoError(t, err, name)
	}

	for _, name := range []string{"load now", "change the interval", "pause", "resume", "start over", "turn off"} {
		refused(name)
	}
	do("turn on")
	refused("turn on")
	do("pause")
	refused("load now")
	refused("start over")
	do("resume")
	// test writes: a paused Connection, whose feed is paused with it
	_, err := client.ConnectionsPause(ctx, externalapi.ConnectionsPauseParams{ConnectionID: connection})
	require.NoError(t, err)
	refused("load now")
	refused("start over")
	refused("resume")
}
