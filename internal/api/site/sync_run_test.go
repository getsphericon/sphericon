package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// providerText is what only the Provider says: no row, answer or log line may carry it.
const providerText = "provider-secret-7f3a acct example@example.com"

// syncRunsPage reads a page of the runs of the stream at.
func syncRunsPage(t *testing.T, client *siteapi.Client, at streamImportAt, page, size int32) *siteapi.SiteStreamImportsListSyncRunsOK {
	t.Helper()
	runs, err := client.SiteStreamImportsListSyncRuns(t.Context(), siteapi.SiteStreamImportsListSyncRunsParams{
		WorkspaceID: at.WorkspaceID, ConnectionID: at.ConnectionID, StreamID: at.StreamID,
		Page: siteapi.NewOptInt32(page), PageSize: siteapi.NewOptInt32(size),
	})
	require.NoError(t, err)
	return runs
}

func syncRuns(t *testing.T, client *siteapi.Client, at streamImportAt) []siteapi.SyncRun {
	t.Helper()
	return syncRunsPage(t, client, at, 1, 50).Items
}

// ran is what of a run a test compares: everything but its identity and moments.
type ran struct {
	Kind     siteapi.SyncRunKind
	RunState siteapi.SyncRunState
	Counts   siteapi.StreamImportProgress
	Code     siteapi.SyncRunErrorCode
	Action   siteapi.SyncRunAction
}

func ranOf(runs []siteapi.SyncRun) []ran {
	return lo.Map(runs, func(run siteapi.SyncRun, _ int) ran {
		failure := run.Error.Or(siteapi.SyncRunError{})
		return ran{run.Kind, run.RunState, run.Counts, failure.Code, failure.Action}
	})
}

func importRun(result siteapi.SyncRunState, counts siteapi.StreamImportProgress) ran {
	return ran{Kind: siteapi.SyncRunKindImport, RunState: result, Counts: counts}
}

func reconciliationRun(result siteapi.SyncRunState, counts siteapi.StreamImportProgress) ran {
	return ran{Kind: siteapi.SyncRunKindReconciliation, RunState: result, Counts: counts}
}

func (r ran) because(code siteapi.SyncRunErrorCode, action siteapi.SyncRunAction) ran {
	r.Code, r.Action = code, action
	return r
}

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

func (d *deskImport) stream() streamImportAt {
	return streamImportAt{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"}
}

func TestSiteSyncRunsShowAFinishedImportAsOneRun(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		member := d.env.SiteActor(t, fixtures.MemberMaryEmail)
		before := syncRuns(t, member, d.stream())
		assert.Empty(t, before)

		runStreamImport(t, d.env, d.owner, d.stream())
		first := syncRuns(t, member, d.stream())
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 2, Skipped: 2})}, ranOf(first))
		finished, ok := first[0].FinishedAt.Get()
		require.True(t, ok)
		assert.False(t, time.Time(finished).Before(time.Time(first[0].StartedAt)))

		d.clock.Advance(time.Minute)
		runStreamImport(t, d.env, d.owner, d.stream())
		newest := syncRunsPage(t, member, d.stream(), 1, 1)
		assert.EqualValues(t, 2, newest.TotalItems)
		assert.EqualValues(t, 2, newest.TotalPages)
		assert.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Skipped: 4})}, ranOf(newest.Items))
		older := syncRunsPage(t, member, d.stream(), 2, 1)
		ids := lo.Map(older.Items, func(run siteapi.SyncRun, _ int) siteapi.EntityID { return run.ID })
		assert.Equal(t, []siteapi.EntityID{first[0].ID}, ids)
	})
}

func TestSiteSyncRunsKeepAFailedAndResumedImportAsOneRun(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		logs := captureLogs(t)
		var down atomic.Bool
		down.Store(true)
		d.desk.betweenPages = func() error {
			if down.Load() {
				return errors.New(providerText)
			}
			return nil
		}
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.work(t)
		unavailable := func(result siteapi.SyncRunState) ran {
			return importRun(result, siteapi.StreamImportProgress{Created: 1}).
				because(siteapi.SyncRunErrorCodeServiceUnavailable, siteapi.SyncRunActionWait)
		}
		waiting := syncRuns(t, d.owner, d.stream())
		require.Equal(t, []ran{unavailable(siteapi.SyncRunStateRunning)}, ranOf(waiting))
		assert.False(t, waiting[0].FinishedAt.IsSet())

		for range 7 {
			retryStreamImport(t, d.env, d.owner, d.stream())
		}
		failed := syncRuns(t, d.owner, d.stream())
		require.Equal(t, []ran{unavailable(siteapi.SyncRunStateFailed)}, ranOf(failed))
		assert.True(t, failed[0].FinishedAt.IsSet())
		answer, err := json.Marshal(failed)
		require.NoError(t, err)
		assert.NotContains(t, string(answer), "provider-secret")

		down.Store(false)
		_, err = d.resume(t.Context(), d.owner)
		require.NoError(t, err)
		resumed := syncRuns(t, d.owner, d.stream())
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{Created: 1})}, ranOf(resumed))
		assert.False(t, resumed[0].FinishedAt.IsSet())

		d.work(t)
		done := syncRuns(t, d.owner, d.stream())
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 2, Skipped: 2})}, ranOf(done))
		assert.Equal(t, failed[0].ID, done[0].ID)
		assert.Equal(t, failed[0].StartedAt, done[0].StartedAt)
		assert.NotContains(t, logs.String(), "provider-secret")
	})
}

// requireNothingTold says that neither the runs of the stream nor the log carry the Provider's text.
func requireNothingTold(t *testing.T, client *siteapi.Client, at streamImportAt, logs *logBuffer) {
	t.Helper()
	runs := syncRuns(t, client, at)
	answer, err := json.Marshal(runs)
	require.NoError(t, err)
	require.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{}).
		because(siteapi.SyncRunErrorCodeServiceUnavailable, siteapi.SyncRunActionWait)}, ranOf(runs))
	assert.NotContains(t, string(answer), "provider-secret")
	assert.NotContains(t, logs.String(), "provider-secret")
}

func TestSiteSyncRunsKeepNoTextOfAFailedCheck(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		logs := captureLogs(t)
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.desk.broken.Store(true)
		d.work(t)
		requireNothingTold(t, d.owner, d.stream(), logs)
	})
}

func TestSiteSyncRunsKeepNoTextOfAFailedRefresh(t *testing.T) {
	logs := captureLogs(t)
	d := newGrantDesk(t, (&storeOAuthFixture{}).reply)
	d.connect()
	customers := streamImportAt{WorkspaceID: acme(), ConnectionID: d.account, StreamID: "customers"}
	saveStreamImport(t, d.owner, customers, &siteapi.SetStreamImportInput{
		SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}, Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll),
	})
	// test writes: the run that will need a new access token.
	_, err := d.owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(customers))
	require.NoError(t, err)
	d.clock.Advance(time.Hour)
	d.store.broken.Store(true)
	d.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	requireNothingTold(t, d.owner, customers, logs)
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

func (d *refusingDesk) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if d.issue != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: d.issue}}, nil
	}
	return d.hookedDesk.ReadImportPage(ctx, req)
}

func TestSiteSyncRunsNameWhatToDoAboutAFailure(t *testing.T) {
	for issue, want := range map[v1.IssueKind]siteapi.SyncRunError{
		v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS: {Code: siteapi.SyncRunErrorCodeAuthorizationRejected, Action: siteapi.SyncRunActionAuthorize},
		v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:   {Code: siteapi.SyncRunErrorCodePermissionDenied, Action: siteapi.SyncRunActionAuthorize},
		v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:      {Code: siteapi.SyncRunErrorCodeSetupRequired, Action: siteapi.SyncRunActionRetry},
		v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:     {Code: siteapi.SyncRunErrorCodeRequestRefused, Action: siteapi.SyncRunActionWait},
	} {
		t.Run(issue.String(), func(t *testing.T) {
			d := setupImportOf(t, "embedded", func(desk *hookedDesk) providerexec.Provider {
				return (&refusingDesk{hookedDesk: desk, issue: issue}).Provider()
			})
			_, err := d.start(t.Context(), d.owner)
			require.NoError(t, err)
			d.work(t)
			runs := syncRuns(t, d.owner, d.stream())
			failure := lo.Map(runs, func(run siteapi.SyncRun, _ int) siteapi.SyncRunError { return run.Error.Value })
			assert.Equal(t, []siteapi.SyncRunError{want}, failure)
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

func TestSiteSyncRunsNameRecordsTheAppCannotTake(t *testing.T) {
	d := setupImportOf(t, "embedded", func(desk *hookedDesk) providerexec.Provider { return unfitDesk{desk}.Provider() })
	_, err := d.start(t.Context(), d.owner)
	require.NoError(t, err)
	d.work(t)
	runs := syncRuns(t, d.owner, d.stream())
	assert.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{}).
		because(siteapi.SyncRunErrorCodeRecordsRejected, siteapi.SyncRunActionRetry)}, ranOf(runs))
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
			MessageId: id, Email: fixtures.ContactAliceEmail, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK, OccurredAt: at,
			Operation: &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Ticket Closed"}},
		}}}
	}
	return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
		closed("untimed", nil), closed("timed", timestamppb.New(time.Now().Add(-time.Hour))),
	}}, nil
}

func TestSiteSyncRunsSkipARecordTheAppRefusesAndTakeTheRest(t *testing.T) {
	d := setupImportOf(t, "embedded", func(desk *hookedDesk) providerexec.Provider { return untimedDesk{desk}.Provider() })
	done := runStreamImport(t, d.env, d.owner, d.stream())
	assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	runs := syncRuns(t, d.owner, d.stream())
	require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 1})}, ranOf(runs))
	assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
		ID: "untimed", Reason: siteapi.SyncRunSkipReasonDataInvalid,
	}), runs[0].LastSkipped)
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
			MessageId: "kept", Email: fixtures.ContactAliceEmail, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK,
			OccurredAt: timestamppb.New(time.Now().Add(-time.Hour)),
			Operation:  &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Ticket Closed"}},
		}}},
		unreturned("in-points", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE),
	}}, nil
}

func TestSiteSyncRunsSkipARecordTheAdapterCannotReturnAndGoOn(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			d := setupImportOf(t, mode, func(desk *hookedDesk) providerexec.Provider { return gappedDesk{desk}.Provider() })
			done := runStreamImport(t, d.env, d.owner, d.stream())
			assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
			runs := syncRuns(t, d.owner, d.stream())
			require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 4})}, ranOf(runs))
			assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
				ID: "in-points", Reason: siteapi.SyncRunSkipReasonRecordUnsupported,
			}), runs[0].LastSkipped)
		})
	}
}

// The support desk's paid orders hold one in points, which the contract cannot carry.
func TestSiteSyncRunsCountAnOrderTheAdapterCannotReturn(t *testing.T) {
	env := testhelper.Setup(t, managedSupportDeskExecution(t, &integrationstest.ManagedSupportDesk{}, "embedded"))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: authorize the desk the test imports from.
	account, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.SupportDeskProviderID, Name: "Support desk", Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	orders := streamImportAt{WorkspaceID: acme(), ConnectionID: account.ID, StreamID: "orders"}
	// test writes: configure the stream the test imports.
	saveStreamImport(t, owner, orders, &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}})

	done := runStreamImport(t, env, owner, orders)

	assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	runs := syncRuns(t, owner, orders)
	require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Processed: 1, Skipped: 1})}, ranOf(runs))
	assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
		ID: "desk-order-2", Reason: siteapi.SyncRunSkipReasonRecordUnsupported,
	}), runs[0].LastSkipped)
}

func TestSiteSyncRunsStopWithANewStart(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		d.desk.betweenPages = func() error {
			d.desk.betweenPages = nil
			// test writes: a Member pauses while the second page is being read.
			_, err := d.pause(ctx, d.owner)
			assert.NoError(t, err)
			return nil
		}
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		first := importRun(siteapi.SyncRunStatePaused, siteapi.StreamImportProgress{Created: 1})
		paused := syncRuns(t, d.owner, d.stream())
		assert.Equal(t, []ran{first}, ranOf(paused))

		_, err = d.start(ctx, d.owner)
		require.NoError(t, err)
		first.RunState = siteapi.SyncRunStateStopped
		again := syncRuns(t, d.owner, d.stream())
		assert.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{}), first}, ranOf(again))
	})
}

func TestSiteSyncRunsFollowTheSettingsAndTheConnection(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	people := f.stream(integrationstest.ChangingFeedPeople)
	input := &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}, Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll)}
	saveStreamImport(t, f.owner, people, input)
	// test writes: the run whose end the test asserts.
	_, err := f.owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(people))
	require.NoError(t, err)
	connection := siteapi.SiteConnectionsGetParams{WorkspaceID: f.workspace, ConnectionID: f.connection}
	// test writes: pausing the Connection holds its runs.
	_, err = f.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams(connection))
	require.NoError(t, err)
	held := syncRuns(t, f.owner, people)
	assert.Equal(t, []ran{importRun(siteapi.SyncRunStatePaused, siteapi.StreamImportProgress{})}, ranOf(held))
	// test writes: and resuming it lets them run.
	_, err = f.owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams(connection))
	require.NoError(t, err)
	resumed := syncRuns(t, f.owner, people)
	assert.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{})}, ranOf(resumed))

	input.Mode = siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual)
	saveStreamImport(t, f.owner, people, input)
	changed := syncRuns(t, f.owner, people)
	assert.Equal(t, []ran{importRun(siteapi.SyncRunStateStopped, siteapi.StreamImportProgress{})}, ranOf(changed))

	// test writes: a deleted Connection takes its runs with it.
	require.NoError(t, f.owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams(connection)))
	_, err = f.owner.SiteStreamImportsListSyncRuns(t.Context(), siteapi.SiteStreamImportsListSyncRunsParams{
		WorkspaceID: f.workspace, ConnectionID: f.connection, StreamID: people.StreamID,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSyncRunsOfAReconciliationShowChangesAndOutages(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			logs := captureLogs(t)
			f := setupFeed(t, mode, time.Hour)
			people := f.stream(integrationstest.ChangingFeedPeople)
			f.importAll(t, integrationstest.ChangingFeedPeople)
			imported := importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{})
			quiet := reconciliationRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{})

			f.later(t, time.Hour)
			first := syncRuns(t, f.owner, people)
			require.Equal(t, []ran{quiet, imported}, ranOf(first))
			f.later(t, time.Hour)
			second := syncRuns(t, f.owner, people)
			require.Equal(t, []ran{quiet, imported}, ranOf(second), "of the checks that found nothing only the newest is kept")
			assert.True(t, time.Time(second[0].StartedAt).After(time.Time(first[0].StartedAt)))

			// Two changes are two pages of one window, and one run.
			f.changed(&v1.Customer{ExternalId: "person-1", Email: "one@example.com"}, -50*time.Minute)
			f.changed(&v1.Customer{ExternalId: "person-2", Email: "two@example.com"}, -49*time.Minute)
			f.later(t, time.Hour)
			found := reconciliationRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 2})
			changed := syncRuns(t, f.owner, people)
			require.Equal(t, []ran{found, quiet, imported}, ranOf(changed))

			f.feed.outage.Store(true)
			f.later(t, time.Hour)
			broken := reconciliationRun(siteapi.SyncRunStateFailed, siteapi.StreamImportProgress{}).
				because(siteapi.SyncRunErrorCodeServiceUnavailable, siteapi.SyncRunActionWait)
			began := syncRuns(t, f.owner, people)
			require.Equal(t, []ran{broken, found, quiet, imported}, ranOf(began))
			f.later(t, time.Hour)
			f.later(t, time.Hour)
			lasting := syncRuns(t, f.owner, people)
			require.Equal(t, []ran{broken, found, quiet, imported}, ranOf(lasting), "the retries are one run")
			assert.Equal(t, began[0].StartedAt, lasting[0].StartedAt)
			assert.True(t, time.Time(lasting[0].FinishedAt.Value).After(time.Time(began[0].FinishedAt.Value)))

			f.feed.outage.Store(false)
			f.later(t, time.Hour)
			recovered := syncRuns(t, f.owner, people)
			assert.Equal(t, []ran{quiet, broken, found, quiet, imported}, ranOf(recovered))
			assert.NotContains(t, logs.String(), "provider-secret")
		})
	}
}

func TestSiteSyncRunsEndThirtyDaysAfterTheyFinished(t *testing.T) {
	d := setupDeskImport(t, "embedded")
	runStreamImport(t, d.env, d.owner, d.stream())
	d.clock.Advance(20 * 24 * time.Hour)
	_, err := d.start(t.Context(), d.owner)
	require.NoError(t, err)
	d.clock.Advance(20 * 24 * time.Hour)

	d.env.EnqueueJob(t, jobs.PruneSyncRunsArgs{})
	d.env.PerformEnqueuedJobs(t, jobs.PruneSyncRunsArgs{})

	owner := d.env.SiteActor(t, fixtures.OwnerJohnEmail)
	kept := syncRuns(t, owner, d.stream())
	assert.Equal(t, []ran{importRun(siteapi.SyncRunStateRunning, siteapi.StreamImportProgress{})}, ranOf(kept))
}
