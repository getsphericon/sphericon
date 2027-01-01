package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/warehousefeed"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// importingWarehouse is a database that people are imported from too.
type importingWarehouse struct {
	*warehouse

	// lacking, while set, is why the database does not take a feed.
	lacking *v1.Issue
}

func (w *importingWarehouse) Provider() integrations.Provider {
	people := &integrationstest.ChangingFeed{}
	provider := w.warehouse.Provider()
	provider.Manifest.DataSource = people.Manifest().GetDataSource()
	provider.Connection, provider.ImportStreams = w, people
	return provider
}

func (w *importingWarehouse) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	report, err := w.warehouse.CheckConnection(ctx, req)
	if err == nil && w.lacking != nil {
		lacking(w.lacking)(report)
	}
	return report, err
}

// feedAvailable is the answer of a check that asked about a feed the database takes.
var feedAvailable = []siteapi.ConnectionFeatureCheck{{
	Capability: siteapi.ProviderCapabilityWarehouseFeed, Availability: siteapi.ConnectionCheckStateAvailable,
}}

func TestSiteConnectionsCheckAsksAboutAFeedOnlyWhereThereIsOne(t *testing.T) {
	importing := func(w *warehouse) integrations.Provider { return (&importingWarehouse{warehouse: w}).Provider() }
	byKeys := func(w *warehouse) integrations.Provider {
		return (&keyedWarehouse{keyedFeed: keyedFeed{&integrationstest.KeyedFeed{}}, warehouse: w}).Provider()
	}
	for name, tc := range map[string]struct {
		provider   func(*warehouse) integrations.Provider
		connection int64
		want       []siteapi.ConnectionFeatureCheck
	}{
		"no feed yet":                 {importing, fixtures.ConnectionFeedlabBareID, []siteapi.ConnectionFeatureCheck{}},
		"a feed that runs":            {importing, fixtures.ConnectionFeedlabRestingID, feedAvailable},
		"a paused feed":               {importing, fixtures.ConnectionFeedlabPausedID, feedAvailable},
		"a feed that was turned off":  {importing, fixtures.ConnectionFeedlabOffID, []siteapi.ConnectionFeatureCheck{}},
		"keys without a feed":         {byKeys, fixtures.ConnectionFeedlabKeyedBareID, []siteapi.ConnectionFeatureCheck{}},
		"keys with a feed that runs":  {byKeys, fixtures.ConnectionFeedlabKeyedID, feedAvailable},
		"a database for nothing else": {(*warehouse).Provider, fixtures.ConnectionFeedlabBareID, feedAvailable},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnvOver(t, tc.provider)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			params := siteapi.SiteConnectionsCheckParams(feedParams(tc.connection))

			// test writes: the check is the operation under test
			report, err := faye.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, tc.want, report.Features)
		})
	}
}

func TestSiteConnectionsCheckNamesTheTablesOfSomebodyElse(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.database(t, fixtures.ConnectionFeedlabBareID).MakeTable("events")
	params := siteapi.SiteConnectionsCheckParams(feedParams(fixtures.ConnectionFeedlabBareID))

	// test writes: the check is the operation under test
	report, err := faye.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	foreign := lo.FlatMap(report.Features, func(f siteapi.ConnectionFeatureCheck, _ int) []siteapi.SiteWarehouseFeedTableName {
		return f.ForeignTables
	})
	assert.Equal(t, []siteapi.SiteWarehouseFeedTableName{siteapi.SiteWarehouseFeedTableNameEvents}, foreign)
}

// What a feed lacks is nothing to an import, and says why the feed is not turned on.
func TestSiteWarehouseFeedsTurnOnRefusesADatabaseThatLacksWhatAFeedNeeds(t *testing.T) {
	env := newFeedEnvOver(t, func(w *warehouse) integrations.Provider {
		return (&importingWarehouse{warehouse: w, lacking: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: "database"}}).Provider()
	})
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabBareID))

	_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
	assert.Contains(t, refusal, "cannot use what “Database” names")
	feeds, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, feeds)
}
