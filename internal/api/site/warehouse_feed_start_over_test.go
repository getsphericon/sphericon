package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

const (
	// pastRetention is longer than removals are kept, and withinRetention shorter.
	pastRetention   = 31 * 24 * time.Hour
	withinRetention = 28 * 24 * time.Hour
	// aheadOfAll is a transaction that no cluster of a test ever counts to.
	aheadOfAll uint64 = 9_000_000_000_000_000
)

func (d *feedDriver) erase(contactID int64) {
	d.t.Helper()
	// test writes: the Erasure that has to reach the copy is the subject
	err := testhelper.Module[*contacterasure.UseCase](d.env).Erase(d.t.Context(), d.scope(),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1})
	require.NoError(d.t, err)
}

// namesOf are what names the person in the clear.
func (d *feedDriver) namesOf(contactID int64) []string {
	d.t.Helper()
	person, err := d.scope().Contact().Get(d.t.Context(), contactID)
	require.NoError(d.t, err)
	return lo.Compact([]string{string(lo.FromPtr(person.Email)), lo.FromPtr(person.Phone), lo.FromPtr(person.SubjectID)})
}

// prune runs the daily pruning of the removals.
func (d *feedDriver) prune() {
	d.t.Helper()
	d.env.EnqueueJob(d.t, jobs.PruneAnalyticsRemovalsArgs{})
	d.env.PerformEnqueuedJobs(d.t, jobs.PruneAnalyticsRemovalsArgs{})
}

// startedOver is the Connection of a feed that a Member started over, with no load queued: step makes the calls.
func (d *feedDriver) startedOver() siteapi.EntityID {
	d.t.Helper()
	connection := d.started()
	d.do("start over", connection)
	d.env.DeleteJobs(d.t, warehousefeeds.LoadArgs{})
	return connection
}

// step makes the one call that is due for the Events.
func (d *feedDriver) step(ctx context.Context) jobrun.Outcome {
	d.t.Helper()
	table, err := d.scope().WarehouseFeedTable().Query().
		Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Events)).Only(ctx)
	require.NoError(d.t, err)
	// test writes: one call of a load that starts over is the operation under test
	return testhelper.Module[*warehousefeeds.Module](d.env).Load(ctx, d.scope(), table.ID)
}

// goesOn is a step that is answered and leaves another one to follow at once.
func (d *feedDriver) goesOn() {
	d.t.Helper()
	out := d.step(d.t.Context())
	require.NoError(d.t, out.Err)
	require.True(d.t, out.Yield)
}

// assertFollowing fails unless every table of the feed is up to date and none is loaded anew.
func (d *feedDriver) assertFollowing(connection siteapi.EntityID) {
	d.t.Helper()
	for _, name := range siteapi.SiteWarehouseFeedTableName("").AllValues() {
		table := d.tableNamed(connection, name)
		assert.Equal(d.t, siteapi.SiteWarehouseFeedLoadStateFollowing, table.State, name)
		assert.True(d.t, table.StartOverReason.Null, name)
		assert.True(d.t, table.Error.Null, name)
	}
}

func TestSiteWarehouseFeedStartsOverAfterStandingStillForTooLong(t *testing.T) {
	nothing := func(*feedDriver, siteapi.EntityID) {}
	for name, tc := range map[string]struct {
		hold, letGo func(d *feedDriver, connection siteapi.EntityID)
	}{
		"paused": {
			hold:  func(d *feedDriver, connection siteapi.EntityID) { d.do("pause", connection) },
			letGo: func(d *feedDriver, connection siteapi.EntityID) { d.do("resume", connection) },
		},
		"its Connection paused": {
			hold: func(d *feedDriver, connection siteapi.EntityID) {
				// test writes: the pause the feed stands still for is the case under test
				_, err := d.owner.SiteConnectionsPause(d.t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: d.initech, ConnectionID: connection})
				require.NoError(d.t, err)
			},
			letGo: func(d *feedDriver, connection siteapi.EntityID) {
				// test writes: resuming after it is the case under test
				_, err := d.owner.SiteConnectionsResume(d.t.Context(), siteapi.SiteConnectionsResumeParams{WorkspaceID: d.initech, ConnectionID: connection})
				require.NoError(d.t, err)
			},
		},
		"turned off": {
			hold: func(d *feedDriver, connection siteapi.EntityID) { d.do("turn off", connection) },
			letGo: func(d *feedDriver, connection siteapi.EntityID) {
				_, err := turnOnFeed(d.t, d.owner, d.initech, connection)
				require.NoError(d.t, err)
			},
		},
		"failing": {
			hold: func(d *feedDriver, _ siteapi.EntityID) {
				d.away()
				d.nextLoad()
			},
			letGo: func(d *feedDriver, _ siteapi.EntityID) { d.back() },
		},
		"held": {hold: nothing, letGo: nothing},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			doomed := d.record(plain)
			d.settle()
			connection := d.started()
			named := d.namesOf(fixtures.ContactErasableID)
			tc.hold(d, connection)
			d.erase(fixtures.ContactErasableID)
			d.deleteEvent(doomed.ID)
			d.settle()
			d.clock.Advance(pastRetention)
			d.prune()
			tc.letGo(d, connection)
			require.Contains(t, d.rows(), doomed.ID)

			d.sweep(0)

			d.assertInStep()
			assert.NotContains(t, d.rows(), doomed.ID)
			d.assertNobodyNamed(fixtures.ContactErasableID, named)
			d.assertFollowing(connection)
		})
	}
}

func TestSiteWarehouseFeedGoesOnFromItsPositionAfterStandingStillForLess(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.record(plain)
	d.settle()

	d.clock.Advance(withinRetention)
	d.prune()
	d.sweep(0)

	d.assertInStep()
	d.assertFollowing(connection)
	run, found := lo.First(d.runs(d.owner, connection))
	require.True(t, found)
	assert.EqualValues(t, 1, run.Counts.Processed, "only the Event added is sent")
}

func TestSiteWarehouseFeedSaysWhyItLoadsEverythingAgain(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.away()
	d.clock.Advance(pastRetention)
	upTo := d.table(connection).LastLoadedAt

	d.sweep(0)

	again := d.table(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, again.State)
	assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonStoodStill, again.StartOverReason.Value)
	assert.Equal(t, upTo, again.LastLoadedAt, "reports show the state from before")
	assert.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, again.Error.Value)
}

// restamp gives the Event a stamp of another cluster, to which this one has yet to count.
func (d *feedDriver) restamp(eventID int64) {
	d.t.Helper()
	d.env.StampEventWritten(d.t, eventID, aheadOfAll)
}

func TestSiteWarehouseFeedStartsOverAfterTheDatabaseWasRestored(t *testing.T) {
	const another = 1
	for name, restored := range map[string]func(update *ent.WarehouseFeedTableScopedUpdate){
		"in a cluster that has counted past the position": func(update *ent.WarehouseFeedTableScopedUpdate) { update.SetCluster(another) },
		"in a cluster that has counted less": func(update *ent.WarehouseFeedTableScopedUpdate) {
			update.SetCluster(another).SetLoadedXid(aheadOfAll).SetRemovedXid(aheadOfAll).SetHistoryXid(aheadOfAll)
		},
		"to an earlier point": func(update *ent.WarehouseFeedTableScopedUpdate) {
			update.SetLoadedXid(aheadOfAll).SetRemovedXid(aheadOfAll).SetHistoryXid(aheadOfAll)
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			old := d.record(func(create *ent.EventScopedCreate) { create.SetVisitorID("vis-moved") })
			doomed := d.record(plain)
			d.settle()
			connection := d.started()
			d.deleteEvent(doomed.ID)
			d.settle()
			d.restamp(old.ID)
			// test writes: the positions that the restored database brought along are the case under test
			update := d.scope().WarehouseFeedTable().Update().SetNextLoadAt(d.clock.Now())
			restored(update)
			require.NoError(t, update.Exec(t.Context()))

			d.sweep(0)
			d.assertInStep()
			require.Contains(t, d.rows(), old.ID)
			require.Zero(t, d.rows()[old.ID])
			d.assertFollowing(connection)

			// A change made here has a lower transaction than the row was written under there.
			// test writes: the old Event attached to a person after the move is the subject
			_, err := events.StitchVisitor(t.Context(), d.scope(), events.VisitorRef{VisitorID: "vis-moved"}, fixtures.ContactBystanderID)
			require.NoError(t, err)
			d.nextLoad()
			assert.EqualValues(t, fixtures.ContactBystanderID, d.rows()[old.ID])
			d.assertInStep()
		})
	}
}

// A server that does not name its cluster takes one sign of a move away, and nothing else.
func TestSiteWarehouseFeedGoesOnWithoutTheIdentityOfTheCluster(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	// test writes: a table whose cluster was not known when it was last loaded is the subject
	require.NoError(t, d.scope().WarehouseFeedTable().Update().SetCluster(0).Exec(t.Context()))
	d.record(plain)
	d.nextLoad()

	d.assertInStep()
	d.assertFollowing(connection)
	run, found := lo.First(d.runs(d.owner, connection))
	require.True(t, found)
	assert.EqualValues(t, 1, run.Counts.Processed)
}

// A feed turned on after the move has the old rows too, at once.
func TestSiteWarehouseFeedFirstLoadTakesRowsOfAnotherCluster(t *testing.T) {
	d := newFeedDriver(t)
	old := d.record(plain)
	d.restamp(old.ID)

	d.started()

	assert.Contains(t, d.rows(), old.ID)
	d.assertInStep()
}

func TestSiteWarehouseFeedKeepsTheOldTableReadableUntilTheSwap(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	before := d.rows()
	named := d.namesOf(fixtures.ContactErasableID)

	d.goesOn() // every row goes into the table beside
	during := d.record(plain)
	d.erase(fixtures.ContactErasableID)
	d.settle()
	assert.Equal(t, before, d.rows())
	d.goesOn() // the removals written meanwhile close it
	assert.Equal(t, before, d.rows())
	table := d.table(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, table.State)
	assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonByHand, table.StartOverReason.Value)

	d.goesOn() // the swap
	assert.NotContains(t, lo.Values(d.rows()), int64(fixtures.ContactErasableID), "nobody erased during the load is swapped in")
	assert.NotContains(t, d.database().Tables(), "events__new")

	after := d.namesOf(fixtures.ContactBystanderID)
	d.erase(fixtures.ContactBystanderID)
	d.nextLoad()
	d.assertInStep()
	assert.Contains(t, d.rows(), during.ID)
	d.assertNobodyNamed(fixtures.ContactErasableID, named)
	d.assertNobodyNamed(fixtures.ContactBystanderID, after)
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedSaysHowManyRowsWentSoFar(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	assert.Equal(t, siteapi.NewNilInt64(0), d.table(connection).RowsSent)

	d.goesOn()
	latest, _ := lo.First(d.runs(d.owner, connection))
	require.Positive(t, latest.Counts.Processed)
	assert.Equal(t, siteapi.NewNilInt64(latest.Counts.Processed), d.table(connection).RowsSent)

	d.away()
	require.NoError(t, d.step(t.Context()).Err)
	d.back()
	d.clock.Advance(5 * time.Minute)
	d.goesOn()
	assert.Equal(t, siteapi.NewNilInt64(latest.Counts.Processed), d.table(connection).RowsSent, "a failure takes back nothing that went")

	d.goesOn()
	assert.True(t, d.table(connection).RowsSent.Null, "the new table is in place")
}

func TestSiteWarehouseFeedCountsFromZeroWhenItStartsOverDuringALoad(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	d.goesOn()
	require.Positive(t, d.table(connection).RowsSent.Value)

	d.do("start over", connection)
	assert.Equal(t, siteapi.NewNilInt64(0), d.table(connection).RowsSent)
	latest, _ := lo.First(d.runs(d.owner, connection))
	assert.Equal(t, siteapi.SyncRunStateStopped, latest.RunState)
}

func TestSiteWarehouseFeedDoesNotMissAnEventCommittedBehindALoadAnew(t *testing.T) {
	d := newFeedDriver(t)
	d.startedOver()
	var late int64
	release := d.env.HoldOpen(t, d.scope(), func(ts *ent.Scoped) error {
		// test writes: an Event whose transaction the test holds open
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		late = e.ID
		return err
	})
	after := d.record(plain)

	d.goesOn()
	release()
	d.goesOn()
	d.goesOn()
	assert.Contains(t, d.rows(), after.ID)
	assert.NotContains(t, d.rows(), late)

	d.nextLoad()
	assert.Contains(t, d.rows(), late)
	d.assertInStep()
}

func TestSiteWarehouseFeedGoesOnWithALoadAnewAfterAProcessStopped(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	before := d.rows()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	d.warehouse.stop, d.warehouse.stopAfter = stop, 2
	out := d.step(ctx)
	require.ErrorIs(t, out.Err, context.Canceled)
	added := d.record(plain)
	d.settle()

	d.sweep(integrations.MaxCallDuration)
	assert.Equal(t, before, d.rows(), "nothing is swapped in while the lost call may still write")

	d.sweep(5 * time.Minute)
	d.assertInStep()
	assert.Contains(t, d.rows(), added.ID)
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedAsksForASwapAgainWhoseAnswerWasLost(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	d.goesOn()
	d.goesOn()
	d.database().LoseAnswer("events")
	out := d.step(t.Context())
	require.NoError(t, out.Err)
	require.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, d.table(connection).Error.Value)

	d.sweep(integrations.MaxCallDuration + 5*time.Minute)

	d.assertInStep()
	d.assertFollowing(connection)
	run, found := lo.First(d.runs(d.owner, connection))
	require.True(t, found)
	assert.Zero(t, run.Counts.Processed, "the history is not sent once more")
}

func TestSiteWarehouseFeedBeginsAgainWhenTheNewTableIsGone(t *testing.T) {
	for name, steps := range map[string]int{"before the last part": 1, "before the swap": 2} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.startedOver()
			before := d.rows()
			for range steps {
				d.goesOn()
			}
			d.database().Drop("events__new")
			out := d.step(t.Context())
			require.NoError(t, out.Err)
			assert.Equal(t, before, d.rows(), "a table that is not full is never swapped in")
			require.Equal(t, siteapi.SyncRunErrorCodeRequestRefused, d.table(connection).Error.Value)

			d.sweep(5 * time.Minute)
			d.assertInStep()
			d.assertFollowing(connection)
		})
	}
}

// A load anew that itself stood still for longer than removals are kept lacks some of them.
func TestSiteWarehouseFeedBeginsALoadAnewAgainThatStoodStill(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	named := d.namesOf(fixtures.ContactErasableID)
	d.goesOn()
	d.goesOn()
	d.erase(fixtures.ContactErasableID)
	d.settle()
	d.clock.Advance(pastRetention)
	d.prune()

	d.sweep(0)

	d.assertInStep()
	d.assertNobodyNamed(fixtures.ContactErasableID, named)
	d.assertFollowing(connection)
}

// The table that stands took no removal since the load anew began, so turning on goes on with that load and
// never in the table itself.
func TestSiteWarehouseFeedTurnedOffDuringALoadAnewBeginsItAgain(t *testing.T) {
	d := newFeedDriver(t)
	doomed := d.record(plain)
	d.settle()
	connection := d.startedOver()
	d.goesOn()
	d.deleteEvent(doomed.ID)
	d.settle()
	d.goesOn()
	d.do("turn off", connection)

	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, d.table(connection).State)
	d.work()

	assert.NotContains(t, d.rows(), doomed.ID)
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedMakesADroppedTableAgainByHand(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.database().Drop("events")
	added := d.record(plain)
	d.nextLoad()
	require.Equal(t, []int64{added.ID}, lo.Keys(d.rows()), "the feed alone does not notice")

	for _, table := range d.do("start over", connection).Value.Tables {
		assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, table.State, table.Name)
		assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonByHand, table.StartOverReason.Value, table.Name)
	}
	d.work()

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedStartsOverWithItsViewsAndItsNames(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	standing := d.database().Tables()
	clicked := viewName(systemevent.MessageClicked)
	clicks, broadcasts, automations := d.rowsByID(clicked), d.named("broadcasts"), d.named("automations")
	require.NotEmpty(t, clicks)
	d.database().Drop("events")
	d.database().Drop(clicked)
	require.NotEmpty(t, broadcasts)
	// test writes: the Broadcast renamed before the load is what the new table must say
	require.NoError(t, d.scope().Broadcast().UpdateOneID(fixtures.BroadcastInitechID).SetName("Renamed newsletter").Exec(t.Context()))
	broadcasts[fixtures.BroadcastInitechID] = "Renamed newsletter"

	d.do("start over", connection)
	d.work()

	assert.Equal(t, standing, d.database().Tables())
	assert.Equal(t, clicks, d.rowsByID(clicked))
	assert.Equal(t, broadcasts, d.named("broadcasts"))
	assert.Equal(t, automations, d.named("automations"))
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedStartedOverDuringALoadLeavesItsAnswerAside(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.record(plain)
	d.settle()
	d.do("load now", connection)

	out := d.loadDuring(func() { d.do("start over", connection) })
	require.NoError(t, out.Err)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, d.table(connection).State)

	d.sweep(integrations.MaxCallDuration + 5*time.Minute)
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedStartedOverIsTriedAgainAfterItStopped(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.database().Fail("events", issueOf(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))
	d.record(plain)
	d.nextLoad()
	require.False(t, d.table(connection).StoppedAt.Null)
	d.back()

	d.do("start over", connection)
	d.work()

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedIsNotStartedOverWhilePaused(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("pause", connection)

	assert.Contains(t, d.refused("start over", connection), "paused")
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedIsNotStartedOverWhileItsConnectionTakesNoCalls(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	account, err := d.scope().WarehouseFeed().Query().QueryConnection().Only(t.Context())
	require.NoError(t, err)
	// test writes: credentials the Provider refused, which no fixture's Connection of a database has
	err = d.scope().ConnectionProviderState().Update().
		Where(connectionproviderstate.ConnectionID(account.ID)).SetProviderRefusedAt(d.clock.Now()).Exec(t.Context())
	require.NoError(t, err)

	for _, name := range []string{"load now", "start over"} {
		assert.Contains(t, d.refused(name, connection), "correct its settings", name)
	}
	d.assertFollowing(connection)
}
