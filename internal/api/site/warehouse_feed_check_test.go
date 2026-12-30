package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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

// checked is what the check of the Connection says it can be used for.
func (d *feedDriver) checked(connection siteapi.EntityID) []siteapi.ConnectionFeatureCheck {
	d.t.Helper()
	// test writes: what the check answers is what every caller asserts, and one that finds a fault records it
	report, err := d.owner.SiteConnectionsCheck(d.t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(d.t, err)
	require.Equal(d.t, siteapi.ConnectionCheckStateAvailable, report.Access)
	return report.Features
}

// feedAvailable is the answer of a check that asked about a feed the database takes.
var feedAvailable = []siteapi.ConnectionFeatureCheck{{
	Capability: siteapi.ProviderCapabilityWarehouseFeed, Availability: siteapi.ConnectionCheckStateAvailable,
}}

func TestSiteConnectionCheckAsksAboutAFeedOnlyWhereThereIsOne(t *testing.T) {
	for name, connect := range map[string]func(t *testing.T) (*feedDriver, siteapi.EntityID){
		"settings of its own": func(t *testing.T) (*feedDriver, siteapi.EntityID) {
			t.Helper()
			d := feedDriverOver(t, func(w *warehouse) integrations.Provider { return (&importingWarehouse{warehouse: w}).Provider() })
			return d, connectDatabase(t, d.owner, d.initech, feedDatabase)
		},
		"keys that bring a token": func(t *testing.T) (*feedDriver, siteapi.EntityID) {
			t.Helper()
			d, _, connection := connectedByKeys(t)
			return d, connection
		},
	} {
		t.Run(name, func(t *testing.T) {
			d, connection := connect(t)
			assert.Empty(t, d.checked(connection), "nobody asked for a feed")

			_, err := turnOnFeed(t, d.owner, d.initech, connection)
			require.NoError(t, err)
			assert.Equal(t, feedAvailable, d.checked(connection))
			d.do("pause", connection)
			assert.Equal(t, feedAvailable, d.checked(connection), "a paused feed is still one")
			d.do("turn off", connection)
			assert.Empty(t, d.checked(connection))
		})
	}
}

func TestSiteWarehouseFeedIsCheckedBeforeItIsTurnedOnBesideAnotherUse(t *testing.T) {
	var database *importingWarehouse
	d := feedDriverOver(t, func(w *warehouse) integrations.Provider {
		database = &importingWarehouse{warehouse: w}
		return database.Provider()
	})
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	database.lacking = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: "database"}
	assert.Empty(t, d.checked(connection), "what a feed lacks is nothing to an import")

	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
	assert.Contains(t, refusal, "This value of Database does not work")
	assert.Empty(t, d.checked(connection), "a feed that was refused is not one")
}

func TestSiteConnectionCheckAsksAboutTheFeedOfADatabaseThatIsForNothingElse(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)

	assert.Equal(t, feedAvailable, d.checked(connection))
}
