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
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

func issueOf(kind v1.IssueKind) *v1.Issue { return &v1.Issue{Kind: kind} }

// feedServerIsAway is the answer of a server that is away for a while.
var feedServerIsAway = issueOf(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE)

// runLines are the runs as "state error".
func runLines(runs []*ent.ConnectionSyncRun) []string {
	return lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) string {
		return string(run.RunState) + " " + string(lo.FromPtr(run.ErrorCode))
	})
}

// One of the fixture's feeds failed twice in a row before, so its next try is further off than that of a first failure.
func TestWarehouseFeedLoadTriesAServerThatIsAwayLessAndLessOften(t *testing.T) {
	for name, tc := range map[string]struct {
		connection, table int64
		failures          int
		pause             time.Duration
	}{
		"the first time": {fixtures.ConnectionFeedlabFollowingID, fixtures.WarehouseFeedTableFeedlabFollowingEventsID, 1, 5 * time.Minute},
		"the third time": {fixtures.ConnectionFeedlabShakyID, fixtures.WarehouseFeedTableFeedlabShakyEventsID, 3, 20 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.warehouse.Refuse(feedServerIsAway)

			out := env.load(t.Context(), tc.table)

			assert.Equal(t, jobrun.Outcome{}, out)
			table := env.feedTable(t, tc.table)
			assert.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(table.ErrorCode))
			assert.Equal(t, tc.failures, table.Failures)
			assert.Nil(t, table.StoppedAt)
			assert.WithinDuration(t, env.clock.Now().Add(tc.pause), table.NextLoadAt, time.Second)
			assert.Equal(t, uint64(100), table.LoadedXid, "what it missed is sent once the server is back")
			runs := env.feedRuns(t, tc.connection)
			assert.Equal(t, []string{"failed service_unavailable"}, runLines(runs), "the tries of one failure are one run")
			assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(runs[0].FinishedAt), time.Second)
		})
	}
}

// The load a Member asked for before the call ends with its failure: the next try waits for the pause, not for them.
func TestWarehouseFeedLoadAskedForThatFailsIsTriedAfterThePause(t *testing.T) {
	env := newFeedEnv(t)
	env.warehouse.Refuse(feedServerIsAway)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabExtraEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabExtraEventsID)
	assert.Nil(t, table.ExtraLoadAt)
	assert.WithinDuration(t, env.clock.Now().Add(5*time.Minute), table.NextLoadAt, time.Second)
	assert.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(table.ErrorCode))
}

func TestWarehouseFeedLoadForgetsTheFailuresThatAreOver(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabShakyID, warehousefeedstate.Events)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabShakyEventsID)

	require.NoError(t, out.Err)
	sent := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabShakyID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabNewID}, sent)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabShakyEventsID)
	assert.Nil(t, table.ErrorCode)
	assert.Nil(t, table.FailingSince)
	assert.Equal(t, 0, table.Failures)
	assert.WithinDuration(t, env.clock.Now().Add(feedInterval), table.NextLoadAt, time.Second)
	runs := env.feedRuns(t, fixtures.ConnectionFeedlabShakyID)
	assert.Equal(t, []string{"failed service_unavailable", "succeeded "}, runLines(runs))
}

func TestWarehouseFeedLoadStopsAtWhatOnlyAPersonMends(t *testing.T) {
	const setup = v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED
	refuses := func(issue *v1.Issue) func(env *feedEnv, database *integrationstest.WarehouseDatabase) {
		return func(env *feedEnv, _ *integrationstest.WarehouseDatabase) { env.warehouse.Refuse(issue) }
	}
	for name, tc := range map[string]struct {
		happen func(env *feedEnv, database *integrationstest.WarehouseDatabase)
		want   syncrun.ErrorCode
	}{
		"a refused password":          {refuses(issueOf(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)), syncrun.AuthorizationRejected},
		"a missing right":             {refuses(issueOf(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED)), syncrun.PermissionDenied},
		"a setting of the connection": {refuses(&v1.Issue{Kind: setup, Setting: "database"}), syncrun.SettingsRejected},
		"a name that is no setting":   {refuses(&v1.Issue{Kind: setup, Setting: "row security"}), syncrun.SetupRequired},
		"nothing by name":             {refuses(issueOf(setup)), syncrun.SetupRequired},
		"a table of somebody else's": {
			func(_ *feedEnv, database *integrationstest.WarehouseDatabase) { database.MakeTable("events") }, syncrun.ForeignTables,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			tc.happen(env, env.database(t, fixtures.ConnectionFeedlabFollowingID))

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

			assert.Equal(t, jobrun.Outcome{}, out)
			table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
			assert.Equal(t, tc.want, lo.FromPtr(table.ErrorCode))
			assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.StoppedAt), time.Second)
			runs := env.feedRuns(t, fixtures.ConnectionFeedlabFollowingID)
			assert.Equal(t, []string{"failed " + string(tc.want)}, runLines(runs))
		})
	}
}

// The feed leaves alone what the customer has under the name of its table.
func TestWarehouseFeedLoadLeavesATableOfSomebodyElsesAsItIs(t *testing.T) {
	env := newFeedEnv(t)
	database := env.database(t, fixtures.ConnectionFeedlabNewID)
	database.MakeTable("ad_spend")

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewAdSpendID)

	require.NoError(t, out.Err)
	code := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabNewAdSpendID).ErrorCode
	assert.Equal(t, syncrun.ForeignTables, lo.FromPtr(code))
	theirs := database.Rows("ad_spend")
	assert.Equal(t, []map[string]any{{"id": int64(7)}}, theirs)
}

func TestWarehouseFeedLoadGoesOnWhenAnotherTableFails(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events)
	env.database(t, fixtures.ConnectionFeedlabFollowingID).Fail("orders", issueOf(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))
	// test writes: both loads are the rule: that of the Orders fails, and that of the Events after it goes on
	orders := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingOrdersID)
	require.NoError(t, orders.Err)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	require.NoError(t, out.Err)
	stopped := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingOrdersID)
	assert.Equal(t, syncrun.PermissionDenied, lo.FromPtr(stopped.ErrorCode))
	assert.NotNil(t, stopped.StoppedAt)
	sent := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabFollowingID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabNewID}, sent)
	code := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID).ErrorCode
	assert.Nil(t, code)
}

// Five failures in a row pause the calls of an account: the load that follows is put off, and counts as no failure.
func TestWarehouseFeedLoadOfAPausedAccountIsPutOff(t *testing.T) {
	env := newFeedEnv(t)
	env.warehouse.Refuse(feedServerIsAway)
	tables := env.tablesOn(t, fixtures.ConnectionFeedlabFollowingID)
	for _, table := range tables[:5] {
		// test writes: the pause of an account is kept in memory, and five failed calls are what begins it
		out := env.load(t.Context(), table.ID)
		require.NoError(t, out.Err)
	}

	out := env.load(t.Context(), tables[5].ID)

	wait, held := providerexecutor.Postponed(out.Err)
	require.True(t, held)
	put := env.feedTable(t, tables[5].ID)
	assert.WithinDuration(t, env.clock.Now().Add(wait), put.NextLoadAt, time.Second)
	assert.Nil(t, put.ErrorCode)
	assert.Equal(t, 0, put.Failures)
}

// The lost call may still write, so the pause does not end before it and nothing is sent meanwhile: a row deleted
// since would come back.
func TestWarehouseFeedLoadWaitsForACallWhoseAnswerWasLost(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events)
	env.database(t, fixtures.ConnectionFeedlabFollowingID).LoseAnswer("events")

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
	assert.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(table.ErrorCode))
	assert.Equal(t, uint64(100), table.LoadedXid)
	assert.True(t, lo.FromPtr(table.LeaseEndsAt).After(env.clock.Now().Add(integrations.MaxCallDuration)))
	assert.False(t, table.NextLoadAt.Before(lo.FromPtr(table.LeaseEndsAt)))
}

// A refusal under credentials that a Member replaced meanwhile says nothing of the new ones.
func TestWarehouseFeedLoadForgetsARefusalOfTheOldAuthorization(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteConnectionsUpdateParams(feedParams(fixtures.ConnectionFeedlabFollowingID))
	env.warehouse.during = func() {
		// test writes: the credentials replaced in the middle of the call are the rule
		_, err := faye.SiteConnectionsUpdate(t.Context(), feedCredentialsForm(), params)
		require.NoError(t, err)
		env.warehouse.Refuse(issueOf(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS))
	}

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	require.NoError(t, out.Err)
	assert.Nil(t, env.warehouse.during, "the call was made, and refused")
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
	assert.Nil(t, table.ErrorCode)
	assert.Nil(t, table.StoppedAt)
}

func TestSiteConnectionsUpdateOfTheCredentialsMakesAStoppedWarehouseFeedGoOn(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteConnectionsUpdateParams(feedParams(fixtures.ConnectionFeedlabStoppedID))

	_, err := faye.SiteConnectionsUpdate(t.Context(), feedCredentialsForm(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, connections.AuthorizedArgs{})
	queued := env.feedLoadsQueued(t)
	assert.ElementsMatch(t, []int64{
		fixtures.WarehouseFeedTableFeedlabStoppedEventsID, fixtures.WarehouseFeedTableFeedlabStoppedContactsID,
	}, queued)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabStoppedEventsID)
	assert.Nil(t, table.StoppedAt)
	assert.Nil(t, table.ErrorCode)
	assert.Equal(t, 0, table.Failures)
	assert.WithinDuration(t, env.clock.Now(), table.NextLoadAt, time.Second)
}

// A Member sees the loads too. The run of the fixture that failed asks for new credentials.
func TestSiteWarehouseFeedsListSyncRunsShowsTheLoadsOfATable(t *testing.T) {
	env := newFeedEnv(t)
	milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
	params := siteapi.SiteWarehouseFeedsListSyncRunsParams{
		WorkspaceID: eid(fixtures.FeedlabID), ConnectionID: eid(fixtures.ConnectionFeedlabRestingID), Table: siteapi.SiteWarehouseFeedTableNameEvents,
	}

	page, err := milo.SiteWarehouseFeedsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	type load struct {
		id      siteapi.EntityID
		kind    siteapi.SyncRunKind
		state   siteapi.SyncRunState
		sent    int64
		failure siteapi.OptSyncRunError
	}
	shown := lo.Map(page.Items, func(run siteapi.SyncRun, _ int) load {
		return load{run.ID, run.Kind, run.RunState, run.Counts.Processed, run.Error}
	})
	assert.Equal(t, []load{
		{eid(fixtures.SyncRunFeedlabThirdID), siteapi.SyncRunKindWarehouseFeed, siteapi.SyncRunStateSucceeded, 1, siteapi.OptSyncRunError{}},
		{
			eid(fixtures.SyncRunFeedlabSecondID), siteapi.SyncRunKindWarehouseFeed, siteapi.SyncRunStateFailed, 0,
			siteapi.NewOptSyncRunError(siteapi.SyncRunError{Code: siteapi.SyncRunErrorCodeAuthorizationRejected, Action: siteapi.SyncRunActionAuthorize}),
		},
		{eid(fixtures.SyncRunFeedlabFirstID), siteapi.SyncRunKindWarehouseFeed, siteapi.SyncRunStateSucceeded, 5, siteapi.OptSyncRunError{}},
	}, shown)
	assert.WithinDuration(t, env.FixturesNow().Add(-48*time.Hour), time.Time(page.Items[1].StartedAt), time.Second)
	assert.WithinDuration(t, env.FixturesNow().Add(-24*time.Hour), time.Time(page.Items[1].FinishedAt.Value), time.Second)
}

func TestSiteWarehouseFeedsListSyncRunsHidesTheLoadsOfAnotherWorkspace(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsListSyncRunsParams{
		WorkspaceID: eid(fixtures.FeedtalkID), ConnectionID: eid(fixtures.ConnectionFeedlabRestingID), Table: siteapi.SiteWarehouseFeedTableNameEvents,
	}

	_, err := faye.SiteWarehouseFeedsListSyncRuns(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// One that stopped is told of at once, and one that fails once its failure has lasted: that of the Shaky feed is an
// hour old.
func TestSiteAttentionTellsOfAWarehouseFeedThatStoppedOrKeepsFailing(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.FeedlabID)}

	attention, err := faye.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	failing := lo.Filter(attention.Items, func(item siteapi.SiteAttentionItem, _ int) bool {
		return item.Kind == siteapi.AttentionKindWarehouseFeedFailing
	})
	feeds := lo.Map(failing, func(item siteapi.SiteAttentionItem, _ int) siteapi.EntityID {
		subject, _ := item.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		return subject.ID
	})
	require.ElementsMatch(t, []siteapi.EntityID{eid(fixtures.ConnectionFeedlabAwayID), eid(fixtures.ConnectionFeedlabStoppedID)}, feeds)
	severities := lo.Map(failing, func(item siteapi.SiteAttentionItem, _ int) siteapi.AttentionSeverity { return item.Severity })
	assert.Equal(t, []siteapi.AttentionSeverity{siteapi.AttentionSeverityNotice, siteapi.AttentionSeverityNotice}, severities)
	since := lo.SliceToMap(lo.Zip2(feeds, failing), func(pair lo.Tuple2[siteapi.EntityID, siteapi.SiteAttentionItem]) (siteapi.EntityID, time.Time) {
		return pair.A, time.Time(pair.B.Since.Value)
	})
	assert.WithinDuration(t, env.FixturesNow().Add(-4*time.Hour), since[eid(fixtures.ConnectionFeedlabAwayID)], time.Second)
	assert.WithinDuration(t, env.FixturesNow().Add(-time.Hour), since[eid(fixtures.ConnectionFeedlabStoppedID)], time.Second)
}

func TestSiteConnectionsGetTellsOfAWarehouseFeedThatStopped(t *testing.T) {
	for name, tc := range map[string]struct {
		connection int64
		status     siteapi.ConnectionStatus
		troubles   []siteapi.ConnectionTrouble
	}{
		"one that stopped": {
			fixtures.ConnectionFeedlabStoppedID, siteapi.ConnectionStatusNeedsAttention, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleWarehouseFeed},
		},
		"one that is loaded": {fixtures.ConnectionFeedlabRestingID, siteapi.ConnectionStatusWorking, []siteapi.ConnectionTrouble{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			params := siteapi.SiteConnectionsGetParams(feedParams(tc.connection))

			connection, err := faye.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.status, connection.Status)
			assert.Equal(t, tc.troubles, connection.Troubles)
		})
	}
}

// A feed is trouble once it stopped, and once it fails for longer than a short outage.
func TestSiteConnectionsListTellsOfTheWarehouseFeedsInTrouble(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.FeedlabID)}

	rows, err := faye.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	troubled := lo.FilterMap(rows, func(row siteapi.ConnectionResource, _ int) (siteapi.EntityID, bool) {
		return row.ID, lo.Contains(row.Troubles, siteapi.ConnectionTroubleWarehouseFeed)
	})
	assert.ElementsMatch(t, []siteapi.EntityID{eid(fixtures.ConnectionFeedlabStoppedID), eid(fixtures.ConnectionFeedlabAwayID)}, troubled)
}
