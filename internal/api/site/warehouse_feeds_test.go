package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// warehouse is the server of databases in memory, with a load a test stops in the middle.
type warehouse struct {
	*integrationstest.Warehouse

	// stop, while set, is called once a load has written stopAfter rows, and ends it there.
	stop      context.CancelFunc
	stopAfter int
	// loads are the ids of the Events that each call for them handed over.
	loads [][]int64
	// people are the ids of the Contacts that the calls for them handed over, in their order.
	people []int64
	// before, while set, has the server take the Contacts as the release before the Sources sent them.
	before bool
	// during, while set, is called once a load has arrived, before the database is asked.
	during func()
}

func (w *warehouse) Provider() integrations.Provider {
	provider := w.Warehouse.Provider()
	provider.WarehouseFeed = w
	return provider
}

func (w *warehouse) LoadWarehouseTable(ctx context.Context, target *v1.WarehouseTableTarget, removals integrations.WarehouseRemovalList, rows integrations.WarehouseRowList) (*v1.LoadWarehouseTableResponse, error) {
	if target.GetTable().GetName() == string(warehousefeedstate.Events) {
		rows = w.recorded(rows)
	}
	if target.GetTable().GetName() == string(warehousefeedstate.Contacts) {
		rows = w.peopled(rows)
	}
	if w.before {
		target = proto.CloneOf(target)
		target.Table = beforeSources(target.GetTable())
		rows = asBefore(rows)
	}
	if during := w.during; during != nil {
		w.during = nil
		during()
	}
	return w.Warehouse.LoadWarehouseTable(ctx, target, removals, w.stopping(rows))
}

func (w *warehouse) recorded(rows integrations.WarehouseRowList) integrations.WarehouseRowList {
	call := len(w.loads)
	w.loads = append(w.loads, []int64{})
	return func(yield func(*v1.WarehouseRow, error) bool) {
		for row, err := range rows {
			if err == nil {
				w.loads[call] = append(w.loads[call], row.GetEvent().GetId())
			}
			if !yield(row, err) {
				return
			}
		}
	}
}

func (w *warehouse) peopled(rows integrations.WarehouseRowList) integrations.WarehouseRowList {
	return func(yield func(*v1.WarehouseRow, error) bool) {
		for row, err := range rows {
			if err == nil {
				w.people = append(w.people, row.GetContact().GetId())
			}
			if !yield(row, err) {
				return
			}
		}
	}
}

func asBefore(rows integrations.WarehouseRowList) integrations.WarehouseRowList {
	return func(yield func(*v1.WarehouseRow, error) bool) {
		for row, err := range rows {
			if !yield(rowBeforeSources(row), err) {
				return
			}
		}
	}
}

func (w *warehouse) stopping(rows integrations.WarehouseRowList) integrations.WarehouseRowList {
	stop := w.stop
	w.stop = nil
	if stop == nil {
		return rows
	}
	return func(yield func(*v1.WarehouseRow, error) bool) {
		written := 0
		for row, err := range rows {
			if written == w.stopAfter {
				stop()
			}
			if !yield(row, err) {
				return
			}
			written++
		}
	}
}

// feedDriver works a Warehouse feed of Initech, whose Events cover every kind an Erasure tells apart.
type feedDriver struct {
	t         *testing.T
	env       *testhelper.TestEnv
	clock     *testhelper.Clock
	warehouse *warehouse
	owner     *siteapi.Client
	initech   siteapi.EntityID
}

const (
	feedDatabase = "reports"
	feedInterval = 3 * time.Hour
)

func newFeedDriver(t *testing.T) *feedDriver {
	t.Helper()
	return feedDriverOver(t, (*warehouse).Provider)
}

// newCampaignFeedDriver is the driver over the fixtures of the campaigns a feed carries: ad spend, visits and Sources.
func newCampaignFeedDriver(t *testing.T) *feedDriver {
	t.Helper()
	return feedDriverOver(t, (*warehouse).Provider, testhelper.WithFixtureDataset("warehouse-feed-campaigns"))
}

// feedDriverOver is the driver over the Provider made of its warehouse.
func feedDriverOver(t *testing.T, provider func(*warehouse) integrations.Provider, options ...testhelper.Option) *feedDriver {
	t.Helper()
	d := &feedDriver{
		t: t, clock: testhelper.NewClock(time.Now()), warehouse: &warehouse{Warehouse: &integrationstest.Warehouse{}},
		initech: testhelper.EID[siteapi.EntityID](fixtures.InitechID),
	}
	options = append([]testhelper.Option{
		testhelper.Committed(), testhelper.WithClock(d.clock.Now), testhelper.WithEmbeddedProvider(provider(d.warehouse)),
	}, options...)
	d.env = testhelper.Setup(t, options...)
	d.owner = d.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	return d
}

// connectDatabase connects the database of that name to the Workspace.
func connectDatabase(t *testing.T, client *siteapi.Client, workspace siteapi.EntityID, database string) siteapi.EntityID {
	t.Helper()
	// test writes: a Connection's settings are sealed by the operation, so no fixture row has them
	account, err := client.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.WarehouseID, Name: "Reports",
		Authorization: siteapi.ConnectionSettings{"database": database, "password": "fixture-warehouse-password"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return account.ID
}

func turnOnFeed(t *testing.T, client *siteapi.Client, workspace, connection siteapi.EntityID) (*siteapi.SiteWarehouseFeed, error) {
	t.Helper()
	// test writes: turning on is the operation under test, and the database must hold what the feed wrote
	return client.SiteWarehouseFeedsTurnOn(t.Context(), &siteapi.SiteTurnOnWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval3h},
		siteapi.SiteWarehouseFeedsTurnOnParams{WorkspaceID: workspace, ConnectionID: connection})
}

// walkWarehouseFeed drives every audited change of a Warehouse feed of Acme.
func walkWarehouseFeed(t *testing.T, owner *siteapi.Client) {
	t.Helper()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	connection := connectDatabase(t, owner, workspace, feedDatabase)
	_, err := turnOnFeed(t, owner, workspace, connection)
	require.NoError(t, err)
	for _, change := range feedChanges(owner, workspace, connection) {
		_, err := change.make(t.Context())
		require.NoError(t, err, change.name)
	}
}

// started is the Connection of a feed whose first load is over.
func (d *feedDriver) started() siteapi.EntityID {
	d.t.Helper()
	connection := connectDatabase(d.t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(d.t, d.owner, d.initech, connection)
	require.NoError(d.t, err)
	d.work()
	return connection
}

func (d *feedDriver) scope() *ent.Scoped { return d.env.DB.Scoped(fixtures.InitechID) }

func (d *feedDriver) database() *integrationstest.WarehouseDatabase {
	return d.warehouse.Database(feedDatabase)
}

// work runs the loads queued.
func (d *feedDriver) work() { d.env.PerformEnqueuedJobs(d.t, warehousefeeds.LoadArgs{}) }

// settle waits until what was written is below the horizon, which is soon after its commit and not always at
// once (postgres.SafeHorizon).
func (d *feedDriver) settle() {
	d.t.Helper()
	written, err := d.scope().Event().Query().Order(ent.Desc(event.FieldWrittenXid)).First(d.t.Context())
	require.NoError(d.t, err)
	person, err := d.scope().Contact().Query().Order(ent.Desc(contact.FieldWrittenXid)).First(d.t.Context())
	require.NoError(d.t, err)
	removals, err := d.env.Unscoped.AnalyticsRemoval.Query().Order(ent.Desc(analyticsremoval.FieldWrittenXid)).Limit(1).All(d.t.Context())
	require.NoError(d.t, err)
	spent, err := d.scope().AdSpend().Query().Order(ent.Desc(adspend.FieldWrittenXid)).Limit(1).All(d.t.Context())
	require.NoError(d.t, err)
	stamps := append(lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) uint64 { return r.WrittenXid }), written.WrittenXid, person.WrittenXid)
	newest := lo.Max(append(stamps, lo.Map(spent, func(row *ent.AdSpend, _ int) uint64 { return row.WrittenXid })...))
	require.EventuallyWithT(d.t, func(c *assert.CollectT) {
		horizon, err := postgres.SafeHorizon(d.t.Context(), d.env.Unscoped)
		require.NoError(c, err)
		assert.Less(c, newest, horizon)
	}, 10*time.Second, 10*time.Millisecond)
}

// sweep lets after pass, and runs the sweep and the loads it queues.
func (d *feedDriver) sweep(after time.Duration) {
	d.t.Helper()
	d.clock.Advance(after)
	d.env.EnqueueJob(d.t, jobs.SweepWarehouseFeedsArgs{})
	d.env.PerformEnqueuedJobs(d.t, jobs.SweepWarehouseFeedsArgs{}, warehousefeeds.LoadArgs{})
}

// nextLoad is the load of the next interval, of everything written so far.
func (d *feedDriver) nextLoad() {
	d.t.Helper()
	d.settle()
	d.sweep(feedInterval)
}

// table is the state of the feed's Events as the page shows it.
func (d *feedDriver) table(connection siteapi.EntityID) siteapi.SiteWarehouseFeedTable {
	d.t.Helper()
	return d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameEvents)
}

// tableNamed is the state of one table of the feed as the page shows it.
func (d *feedDriver) tableNamed(connection siteapi.EntityID, name siteapi.SiteWarehouseFeedTableName) siteapi.SiteWarehouseFeedTable {
	d.t.Helper()
	state, err := d.owner.SiteWarehouseFeedsGet(d.t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(d.t, err)
	table, found := lo.Find(state.Feed.Value.Tables, func(table siteapi.SiteWarehouseFeedTable) bool {
		return table.Name == name
	})
	require.True(d.t, found)
	return table
}

// rows are the Events in the customer's database, each with the Contact it names, 0 for none.
func (d *feedDriver) rows() map[int64]int64 {
	return lo.SliceToMap(d.database().Rows("events"), func(row map[string]any) (id, contact int64) {
		id, _ = row["id"].(int64)
		contact, _ = row["contact_id"].(int64)
		return id, contact
	})
}

// assertInStep fails unless the database holds the Workspace's Events and nothing else, each with its Contact.
func (d *feedDriver) assertInStep() {
	d.t.Helper()
	stored, err := d.scope().Event().Query().All(d.t.Context())
	require.NoError(d.t, err)
	want := lo.SliceToMap(stored, func(e *ent.Event) (id, contact int64) { return e.ID, lo.FromPtr(e.ContactID) })
	assert.Equal(d.t, want, d.rows())
}

// record stores an Event of Initech.
func (d *feedDriver) record(edit func(create *ent.EventScopedCreate)) *ent.Event {
	d.t.Helper()
	// test writes: an Event written while the feed runs is the subject
	create := d.scope().Event().Create().SetAction("page.viewed")
	edit(create)
	e, err := create.Save(d.t.Context())
	require.NoError(d.t, err)
	return e
}

func plain(*ent.EventScopedCreate) {}

func TestSiteWarehouseFeedStartsWithTheWholeHistory(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	before, err := d.owner.SiteWarehouseFeedsGet(t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	assert.True(t, before.Feed.Null)

	turned, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedInterval3h, turned.Feed.Value.Interval)
	waiting := d.table(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFirst, waiting.State)
	assert.True(t, waiting.LastLoadedAt.Null)
	_, err = turnOnFeed(t, d.owner, d.initech, connection)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	d.work()
	d.assertInStep()
	assert.Contains(t, d.rows(), int64(fixtures.EventErasableCustomID))
	loaded := d.table(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, loaded.State)
	assert.True(t, loaded.Error.Null)
	assert.WithinDuration(t, d.clock.Now(), time.Time(loaded.LastLoadedAt.Value), time.Minute)
	assert.WithinDuration(t, d.clock.Now().Add(feedInterval), time.Time(loaded.NextLoadAt.Value), time.Minute)
}

func TestSiteWarehouseFeedFollowsEveryChangeOfAnEvent(t *testing.T) {
	d := newFeedDriver(t)
	anonymous := d.record(func(create *ent.EventScopedCreate) { create.SetVisitorID("vis-feed") })
	doomed := d.record(plain)
	d.settle()
	d.started()
	d.assertInStep()
	require.Zero(t, d.rows()[anonymous.ID])

	// Nothing is loaded before the interval has passed.
	added := d.record(plain)
	d.settle()
	d.sweep(time.Hour)
	require.NotContains(t, d.rows(), added.ID)

	// test writes: an anonymous Event attached to a person later is the subject
	_, err := events.StitchVisitor(t.Context(), d.scope(), events.VisitorRef{VisitorID: "vis-feed"}, fixtures.ContactBystanderID)
	require.NoError(t, err)
	// test writes: a deleted Event is the subject
	require.NoError(t, d.env.Unscoped.Event.DeleteOneID(doomed.ID).Exec(t.Context()))
	d.nextLoad()

	d.assertInStep()
	rows := d.rows()
	assert.Contains(t, rows, added.ID)
	assert.EqualValues(t, fixtures.ContactBystanderID, rows[anonymous.ID])
	assert.NotContains(t, rows, doomed.ID)
}

func TestSiteWarehouseFeedCarriesAnErasureThrough(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	require.Contains(t, lo.Values(d.rows()), int64(fixtures.ContactErasableID))
	erased, err := d.scope().Contact().Get(t.Context(), fixtures.ContactErasableID)
	require.NoError(t, err)
	// What names the person: none of it may be left in any table.
	named := []string{string(*erased.Email), *erased.Phone, *erased.SubjectID}
	before := d.contacts()[fixtures.ContactErasableID]
	sent := []any{before["email"], before["phone"], before["subject_id"]}
	require.Equal(t, lo.ToAnySlice(named), sent)

	// test writes: the Erasure whose reach is the subject
	err = testhelper.Module[*contacterasure.UseCase](d.env).Erase(t.Context(), d.scope(),
		contacterasure.Identifier{ContactID: fixtures.ContactErasableID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1})
	require.NoError(t, err)
	d.nextLoad()

	d.assertInStep()
	assert.NotContains(t, lo.Values(d.rows()), int64(fixtures.ContactErasableID))
	kept := d.rows()
	assert.Contains(t, kept, int64(fixtures.EventErasableSentID), "what outlives the person is there, without them")
	d.assertNobodyNamed(fixtures.ContactErasableID, named)
}

func TestSiteWarehouseFeedDoesNotMissAnEventCommittedLate(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	var late int64
	release := d.env.HoldOpen(t, d.scope(), func(ts *ent.Scoped) error {
		// test writes: an Event whose transaction the test holds open
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		late = e.ID
		return err
	})
	after := d.record(plain)

	// The Event written after it is held back with it, rather than let the feed pass both.
	d.sweep(feedInterval)
	require.NotContains(t, d.rows(), late)
	require.NotContains(t, d.rows(), after.ID)

	release()
	d.nextLoad()
	rows := d.rows()
	assert.Contains(t, rows, late)
	assert.Contains(t, rows, after.ID)
	d.assertInStep()
}

func TestSiteWarehouseFeedGoesOnAfterAProcessStoppedInTheMiddle(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	table, err := d.scope().WarehouseFeedTable().Query().
		Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Events)).Only(t.Context())
	require.NoError(t, err)
	d.env.DeleteJobs(t, warehousefeeds.LoadArgs{})

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	d.warehouse.stop, d.warehouse.stopAfter = stop, 2
	// test writes: a load whose process stops in the middle is the operation under test
	out := testhelper.Module[*warehousefeeds.Module](d.env).Load(ctx, d.scope(), table.ID)
	require.ErrorIs(t, out.Err, context.Canceled)
	part := d.rows()
	oldest, err := d.scope().Event().Query().Order(ent.Asc(event.FieldWrittenXid, event.FieldID)).Limit(d.warehouse.stopAfter).All(t.Context())
	require.NoError(t, err)
	require.ElementsMatch(t, lo.Map(oldest, func(e *ent.Event, _ int) int64 { return e.ID }), lo.Keys(part))

	// What was sent may still run in the database, so nothing loads the table before the call's deadline.
	d.sweep(integrations.MaxCallDuration)
	assert.Equal(t, part, d.rows())

	d.sweep(5 * time.Minute)
	d.assertInStep()
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.table(connection).State)
}

func TestSiteWarehouseFeedLeavesATableOfSomebodyElsesAlone(t *testing.T) {
	d := newFeedDriver(t)
	d.database().MakeTable("events")
	before := d.database().Rows("events")
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)

	report, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	feature, found := lo.Find(report.Features, func(f siteapi.ConnectionFeatureCheck) bool {
		return f.Capability == siteapi.ProviderCapabilityWarehouseFeed
	})
	require.True(t, found)
	assert.Equal(t, []siteapi.SiteWarehouseFeedTableName{siteapi.SiteWarehouseFeedTableNameEvents}, feature.ForeignTables)

	_, err = turnOnFeed(t, d.owner, d.initech, connection)
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refused), "tables with these names: events. This feed did not create them")
	d.work()
	assert.Equal(t, before, d.database().Rows("events"))
}

func TestSiteWarehouseFeedLeavesTheFeedOfAnotherWorkspaceAlone(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	before := d.rows()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	john := d.env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := turnOnFeed(t, john, acme, connectDatabase(t, john, acme, feedDatabase))

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	d.work()
	assert.Equal(t, before, d.rows())
}

func TestSiteWarehouseFeedSendsNeitherCapturedMessagesNorAddresses(t *testing.T) {
	d := newFeedDriver(t)
	captured := d.record(func(create *ent.EventScopedCreate) { create.SetAction("message.sent").SetCaptured(true) })
	debugged := d.record(func(create *ent.EventScopedCreate) {
		create.SetEmail("debug@example.com").SetPhone("+15550123").SetMachine(true).SetProperties(map[string]any{"plan": "gold"})
	})
	bare := d.record(plain)
	d.settle()
	d.started()

	require.NotContains(t, d.rows(), captured.ID)
	rows := lo.KeyBy(d.database().Rows("events"), func(row map[string]any) any { return row["id"] })
	require.Contains(t, rows, any(debugged.ID))
	row := rows[debugged.ID]
	assert.Equal(t, true, row["machine"])
	properties, _ := row["properties"].(json.RawMessage)
	assert.JSONEq(t, `{"plan":"gold"}`, string(properties))
	none, _ := rows[bare.ID]["properties"].(json.RawMessage)
	assert.JSONEq(t, `{}`, string(none))
	assert.NotContains(t, row, "email")
	assert.NotContains(t, row, "phone")
	assert.NotContains(t, lo.Values(row), any("debug@example.com"))
	assert.NotContains(t, lo.Values(row), any("+15550123"))
}

func TestSiteWarehouseFeedIsSeenByAMemberWhoCannotTurnItOn(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	member := d.env.SiteActor(t, fixtures.InitechMemberMaxEmail)

	_, err := turnOnFeed(t, member, d.initech, connection)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	state, err := member.SiteWarehouseFeedsGet(t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	assert.True(t, state.Feed.Null)
}

func TestSiteWarehouseFeedWaitsForAPausedConnection(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	added := d.record(plain)
	// test writes: a paused Connection is the subject
	_, err := d.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	d.nextLoad()
	assert.NotContains(t, d.rows(), added.ID)
}

func TestSiteDataSourcesListsAConnectionThatTakesAWarehouseFeed(t *testing.T) {
	d := newFeedDriver(t)
	d.started()

	rows, err := d.owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: d.initech})

	require.NoError(t, err)
	summary, found := lo.Find(rows, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == integrationstest.WarehouseID })
	require.True(t, found)
	assert.EqualValues(t, 1, summary.ConnectionCount)
	assert.Equal(t, []siteapi.ServiceUse{siteapi.ServiceUseWarehouseFeed}, summary.Uses)
	assert.WithinDuration(t, d.clock.Now(), time.Time(summary.LastActivityAt.Value), time.Minute)
}
