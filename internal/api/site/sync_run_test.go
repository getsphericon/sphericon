package site_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// providerText is what only the Provider says: no row, answer or log line may carry it.
const providerText = "provider-secret-7f3a acct example@example.com"

type logBuffer struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.String()
}

// captureLogs collects every line the app logs from here to the end of the test.
func captureLogs(t *testing.T) *logBuffer {
	t.Helper()
	logs := &logBuffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return logs
}

// runCounts are the counts of a Sync run.
type runCounts struct{ Created, Updated, Skipped, Processed int64 }

// storedRun is what of a stored Sync run a test compares: everything but its identity and moments.
type storedRun struct {
	Kind    syncrun.Kind
	State   syncrun.State
	Counts  runCounts
	Code    syncrun.ErrorCode
	Skipped string
	Reason  syncrun.SkipReason
	Ended   bool
}

func storedRuns(rows []*ent.ConnectionSyncRun) []storedRun {
	return lo.Map(rows, func(row *ent.ConnectionSyncRun, _ int) storedRun {
		return storedRun{
			Kind: row.Kind, State: row.RunState, Counts: runCounts{row.Created, row.Updated, row.Skipped, row.Processed},
			Code: lo.FromPtr(row.ErrorCode), Skipped: lo.FromPtr(row.SkippedRecordID), Reason: lo.FromPtr(row.SkipReason), Ended: row.FinishedAt != nil,
		}
	})
}

func runIDs(rows []*ent.ConnectionSyncRun) []int64 {
	return lo.Map(rows, func(row *ent.ConnectionSyncRun, _ int) int64 { return row.ID })
}

// requireNothingTold says that neither the runs nor the log carry the Provider's text.
func requireNothingTold(t *testing.T, runs []*ent.ConnectionSyncRun, logs *logBuffer) {
	t.Helper()
	rows := fmt.Sprint(runs)
	assert.NotContains(t, rows, "provider-secret")
	logged := logs.String()
	assert.NotContains(t, logged, "provider-secret")
}

// syncRunsOf addresses the runs of the stream of a Connection of Ledgerline.
func syncRunsOf(connectionID int64) siteapi.SiteStreamImportsListSyncRunsParams {
	return siteapi.SiteStreamImportsListSyncRunsParams{WorkspaceID: eid(fixtures.LedgerlineID), ConnectionID: eid(connectionID), StreamID: "closures"}
}

// A plain Member reads the runs, a page at a time.
func TestSiteStreamImportsListSyncRunsNewestFirst(t *testing.T) {
	for name, tc := range map[string]struct {
		page int32
		want []siteapi.EntityID
	}{
		"the first page":  {1, []siteapi.EntityID{eid(fixtures.SyncRunLedgerlineAgedRunningID), eid(fixtures.SyncRunLedgerlineAgedRecentID)}},
		"the second page": {2, []siteapi.EntityID{eid(fixtures.SyncRunLedgerlineAgedExpiredID)}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			member := env.SiteActor(t, fixtures.LedgerlineMemberEmail)
			params := syncRunsOf(fixtures.ConnectionLedgerlineAgedID)
			params.Page, params.PageSize = siteapi.NewOptInt32(tc.page), siteapi.NewOptInt32(2)

			runs, err := member.SiteStreamImportsListSyncRuns(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(runs.Items, func(run siteapi.SyncRun, _ int) siteapi.EntityID { return run.ID })
			assert.Equal(t, tc.want, ids)
			assert.Equal(t, int32(3), runs.TotalItems)
			assert.Equal(t, int32(2), runs.TotalPages)
		})
	}
}

// listedRun is what of a listed run a test compares. Took is how long an ended run lasted.
type listedRun struct {
	Kind     siteapi.SyncRunKind
	RunState siteapi.SyncRunState
	Counts   siteapi.StreamImportProgress
	Error    siteapi.OptSyncRunError
	Skipped  siteapi.OptSyncRunSkippedRecord
	Ended    bool
	Took     time.Duration
}

func listedRuns(runs []siteapi.SyncRun) []listedRun {
	return lo.Map(runs, func(run siteapi.SyncRun, _ int) listedRun {
		listed := listedRun{Kind: run.Kind, RunState: run.RunState, Counts: run.Counts, Error: run.Error, Skipped: run.LastSkipped}
		if finished, ended := run.FinishedAt.Get(); ended {
			listed.Ended, listed.Took = true, time.Time(finished).Sub(time.Time(run.StartedAt))
		}
		return listed
	})
}

// A run that goes on after a failed read says why it waits.
func TestSiteStreamImportsListSyncRunsSaysHowEachStands(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	owner := env.SiteActor(t, fixtures.LedgerlineOwnerEmail)

	runs, err := owner.SiteStreamImportsListSyncRuns(t.Context(), syncRunsOf(fixtures.ConnectionLedgerlineHistoryID))

	require.NoError(t, err)
	unavailable := siteapi.NewOptSyncRunError(siteapi.SyncRunError{Code: siteapi.SyncRunErrorCodeServiceUnavailable, Action: siteapi.SyncRunActionWait})
	denied := siteapi.NewOptSyncRunError(siteapi.SyncRunError{Code: siteapi.SyncRunErrorCodePermissionDenied, Action: siteapi.SyncRunActionAuthorize})
	skipped := siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{ID: "ticket-9", Reason: siteapi.SyncRunSkipReasonDataInvalid})
	listed := listedRuns(runs.Items)
	assert.Equal(t, []listedRun{
		{Kind: siteapi.SyncRunKindImport, RunState: siteapi.SyncRunStateRunning, Counts: siteapi.StreamImportProgress{Created: 5}, Error: unavailable},
		{Kind: siteapi.SyncRunKindReconciliation, RunState: siteapi.SyncRunStateFailed, Error: denied, Ended: true, Took: 24 * time.Hour},
		{Kind: siteapi.SyncRunKindReconciliation, RunState: siteapi.SyncRunStateSucceeded, Counts: siteapi.StreamImportProgress{Updated: 2}, Ended: true},
		{Kind: siteapi.SyncRunKindImport, RunState: siteapi.SyncRunStateFailed, Counts: siteapi.StreamImportProgress{Created: 2}, Error: unavailable, Ended: true},
		{Kind: siteapi.SyncRunKindImport, RunState: siteapi.SyncRunStateStopped, Counts: siteapi.StreamImportProgress{Created: 1}, Ended: true},
		{
			Kind: siteapi.SyncRunKindImport, RunState: siteapi.SyncRunStateSucceeded,
			Counts: siteapi.StreamImportProgress{Created: 3, Updated: 1, Skipped: 1}, Skipped: skipped, Ended: true, Took: 24 * time.Hour,
		},
	}, listed)
}

func TestSiteStreamImportsListSyncRunsSaysWhatToDoAboutEachFailure(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	owner := env.SiteActor(t, fixtures.LedgerlineOwnerEmail)

	runs, err := owner.SiteStreamImportsListSyncRuns(t.Context(), syncRunsOf(fixtures.ConnectionLedgerlineRefusedID))

	require.NoError(t, err)
	failures := lo.Map(runs.Items, func(run siteapi.SyncRun, _ int) siteapi.SyncRunError { return run.Error.Value })
	assert.Equal(t, []siteapi.SyncRunError{
		{Code: siteapi.SyncRunErrorCodeRequestRefused, Action: siteapi.SyncRunActionWait},
		{Code: siteapi.SyncRunErrorCodeServiceUnavailable, Action: siteapi.SyncRunActionWait},
		{Code: siteapi.SyncRunErrorCodeStreamUnsupported, Action: siteapi.SyncRunActionWait},
		{Code: siteapi.SyncRunErrorCodeRecordsRejected, Action: siteapi.SyncRunActionRetry},
		{Code: siteapi.SyncRunErrorCodeSettingsRejected, Action: siteapi.SyncRunActionRetry},
		{Code: siteapi.SyncRunErrorCodeSetupRequired, Action: siteapi.SyncRunActionRetry},
		{Code: siteapi.SyncRunErrorCodePermissionDenied, Action: siteapi.SyncRunActionAuthorize},
		{Code: siteapi.SyncRunErrorCodeAuthorizationRejected, Action: siteapi.SyncRunActionAuthorize},
	}, failures)
}

// A running run reads as paused while nothing reads its stream: the import is paused, or its Connection is held.
func TestSiteStreamImportsListSyncRunsShowsARunThatWaitsAsPaused(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		want         []siteapi.SyncRunState
	}{
		"nothing holds it":         {fixtures.ConnectionTidewaterHalfwayDeskID, []siteapi.SyncRunState{siteapi.SyncRunStateRunning}},
		"the import is paused":     {fixtures.ConnectionTidewaterHaltedDeskID, []siteapi.SyncRunState{siteapi.SyncRunStatePaused}},
		"its Connection is paused": {fixtures.ConnectionTidewaterRestingDeskID, []siteapi.SyncRunState{siteapi.SyncRunStatePaused}},
		"its Connection stopped":   {fixtures.ConnectionTidewaterUnreadableDeskID, []siteapi.SyncRunState{siteapi.SyncRunStatePaused}},
		"none has started":         {fixtures.ConnectionTidewaterIdleDeskID, []siteapi.SyncRunState{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			at := closuresOf(tc.connectionID)
			params := siteapi.SiteStreamImportsListSyncRunsParams{WorkspaceID: at.WorkspaceID, ConnectionID: at.ConnectionID, StreamID: at.StreamID}

			runs, err := owner.SiteStreamImportsListSyncRuns(t.Context(), params)

			require.NoError(t, err)
			states := lo.Map(runs.Items, func(run siteapi.SyncRun, _ int) siteapi.SyncRunState { return run.RunState })
			assert.Equal(t, tc.want, states)
		})
	}
}

// The runs of a deleted Connection are kept until its removal, and nobody reads them.
func TestSiteStreamImportsListSyncRunsFindsNoneOfADeletedConnection(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	owner := env.SiteActor(t, fixtures.LedgerlineOwnerEmail)

	_, err := owner.SiteStreamImportsListSyncRuns(t.Context(), syncRunsOf(fixtures.ConnectionLedgerlineDeletedID))

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A start from the beginning is a run of its own. It ends the one that waited, and leaves one that had ended.
func TestSiteStreamImportsStartBeginsANewSyncRun(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		earlier      storedRun
	}{
		"on hold": {fixtures.ConnectionTidewaterHaltedDeskID, storedRun{Kind: syncrun.Import, State: syncrun.Stopped, Counts: runCounts{Created: 1}, Ended: true}},
		"given up": {fixtures.ConnectionTidewaterGivenUpDeskID, storedRun{
			Kind: syncrun.Import, State: syncrun.Failed, Counts: runCounts{Created: 1}, Code: syncrun.ServiceUnavailable, Ended: true,
		}},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := newTideEnv(t, adapterExecution(t, newClosureDesk().Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

				_, err := owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(closuresOf(tc.connectionID)))

				require.NoError(t, err)
				runs := env.runsOf(t, tc.connectionID, "closures")
				stored := storedRuns(runs)
				assert.Equal(t, []storedRun{tc.earlier, {Kind: syncrun.Import, State: syncrun.Running}}, stored)
			})
		}
	}
}

// A resume goes on in the run that was paused or given up, and its failure is over.
func TestSiteStreamImportsResumeGoesOnInTheSyncRun(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"paused": fixtures.ConnectionTidewaterHaltedDeskID,
		"failed": fixtures.ConnectionTidewaterGivenUpDeskID,
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := newTideEnv(t, adapterExecution(t, newClosureDesk().Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
				before := env.runsOf(t, connectionID, "closures")

				_, err := owner.SiteStreamImportsResume(t.Context(), siteapi.SiteStreamImportsResumeParams(closuresOf(connectionID)))

				require.NoError(t, err)
				runs := env.runsOf(t, connectionID, "closures")
				stored, ids := storedRuns(runs), runIDs(runs)
				require.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Counts: runCounts{Created: 1}}}, stored)
				assert.Equal(t, []int64{connectionID}, ids)
				assert.Equal(t, before[0].StartedAt, runs[0].StartedAt)
			})
		}
	}
}

// A hold ends no run: the same one goes on once it is lifted.
func TestSiteAHoldKeepsTheSyncRun(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		move         func(ctx context.Context, owner *siteapi.Client, at streamImportAt) error
	}{
		"the import is paused": {fixtures.ConnectionTidewaterHalfwayDeskID, func(ctx context.Context, owner *siteapi.Client, at streamImportAt) error {
			_, err := owner.SiteStreamImportsPause(ctx, siteapi.SiteStreamImportsPauseParams(at))
			return err
		}},
		"the Connection is paused": {fixtures.ConnectionTidewaterHalfwayDeskID, func(ctx context.Context, owner *siteapi.Client, at streamImportAt) error {
			_, err := owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: at.WorkspaceID, ConnectionID: at.ConnectionID})
			return err
		}},
		"the Connection is resumed": {fixtures.ConnectionTidewaterRestingDeskID, func(ctx context.Context, owner *siteapi.Client, at streamImportAt) error {
			_, err := owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams{WorkspaceID: at.WorkspaceID, ConnectionID: at.ConnectionID})
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			err := tc.move(t.Context(), owner, closuresOf(tc.connectionID))

			require.NoError(t, err)
			runs := env.runsOf(t, tc.connectionID, "closures")
			stored, ids := storedRuns(runs), runIDs(runs)
			assert.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Counts: runCounts{Created: 1}}}, stored)
			assert.Equal(t, []int64{tc.connectionID}, ids)
		})
	}
}

func TestSiteStreamImportsUpdateStopsTheSyncRunOfTheOldSettings(t *testing.T) {
	env, _ := newCustomerStore(t, shopify.ID, false)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := fakeCustomerImportForm(gofakeit.New(1))
	form.SyncMode, form.Mode = "all", siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll)

	_, err := owner.SiteStreamImportsUpdate(t.Context(), form, siteapi.SiteStreamImportsUpdateParams(customersOf(fixtures.ConnectionTidewaterChosenCustomersID)))

	require.NoError(t, err)
	runs := env.runsOf(t, fixtures.ConnectionTidewaterChosenCustomersID, "customers")
	stored := storedRuns(runs)
	assert.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Stopped, Ended: true}}, stored)
}

func TestASyncRunRecordsAnImportReadToItsEnd(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := newTideEnv(t, adapterExecution(t, newClosureDesk().Provider(), mode))
			before := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")

			env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
			stored, ids := storedRuns(runs), runIDs(runs)
			require.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Created: 2, Skipped: 2}, Ended: true}}, stored)
			assert.Equal(t, []int64{fixtures.ConnectionTidewaterStartedDeskID}, ids)
			assert.Equal(t, before[0].StartedAt, runs[0].StartedAt)
			assert.WithinDuration(t, env.clock.Now(), *runs[0].FinishedAt, time.Second)
		})
	}
}

// What an earlier run brought is not brought again, and that run stays as it ended.
func TestASyncRunOfAnImportReadAgainSkipsWhatItHas(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			desk.PersonEmail = fixtures.ContactLedgerlineReaderEmail
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))

			env.workIn(t.Context(), fixtures.LedgerlineID, fixtures.ConnectionLedgerlineRereadID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineRereadID, "closures")
			stored := storedRuns(runs)
			assert.Equal(t, []storedRun{
				{Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Created: 2, Skipped: 2}, Ended: true},
				{Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Skipped: 4}, Ended: true},
			}, stored)
		})
	}
}

// A failed read says why the run waits, and the eighth in a row ends it. What the Provider said stays with it.
func TestASyncRunRecordsAFailedRead(t *testing.T) {
	waiting := storedRun{Kind: syncrun.Import, State: syncrun.Running, Counts: runCounts{Created: 1}, Code: syncrun.ServiceUnavailable}
	failed := waiting
	failed.State, failed.Ended = syncrun.Failed, true
	for name, tc := range map[string]struct {
		connectionID int64
		want         storedRun
	}{
		"the first": {fixtures.ConnectionTidewaterHalfwayDeskID, waiting},
		"the last":  {fixtures.ConnectionTidewaterFailingDeskID, failed},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				desk := newClosureDesk()
				desk.betweenPages = func() error { return errors.New(providerText) }
				env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))
				logs := captureLogs(t)

				env.work(t.Context(), tc.connectionID, "closures")

				runs := env.runsOf(t, tc.connectionID, "closures")
				stored := storedRuns(runs)
				assert.Equal(t, []storedRun{tc.want}, stored)
				requireNothingTold(t, runs, logs)
			})
		}
	}
}

// The retry that reads the page goes on in the run whose reads failed, and its failure is over.
func TestASyncRunGoesOnAfterItsFailedReads(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			desk.PersonEmail = fixtures.ContactLedgerlineReaderEmail
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))
			before := env.runsOf(t, fixtures.ConnectionLedgerlineRecoveringID, "closures")

			env.workIn(t.Context(), fixtures.LedgerlineID, fixtures.ConnectionLedgerlineRecoveringID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineRecoveringID, "closures")
			stored, ids := storedRuns(runs), runIDs(runs)
			require.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Created: 1, Skipped: 3}, Ended: true}}, stored)
			assert.Equal(t, runIDs(before), ids)
			assert.Equal(t, before[0].StartedAt, runs[0].StartedAt)
		})
	}
}

// unansweredRun is the run of an import whose first read did not get through to the service.
var unansweredRun = []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Code: syncrun.ServiceUnavailable}}

func TestASyncRunKeepsNoTextOfAFailedCheck(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			desk.broken.Store(true)
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))
			logs := captureLogs(t)

			env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
			stored := storedRuns(runs)
			assert.Equal(t, unansweredRun, stored)
			requireNothingTold(t, runs, logs)
		})
	}
}

func TestASyncRunKeepsNoTextOfAFailedRefresh(t *testing.T) {
	env := newGrantStore(t, (&storeOAuthFixture{}).reply, false)
	env.store.broken.Store(true)
	logs := captureLogs(t)

	env.workIn(t.Context(), fixtures.LedgerlineID, fixtures.ConnectionLedgerlineStoreID, "customers")

	runs := env.runsOf(t, fixtures.ConnectionLedgerlineStoreID, "customers")
	stored := storedRuns(runs)
	assert.Equal(t, unansweredRun, stored)
	requireNothingTold(t, runs, logs)
}

// refusingDesk makes the desk answer every read with issue.
type refusingDesk struct {
	*hookedDesk

	issue v1.IssueKind
}

func (d *refusingDesk) Provider() providerexec.Provider {
	provider := d.hookedDesk.Provider()
	provider.ImportStreams = d
	return provider
}

func (d *refusingDesk) ReadImportPage(context.Context, *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: d.issue}}, nil
}

func TestASyncRunNamesTheIssueOfAFailedRead(t *testing.T) {
	for name, tc := range map[string]struct {
		issue v1.IssueKind
		want  syncrun.ErrorCode
	}{
		"the key is refused":          {v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, syncrun.AuthorizationRejected},
		"the account may not read":    {v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED, syncrun.PermissionDenied},
		"the service is not set up":   {v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, syncrun.SetupRequired},
		"the request itself is wrong": {v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED, syncrun.RequestRefused},
	} {
		t.Run(name, func(t *testing.T) {
			desk := &refusingDesk{hookedDesk: newClosureDesk().hookedDesk, issue: tc.issue}
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))

			env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
			stored := storedRuns(runs)
			assert.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Code: tc.want}}, stored)
		})
	}
}

// unfitDesk gives the desk's stream of Events a record it cannot hold.
type unfitDesk struct{ *hookedDesk }

func (p unfitDesk) Provider() providerexec.Provider {
	provider := p.hookedDesk.Provider()
	provider.ImportStreams = p
	return provider
}

func (unfitDesk) ReadImportPage(context.Context, *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
		{Effect: &v1.ImportOperation_Customer{Customer: &v1.Customer{ExternalId: "person-1"}}},
	}}, nil
}

func TestASyncRunNamesRecordsTheAppCannotTake(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(unfitDesk{newClosureDesk().hookedDesk}.Provider()))

	env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

	runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
	stored := storedRuns(runs)
	assert.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Code: syncrun.RecordsRejected}}, stored)
}

// untimedDesk gives the desk's stream of Events a page whose first Event has no time.
type untimedDesk struct{ *hookedDesk }

func (p untimedDesk) Provider() providerexec.Provider {
	provider := p.hookedDesk.Provider()
	provider.ImportStreams = p
	return provider
}

func (untimedDesk) ReadImportPage(context.Context, *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	closed := func(id string, at *timestamppb.Timestamp) *v1.ImportOperation {
		return &v1.ImportOperation{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
			MessageId: id, Email: fixtures.ContactTidewaterReaderEmail, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK, OccurredAt: at,
			Operation: &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Ticket Closed"}},
		}}}
	}
	return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
		closed("untimed", nil), closed("timed", timestamppb.New(time.Now().Add(-time.Hour))),
	}}, nil
}

func TestASyncRunSkipsARecordTheAppRefusesAndTakesTheRest(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(untimedDesk{newClosureDesk().hookedDesk}.Provider()))

	env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

	runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
	stored := storedRuns(runs)
	assert.Equal(t, []storedRun{{
		Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Created: 1, Skipped: 1},
		Skipped: "untimed", Reason: syncrun.DataInvalid, Ended: true,
	}}, stored)
}

// gappedDesk gives the desk's stream of Events a first page of records it cannot return and nothing
// else, and a second with one Event between two more of them.
type gappedDesk struct{ *hookedDesk }

func unreturned(id string, reason v1.SkippedRecordReason) *v1.ImportOperation {
	return &v1.ImportOperation{Effect: &v1.ImportOperation_Skipped{Skipped: &v1.SkippedRecord{ExternalId: id, Reason: reason}}}
}

func (p gappedDesk) Provider() providerexec.Provider {
	provider := p.hookedDesk.Provider()
	provider.ImportStreams = p
	return provider
}

func (gappedDesk) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if len(req.GetCheckpoint()) == 0 {
		return &v1.ReadImportPageResponse{Checkpoint: []byte("past the gap"), Operations: []*v1.ImportOperation{
			unreturned("gone", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID),
			unreturned("", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID),
		}}, nil
	}
	return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
		unreturned("gone-too", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID),
		{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
			MessageId: "kept", Email: fixtures.ContactTidewaterReaderEmail, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK,
			OccurredAt: timestamppb.New(time.Now().Add(-time.Hour)),
			Operation:  &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Ticket Closed"}},
		}}},
		unreturned("in-points", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE),
	}}, nil
}

func TestASyncRunSkipsARecordTheAdapterCannotReturnAndGoesOn(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := newTideEnv(t, adapterExecution(t, gappedDesk{newClosureDesk().hookedDesk}.Provider(), mode))

			env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

			runs := env.runsOf(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
			stored := storedRuns(runs)
			assert.Equal(t, []storedRun{{
				Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Created: 1, Skipped: 4},
				Skipped: "in-points", Reason: syncrun.RecordUnsupported, Ended: true,
			}}, stored)
		})
	}
}

// The support desk's paid orders hold one in points, which the contract cannot carry.
func TestASyncRunCountsAnOrderTheAdapterCannotReturn(t *testing.T) {
	env := newTideEnv(t, managedSupportDeskExecution(t, &integrationstest.ManagedSupportDesk{}))

	env.workIn(t.Context(), fixtures.LedgerlineID, fixtures.ConnectionLedgerlineOrdersID, "orders")

	runs := env.runsOf(t, fixtures.ConnectionLedgerlineOrdersID, "orders")
	stored := storedRuns(runs)
	assert.Equal(t, []storedRun{{
		Kind: syncrun.Import, State: syncrun.Succeeded, Counts: runCounts{Processed: 1, Skipped: 1},
		Skipped: "desk-order-2", Reason: syncrun.RecordUnsupported, Ended: true,
	}}, stored)
}

// A run is kept for 30 days after it finished, and one that goes on for as long as it does.
func TestSyncRunsEndThirtyDaysAfterTheyFinished(t *testing.T) {
	env := newTideEnv(t)
	// test writes: the daily sweep is the operation under test
	env.EnqueueJob(t, jobs.PruneSyncRunsArgs{})

	env.PerformEnqueuedJobs(t, jobs.PruneSyncRunsArgs{})

	runs := env.runsOf(t, fixtures.ConnectionLedgerlineAgedID, "closures")
	ids := runIDs(runs)
	assert.Equal(t, []int64{fixtures.SyncRunLedgerlineAgedRecentID, fixtures.SyncRunLedgerlineAgedRunningID}, ids)
}

// newChangingFeedEnv is the app over the changing feeds of Ledgerline and Tidewater, whose reconciliations are due in a
// year: its clock stands a day after that.
func newChangingFeedEnv(t *testing.T, mode string) (*tideEnv, *changingFeed) {
	t.Helper()
	feed := &changingFeed{ChangingFeed: &integrationstest.ChangingFeed{Interval: time.Hour}}
	env := newTideEnv(t, adapterExecution(t, feed.Provider(), mode))
	env.clock.Advance(366 * 24 * time.Hour)
	return env, feed
}

// reconcile runs the job of the people of a feed of Ledgerline once.
func (e *tideEnv) reconcile(t *testing.T, connectionID int64) {
	t.Helper()
	e.workIn(t.Context(), fixtures.LedgerlineID, connectionID, integrationstest.ChangingFeedPeople)
}

var (
	importedRun = storedRun{Kind: syncrun.Import, State: syncrun.Succeeded, Ended: true}
	quietRun    = storedRun{Kind: syncrun.Reconciliation, State: syncrun.Succeeded, Ended: true}
	outageRun   = storedRun{Kind: syncrun.Reconciliation, State: syncrun.Failed, Code: syncrun.ServiceUnavailable, Ended: true}
)

// Of the reconciliations in a row that found nothing only the newest is kept (ADR 0350).
func TestAQuietReconciliationReplacesTheQuietOneBefore(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, _ := newChangingFeedEnv(t, mode)

			env.reconcile(t, fixtures.ConnectionLedgerlineQuietFeedID)

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineQuietFeedID, integrationstest.ChangingFeedPeople)
			stored := storedRuns(runs)
			require.Equal(t, []storedRun{importedRun, quietRun}, stored)
			assert.WithinDuration(t, env.clock.Now(), runs[1].StartedAt, time.Second)
		})
	}
}

// Two changes are two pages of one window, and one run.
func TestAReconciliationOfTwoPagesIsOneSyncRun(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, feed := newChangingFeedEnv(t, mode)
			changed := env.clock.Now().Add(-time.Hour)
			feed.ChangeCustomer(&v1.Customer{ExternalId: "person-1", Email: "one@example.com"}, changed)
			feed.ChangeCustomer(&v1.Customer{ExternalId: "person-2", Email: "two@example.com"}, changed.Add(time.Minute))

			env.reconcile(t, fixtures.ConnectionLedgerlineQuietFeedID)

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineQuietFeedID, integrationstest.ChangingFeedPeople)
			stored := storedRuns(runs)
			assert.Equal(t, []storedRun{
				importedRun, quietRun, {Kind: syncrun.Reconciliation, State: syncrun.Succeeded, Counts: runCounts{Created: 2}, Ended: true},
			}, stored)
			// Both pages are of the window since the stream's last one; the second goes on after the first record.
			from, until := "2026-01-01T00:00:00Z", env.clock.Now().Add(-2*time.Minute).UTC().Truncate(time.Second).Format(time.RFC3339Nano)
			after := changed.UTC().Format("2006-01-02T15:04:05.000000000") + "|person-1"
			windows := feed.windowsRead()
			assert.Equal(t, []windowRead{{From: from, Until: until}, {From: from, Until: until, Checkpoint: after}}, windows)
		})
	}
}

func TestAnOutageOpensAFailedSyncRun(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, feed := newChangingFeedEnv(t, mode)
			feed.outage.Store(true)
			logs := captureLogs(t)

			env.reconcile(t, fixtures.ConnectionLedgerlineQuietFeedID)

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineQuietFeedID, integrationstest.ChangingFeedPeople)
			stored := storedRuns(runs)
			require.Equal(t, []storedRun{importedRun, quietRun, outageRun}, stored)
			assert.WithinDuration(t, env.clock.Now(), runs[2].StartedAt, time.Second)
			assert.WithinDuration(t, env.clock.Now(), *runs[2].FinishedAt, time.Second)
			requireNothingTold(t, runs, logs)
		})
	}
}

// The retries of an outage are one run, which lasts from the first failure to the last.
func TestARetryOfAnOutageExtendsItsSyncRun(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, feed := newChangingFeedEnv(t, mode)
			feed.outage.Store(true)
			logs := captureLogs(t)
			before := env.runsOf(t, fixtures.ConnectionLedgerlineBrokenFeedID, integrationstest.ChangingFeedPeople)

			env.reconcile(t, fixtures.ConnectionLedgerlineBrokenFeedID)

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineBrokenFeedID, integrationstest.ChangingFeedPeople)
			stored, ids := storedRuns(runs), runIDs(runs)
			require.Equal(t, []storedRun{importedRun, outageRun}, stored)
			assert.Equal(t, runIDs(before), ids)
			assert.Equal(t, before[1].StartedAt, runs[1].StartedAt)
			assert.WithinDuration(t, env.clock.Now(), *runs[1].FinishedAt, time.Second)
			requireNothingTold(t, runs, logs)
		})
	}
}

func TestTheEndOfAnOutageOpensANewSyncRun(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, _ := newChangingFeedEnv(t, mode)

			env.reconcile(t, fixtures.ConnectionLedgerlineBrokenFeedID)

			runs := env.runsOf(t, fixtures.ConnectionLedgerlineBrokenFeedID, integrationstest.ChangingFeedPeople)
			stored := storedRuns(runs)
			assert.Equal(t, []storedRun{importedRun, outageRun, quietRun}, stored)
		})
	}
}
