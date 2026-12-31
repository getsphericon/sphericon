package site_test

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A feed that was turned on by the release before has no table of ad spend, and its table of Contacts has no column of
// a Source.

func ofASource(column string) bool {
	return strings.HasPrefix(column, "first_source_") || strings.HasPrefix(column, "last_source_")
}

// beforeSources is the table as the release before described it.
func beforeSources(table *v1.WarehouseTable) *v1.WarehouseTable {
	before := proto.CloneOf(table)
	before.Columns = lo.Reject(before.GetColumns(), func(column *v1.WarehouseColumn, _ int) bool { return ofASource(column.GetName()) })
	return before
}

func rowBeforeSources(row *v1.WarehouseRow) *v1.WarehouseRow {
	before := proto.CloneOf(row)
	if person := before.GetContact(); person != nil {
		message := person.ProtoReflect()
		message.Range(func(field protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
			if ofASource(string(field.Name())) {
				message.Clear(field)
			}
			return true
		})
	}
	return before
}

// startedBefore is the Connection of a feed as the release before left it, its first load over.
func (d *feedDriver) startedBefore() siteapi.EntityID {
	d.t.Helper()
	d.warehouse.before = true
	connection := d.started()
	d.warehouse.before = false
	d.database().Drop("campaign_spend")
	d.database().Drop("ad_spend")
	// test writes: the rows the release before left are the subject. They are of a Connection whose settings only the
	// operation seals, and of the database that the feed filled, so no fixture row has them
	_, err := d.scope().WarehouseFeedTable().Delete().Where(warehousefeedtable.TableNameEQ(warehousefeedstate.AdSpend)).Exec(d.t.Context())
	require.NoError(d.t, err)
	// test writes: as above
	require.NoError(d.t, d.scope().WarehouseFeedTable().Update().SetColumnsGained(0).Exec(d.t.Context()))
	return connection
}

// mergedBefore merges a person as the release before did, which kept no removal of the one who is gone.
func (d *feedDriver) mergedBefore() {
	d.t.Helper()
	d.mergeBystanderIntoRefuser()
	d.findSources()
	// test writes: as in startedBefore
	_, err := d.env.Unscoped.AnalyticsRemoval.Delete().
		Where(analyticsremoval.WorkspaceID(fixtures.InitechID), analyticsremoval.KindEQ(analyticsremovalkind.ContactMerged)).Exec(d.t.Context())
	require.NoError(d.t, err)
}

// assertHasThePeople fails unless the database has the Contacts of the Workspace, each with its Sources, and no other.
func (d *feedDriver) assertHasThePeople() {
	d.t.Helper()
	ids, err := d.scope().Contact().Query().IDs(d.t.Context())
	require.NoError(d.t, err)
	people := d.contacts()
	assert.ElementsMatch(d.t, ids, lo.Keys(people))
	for id, person := range people {
		assert.Contains(d.t, person, "first_source_kind", id)
	}
}

func TestSiteWarehouseFeedTurnedOnBeforeGainsAdSpendAndTheSources(t *testing.T) {
	d := newCampaignFeedDriver(t)
	connection := d.startedBefore()
	require.NotContains(t, d.contacts()[fixtures.ContactErasableID], "first_source_kind")
	require.NotContains(t, d.database().Tables(), "ad_spend")
	d.mergedBefore()
	d.settle()

	d.env.EnqueueJob(t, jobs.SweepWarehouseFeedsArgs{})
	d.env.PerformEnqueuedJobs(t, jobs.SweepWarehouseFeedsArgs{})
	waiting := d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameContacts)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, waiting.State)
	assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonColumnsGained, waiting.StartOverReason.Value)
	d.work()

	d.assertFollowing(connection)
	d.assertHasThePeople()
	assert.Equal(t, []any{"email", "email"}, d.sourceKinds(fixtures.ContactErasableID), "of a person who did not change")
	assert.Equal(t, []any{"paid_search", "email"}, d.sourceKinds(fixtures.ContactRefuserID))
	assert.Equal(t, d.keptSpend(), d.fedSpend())
	assert.Equal(t, "17", d.byID("campaign_spend")[fixtures.AdSpendFeedFileID]["campaign"])

	d.warehouse.people = nil
	d.nextLoad()
	assert.Empty(t, d.warehouse.people, "the table is loaded anew once")
	d.assertFollowing(connection)
}

// Whatever the feed was doing when the app was upgraded, the person merged before leaves the database.
func TestSiteWarehouseFeedTurnedOnBeforeForgetsWhoWasMergedBefore(t *testing.T) {
	nothing := func(*feedDriver, siteapi.EntityID) {}
	for name, tc := range map[string]struct {
		before, after func(d *feedDriver, connection siteapi.EntityID)
	}{
		"paused": {
			before: func(d *feedDriver, connection siteapi.EntityID) { d.do("pause", connection) },
			after: func(d *feedDriver, connection siteapi.EntityID) {
				assert.Contains(d.t, d.contacts(), int64(fixtures.ContactBystanderID), "a paused feed writes nothing")
				d.do("resume", connection)
			},
		},
		"turned off": {
			before: func(d *feedDriver, connection siteapi.EntityID) { d.do("turn off", connection) },
			after: func(d *feedDriver, connection siteapi.EntityID) {
				_, err := turnOnFeed(d.t, d.owner, d.initech, connection)
				require.NoError(d.t, err)
			},
		},
		"in its first load": {
			before: func(d *feedDriver, _ siteapi.EntityID) {
				// test writes: as in startedBefore
				require.NoError(d.t, d.scope().WarehouseFeedTable().Update().
					Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Contacts)).
					SetLoadState(warehousefeedstate.LoadFirst).ClearLastLoadedAt().Exec(d.t.Context()))
			},
			after: nothing,
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newCampaignFeedDriver(t)
			connection := d.startedBefore()
			tc.before(d, connection)
			d.mergedBefore()

			d.nextLoad()
			tc.after(d, connection)
			d.work()

			d.assertFollowing(connection)
			d.assertHasThePeople()
		})
	}
}

// The feed of Acme cannot be given what it lacks, and that of Initech comes after it.
func TestSiteWarehouseFeedGainsBesideOneThatFails(t *testing.T) {
	d := newCampaignFeedDriver(t)
	connection := d.startedBefore()
	// test writes: as in startedBefore
	_, err := d.env.DB.Scoped(fixtures.AcmeID).WarehouseFeedTable().Delete().
		Where(warehousefeedtable.TableNameEQ(warehousefeedstate.AdSpend)).Exec(t.Context())
	require.NoError(t, err)
	var failed atomic.Bool
	d.env.Unscoped.WarehouseFeedTable.Use(func(next ent.Mutator) ent.Mutator {
		return hook.WarehouseFeedTableFunc(func(ctx context.Context, m *ent.WarehouseFeedTableMutation) (ent.Value, error) {
			if workspace, _ := m.WorkspaceID(); m.Op().Is(ent.OpCreate) && workspace == fixtures.AcmeID {
				failed.Store(true)
				return nil, errors.New("the table cannot be added")
			}
			return next.Mutate(ctx, m)
		})
	})

	d.nextLoad()

	require.True(t, failed.Load())
	d.assertFollowing(connection)
	assert.Equal(t, d.keptSpend(), d.fedSpend())
}

// The customer has a table of that name: the feed leaves it alone and goes on with the others.
func TestSiteWarehouseFeedTurnedOnBeforeLeavesATableOfTheCustomersNamedAdSpend(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedBefore()
	d.database().MakeTable("ad_spend")
	theirs := d.database().Rows("ad_spend")
	added := d.record(plain)

	d.nextLoad()

	assert.Equal(t, theirs, d.database().Rows("ad_spend"))
	assert.False(t, d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameAdSpend).Error.Null, "the Member is told")
	assert.Contains(t, d.rows(), added.ID)
	assert.True(t, d.table(connection).Error.Null)
	assert.Contains(t, d.contacts()[fixtures.ContactErasableID], "first_source_kind")
}
