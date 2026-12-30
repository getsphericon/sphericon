package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func issueOf(kind v1.IssueKind) *v1.Issue { return &v1.Issue{Kind: kind} }

// away makes the database give no answer to the loads of the Events. Those of every table would soon have the
// executor pause the account's calls, which is not the feed's to test.
func (d *feedDriver) away() {
	d.database().Fail("events", issueOf(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE))
}

// back ends away.
func (d *feedDriver) back() { d.database().Fail("events", nil) }

// refuse makes the server answer every call with the kind of issue.
func (d *feedDriver) refuse(kind v1.IssueKind) { d.warehouse.Refuse(issueOf(kind)) }

// fails loads what is due and expects the load to fail for the reason, with the next try after the pause.
func (d *feedDriver) fails(connection siteapi.EntityID, after time.Duration, code siteapi.SyncRunErrorCode, pause time.Duration) {
	d.t.Helper()
	d.sweep(after)
	table := d.table(connection)
	require.Equal(d.t, code, table.Error.Value)
	require.True(d.t, table.StoppedAt.Null)
	require.WithinDuration(d.t, d.clock.Now().Add(pause), time.Time(table.NextLoadAt.Value), time.Second)
}

// authorizeAgain saves the Connection's settings again, as a Member does who corrected them.
func (d *feedDriver) authorizeAgain(connection siteapi.EntityID) {
	d.t.Helper()
	// test writes: a new authorization is the operation under test
	_, err := d.owner.SiteConnectionsUpdate(d.t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name: "Reports", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"password": "fixture-warehouse-password"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(d.t, err)
}

// goOn runs what a new authorization queued.
func (d *feedDriver) goOn() {
	d.env.PerformEnqueuedJobs(d.t, connections.AuthorizedArgs{}, warehousefeeds.LoadArgs{})
}

// runs are the loads of the feed's Events, newest first, as client sees them.
func (d *feedDriver) runs(client *siteapi.Client, connection siteapi.EntityID) []siteapi.SyncRun {
	d.t.Helper()
	page, err := client.SiteWarehouseFeedsListSyncRuns(d.t.Context(), siteapi.SiteWarehouseFeedsListSyncRunsParams{
		WorkspaceID: d.initech, ConnectionID: connection, Table: siteapi.SiteWarehouseFeedTableNameEvents,
	})
	require.NoError(d.t, err)
	return page.Items
}

// attention are the items about the Workspace's Warehouse feeds.
func (d *feedDriver) attention() []siteapi.SiteAttentionItem {
	d.t.Helper()
	items := attentionOf(d.t, d.owner, d.initech)
	return lo.Filter(items, func(item siteapi.SiteAttentionItem, _ int) bool {
		return item.Kind == siteapi.AttentionKindWarehouseFeedFailing
	})
}

// failingFeeds are the Connections those items are about.
func (d *feedDriver) failingFeeds() []siteapi.EntityID {
	d.t.Helper()
	return lo.Map(d.attention(), func(item siteapi.SiteAttentionItem, _ int) siteapi.EntityID {
		subject, ok := item.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		require.True(d.t, ok)
		return subject.ID
	})
}

func TestSiteWarehouseFeedThatStoppedSaysWhatTheDatabaseAnswered(t *testing.T) {
	setup := v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED
	for name, tt := range map[string]struct {
		happen func(d *feedDriver)
		want   siteapi.SyncRunErrorCode
	}{
		"a setting of the connection": {
			func(d *feedDriver) { d.warehouse.Refuse(&v1.Issue{Kind: setup, Setting: "database"}) }, siteapi.SyncRunErrorCodeSettingsRejected,
		},
		"a name that is no setting": {
			func(d *feedDriver) { d.warehouse.Refuse(&v1.Issue{Kind: setup, Setting: "row security"}) }, siteapi.SyncRunErrorCodeSetupRequired,
		},
		"nothing by name": {func(d *feedDriver) { d.refuse(setup) }, siteapi.SyncRunErrorCodeSetupRequired},
		"a table of somebody else's": {
			func(d *feedDriver) { d.database().MakeTable("events") }, siteapi.SyncRunErrorCodeForeignTables,
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.started()
			d.record(plain)
			d.settle()
			tt.happen(d)

			d.sweep(feedInterval)

			stopped := d.table(connection)
			assert.Equal(t, tt.want, stopped.Error.Value)
			assert.False(t, stopped.StoppedAt.Null)
			assert.Equal(t, tt.want, d.runs(d.owner, connection)[0].Error.Value.Code)
		})
	}
}

func TestSiteWarehouseFeedTriesAServerThatIsAwayLessAndLessOften(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	missed := d.record(plain)
	d.settle()
	d.away()

	d.fails(connection, feedInterval, siteapi.SyncRunErrorCodeServiceUnavailable, 5*time.Minute)
	d.fails(connection, 5*time.Minute, siteapi.SyncRunErrorCodeServiceUnavailable, 10*time.Minute)
	d.fails(connection, 10*time.Minute, siteapi.SyncRunErrorCodeServiceUnavailable, 20*time.Minute)

	d.back()
	later := d.record(plain)
	d.settle()
	d.sweep(10 * time.Minute)
	require.NotContains(t, d.rows(), missed.ID, "nothing is tried before the pause is over")
	d.sweep(10 * time.Minute)
	d.assertInStep()
	assert.Contains(t, d.rows(), missed.ID)
	assert.Contains(t, d.rows(), later.ID)
	loaded := d.table(connection)
	assert.True(t, loaded.Error.Null)
	assert.WithinDuration(t, d.clock.Now().Add(feedInterval), time.Time(loaded.NextLoadAt.Value), time.Second)

	// The failures that are over lengthen no later pause.
	d.away()
	d.fails(connection, feedInterval, siteapi.SyncRunErrorCodeServiceUnavailable, 5*time.Minute)
}

// Five failures in a row pause the calls of an account: the loads that follow are put off, and count as no failure.
func TestSiteWarehouseFeedPutsOffTheLoadsOfAPausedAccount(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.refuse(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE)
	d.nextLoad()
	d.clock.Advance(5 * time.Minute)
	tables, err := d.scope().WarehouseFeedTable().Query().Order(ent.Asc(warehousefeedtable.FieldID)).All(t.Context())
	require.NoError(t, err)
	var last error
	for _, table := range tables {
		// test writes: the loads of a server that is away are the operation under test
		last = testhelper.Module[*warehousefeeds.Module](d.env).Load(t.Context(), d.scope(), table.ID).Err
	}

	wait, held := providerexecutor.Postponed(last)
	require.True(t, held)
	movements := d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameOrderMovements)
	assert.WithinDuration(t, d.clock.Now().Add(wait), time.Time(movements.NextLoadAt.Value), time.Second)
	assert.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, movements.Error.Value)
}

func TestSiteWarehouseFeedBringsNothingBackAfterALostAnswer(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	doomed := d.record(plain)
	d.database().LoseAnswer("events")
	d.nextLoad()
	require.Contains(t, d.rows(), doomed.ID)
	failed := d.table(connection)
	require.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, failed.Error.Value)
	assert.Greater(t, time.Time(failed.NextLoadAt.Value).Sub(d.clock.Now()), integrations.MaxCallDuration,
		"the lost call may still write, so the pause does not end before it")

	// test writes: an Event deleted after a load whose answer was lost is the subject
	require.NoError(t, d.env.Unscoped.Event.DeleteOneID(doomed.ID).Exec(t.Context()))
	d.settle()
	d.sweep(integrations.MaxCallDuration)
	require.Contains(t, d.rows(), doomed.ID, "nothing is sent while the lost call may still write")

	d.sweep(5 * time.Minute)
	assert.NotContains(t, d.rows(), doomed.ID)
	d.assertInStep()
	assert.True(t, d.table(connection).Error.Null)
}

func TestSiteWarehouseFeedStopsAtWhatOnlyAPersonMends(t *testing.T) {
	for name, tc := range map[string]struct {
		fail func(d *feedDriver)
		mend func(d *feedDriver)
		code siteapi.SyncRunErrorCode
	}{
		"a refused password": {
			fail: func(d *feedDriver) { d.refuse(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS) },
			mend: func(d *feedDriver) { d.warehouse.Refuse(nil) },
			code: siteapi.SyncRunErrorCodeAuthorizationRejected,
		},
		"a missing right": {
			fail: func(d *feedDriver) {
				d.database().Fail("events", issueOf(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))
			},
			mend: func(d *feedDriver) { d.database().Fail("events", nil) },
			code: siteapi.SyncRunErrorCodePermissionDenied,
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.started()
			missed := d.record(plain)
			tc.fail(d)
			d.nextLoad()
			stopped := d.table(connection)
			assert.Equal(t, tc.code, stopped.Error.Value)
			assert.WithinDuration(t, d.clock.Now(), time.Time(stopped.StoppedAt.Value), time.Second)
			assert.True(t, stopped.NextLoadAt.Null)

			tc.mend(d)
			d.sweep(2 * feedInterval)
			require.NotContains(t, d.rows(), missed.ID, "nothing is tried until someone acts")

			d.authorizeAgain(connection)
			d.goOn()
			d.assertInStep()
			assert.Contains(t, d.rows(), missed.ID)
			going := d.table(connection)
			assert.True(t, going.Error.Null)
			assert.True(t, going.StoppedAt.Null)
			assert.WithinDuration(t, d.clock.Now().Add(feedInterval), time.Time(going.NextLoadAt.Value), time.Second)
		})
	}
}

func TestSiteWarehouseFeedLoadsTheOtherTablesWhenOneFails(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.database().Fail("orders", issueOf(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))
	added := d.record(plain)
	d.nextLoad()

	assert.Contains(t, d.rows(), added.ID)
	d.assertInStep()
	assert.True(t, d.table(connection).Error.Null)
	orders := d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameOrders)
	assert.Equal(t, siteapi.SyncRunErrorCodePermissionDenied, orders.Error.Value)
	assert.False(t, orders.StoppedAt.Null)

	// What stopped one table holds no other back later either.
	later := d.record(plain)
	d.nextLoad()
	assert.Contains(t, d.rows(), later.ID)
}

func TestSiteWarehouseFeedForgetsARefusalOfTheOldAuthorization(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	added := d.record(plain)
	d.settle()
	d.clock.Advance(feedInterval)
	out := d.loadDuring(func() {
		d.authorizeAgain(connection)
		d.refuse(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	})
	require.NoError(t, out.Err)
	table := d.table(connection)
	assert.True(t, table.StoppedAt.Null)
	assert.True(t, table.Error.Null)

	d.warehouse.Refuse(nil)
	d.sweep(5 * time.Minute)
	assert.Contains(t, d.rows(), added.ID)
	d.assertInStep()
}

func TestSiteWarehouseFeedShowsItsLoads(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	first, found := lo.Last(d.runs(d.owner, connection))
	require.True(t, found)
	assert.Equal(t, siteapi.SyncRunKindWarehouseFeed, first.Kind)
	assert.Equal(t, siteapi.SyncRunStateSucceeded, first.RunState)
	assert.Positive(t, first.Counts.Processed)
	assert.WithinDuration(t, d.clock.Now(), time.Time(first.StartedAt), time.Second)
	assert.WithinDuration(t, d.clock.Now(), time.Time(first.FinishedAt.Value), time.Second)
	assert.False(t, first.Error.Set)

	d.record(plain)
	d.away()
	before := d.runs(d.owner, connection)
	d.nextLoad()
	began := d.clock.Now()
	d.sweep(5 * time.Minute)
	member := d.env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	runs := d.runs(member, connection)
	assert.Equal(t, before, runs[1:], "the tries of one failure are one run")
	assert.Equal(t, siteapi.SyncRunStateFailed, runs[0].RunState)
	assert.Zero(t, runs[0].Counts.Processed)
	assert.WithinDuration(t, began, time.Time(runs[0].StartedAt), time.Second)
	assert.WithinDuration(t, d.clock.Now(), time.Time(runs[0].FinishedAt.Value), time.Second)
	assert.Equal(t, siteapi.SyncRunError{Code: siteapi.SyncRunErrorCodeServiceUnavailable, Action: siteapi.SyncRunActionWait}, runs[0].Error.Value)

	d.back()
	d.sweep(10 * time.Minute)
	runs = d.runs(d.owner, connection)
	assert.Equal(t, before, runs[2:])
	assert.Equal(t, siteapi.SyncRunStateSucceeded, runs[0].RunState)
	assert.EqualValues(t, 1, runs[0].Counts.Processed)

	d.refuse(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	d.nextLoad()
	assert.Equal(t, siteapi.SyncRunError{Code: siteapi.SyncRunErrorCodeAuthorizationRejected, Action: siteapi.SyncRunActionAuthorize},
		d.runs(d.owner, connection)[0].Error.Value)
}

func TestSiteWarehouseFeedShowsNoLoadsOfAnotherWorkspacesConnection(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	john := d.env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := john.SiteWarehouseFeedsListSyncRuns(t.Context(), siteapi.SiteWarehouseFeedsListSyncRunsParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: connection, Table: siteapi.SiteWarehouseFeedTableNameEvents,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteAttentionTellsOfAWarehouseFeedThatKeepsFailing(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.record(plain)
	d.away()
	d.nextLoad()
	failedAt := d.clock.Now()
	d.sweep(5 * time.Minute)
	assert.Empty(t, d.attention(), "a short failure is no item")

	d.sweep(3 * time.Hour)
	assert.Equal(t, []siteapi.EntityID{connection}, d.failingFeeds())
	item, found := lo.First(d.attention())
	require.True(t, found)
	assert.Equal(t, siteapi.AttentionSeverityNotice, item.Severity)
	assert.WithinDuration(t, failedAt, time.Time(item.Since.Value), time.Second)

	d.back()
	d.sweep(feedInterval)
	assert.Empty(t, d.attention())
}

func TestSiteAttentionTellsAtOnceOfAWarehouseFeedThatStopped(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.refuse(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	d.nextLoad()
	assert.Equal(t, []siteapi.EntityID{connection}, d.failingFeeds())

	d.warehouse.Refuse(nil)
	d.authorizeAgain(connection)
	d.goOn()
	assert.Empty(t, d.attention())
}

// standing is the status of the Connection and its troubles, the same on its page and in the list.
func (d *feedDriver) standing(connection siteapi.EntityID) (siteapi.ConnectionStatus, []siteapi.ConnectionTrouble) {
	d.t.Helper()
	details, err := d.owner.SiteConnectionsGet(d.t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(d.t, err)
	rows, err := d.owner.SiteConnectionsList(d.t.Context(), siteapi.SiteConnectionsListParams{WorkspaceID: d.initech})
	require.NoError(d.t, err)
	row, found := lo.Find(rows, func(c siteapi.ConnectionResource) bool { return c.ID == connection })
	require.True(d.t, found)
	require.Equal(d.t, details.Status, row.Status)
	require.Equal(d.t, details.Troubles, row.Troubles)
	return details.Status, details.Troubles
}

func TestSiteConnectionNeedsAttentionWhileItsWarehouseFeedIsStopped(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	status, troubles := d.standing(connection)
	assert.Equal(t, siteapi.ConnectionStatusWorking, status)
	assert.Empty(t, troubles)

	d.refuse(v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED)
	d.nextLoad()
	status, troubles = d.standing(connection)
	assert.Equal(t, siteapi.ConnectionStatusNeedsAttention, status)
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleWarehouseFeed}, troubles)
	services, err := d.owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: d.initech})
	require.NoError(t, err)
	asking := lo.FilterMap(services, func(s siteapi.SiteDataSourceSummary, _ int) (string, bool) {
		return s.ProviderID, s.ProviderID == integrationstest.WarehouseID && s.AttentionCount == 1
	})
	assert.Equal(t, []string{integrationstest.WarehouseID}, asking)

	d.warehouse.Refuse(nil)
	d.authorizeAgain(connection)
	d.goOn()
	status, troubles = d.standing(connection)
	assert.Equal(t, siteapi.ConnectionStatusWorking, status)
	assert.Empty(t, troubles)
}

// A suspended Workspace sends no message, and its reports go on.
func TestSiteWarehouseFeedOfASuspendedWorkspaceGoesOn(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	added := d.record(plain)
	// test writes: suspending the Workspace is the case under test
	_, err := testhelper.Module[*suspension.Suspender](d.env).Suspend(t.Context(), fixtures.InitechID,
		suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
	require.NoError(t, err)

	d.nextLoad()
	assert.Contains(t, d.rows(), added.ID)
}

func TestSiteWarehouseFeedOfADeletedWorkspaceStops(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	before := d.rows()
	d.record(plain)
	d.settle()
	// test writes: deleting the Workspace is the case under test
	_, err := d.owner.SiteWorkspacesDelete(t.Context(), siteapi.SiteWorkspacesDeleteParams{WorkspaceID: d.initech})
	require.NoError(t, err)

	d.sweep(feedInterval)
	assert.Equal(t, before, d.rows())
}
