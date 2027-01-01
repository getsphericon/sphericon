package site_test

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// hookedDesk is the support desk whose second history page a test meets before it is read: the
// boundary between its two pages, with the same time on both sides.
type hookedDesk struct {
	*integrationstest.LifecycleSupportDesk

	// betweenPages, when set, runs on each read past the first page; its error is the read's.
	betweenPages func() error
	// down answers every account check as an outage.
	down atomic.Bool
	// throttled answers every account check as a throttle.
	throttled atomic.Bool
	// broken fails every account check with a text only the Provider knows.
	broken atomic.Bool
	checks atomic.Int32
}

// errThrottledPage makes betweenPages answer the read as a throttle of the service.
var errThrottledPage = errors.New("the desk throttles the read")

func (d *hookedDesk) Provider() providerexec.Provider {
	provider := d.LifecycleSupportDesk.Provider()
	provider.Connection, provider.ImportStreams = d, d
	return provider
}

func (d *hookedDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	d.checks.Add(1)
	if d.broken.Load() {
		return nil, errors.New(providerText)
	}
	if d.down.Load() {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	}
	if d.throttled.Load() {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED}}, nil
	}
	return d.LifecycleSupportDesk.CheckConnection(ctx, req)
}

func (d *hookedDesk) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if len(req.GetCheckpoint()) != 0 && d.betweenPages != nil {
		err := d.betweenPages()
		if errors.Is(err, errThrottledPage) {
			return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED}}, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return d.LifecycleSupportDesk.ReadImportPage(ctx, req)
}

// streamImportAt is the address of one stream's import, as the site operations take it.
type streamImportAt = siteapi.SiteStreamImportsGetParams

// saveImport saves what the import at reads.
func saveStreamImport(t *testing.T, client *siteapi.Client, at streamImportAt, input *siteapi.SetStreamImportInput) *siteapi.StreamImport {
	t.Helper()
	// test writes: configure the import the test runs.
	saved, err := client.SiteStreamImportsUpdate(t.Context(), input, siteapi.SiteStreamImportsUpdateParams(at))
	require.NoError(t, err)
	return saved
}

// tideEnv is the app over the Workspace Tidewater, which has one Connection for each state an import, a
// reconciliation or an authorization may be in. Its clock stands half an hour after what the fixtures have due.
type tideEnv struct {
	*testhelper.TestEnv

	clock *testhelper.Clock
}

func newTideEnv(t *testing.T, opts ...testhelper.Option) *tideEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, append([]testhelper.Option{testhelper.WithClock(clock.Now)}, opts...)...)
	clock.Set(env.FixturesNow().Add(90 * time.Minute))
	return &tideEnv{TestEnv: env, clock: clock}
}

// work runs the job of the stream once, for a minute at most.
func (e *tideEnv) work(ctx context.Context, connectionID int64, stream string) jobrun.Outcome {
	return e.workIn(ctx, fixtures.TidewaterID, connectionID, stream)
}

// workIn is work for a stream of another Workspace.
func (e *tideEnv) workIn(ctx context.Context, workspaceID, connectionID int64, stream string) jobrun.Outcome {
	queue := connections.StreamReadArgs{}.InsertOpts().Queue
	ctx = providerexecutor.InWorkers(ctx, queue, jobs.Queues()[queue].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*connections.Module](e.TestEnv).WorkStream(ctx, scoped.New(e.DB, workspaceID),
		connections.ImportTarget{ConnectionID: connectionID, StreamID: stream}, e.clock.Now().Add(time.Minute))
}

func (e *tideEnv) streamRow(t *testing.T, connectionID int64, stream string) *ent.ConnectionImportStream {
	t.Helper()
	row, err := e.Unscoped.ConnectionImportStream.Query().
		Where(connectionimportstream.ConnectionID(connectionID), connectionimportstream.StreamID(stream)).Only(t.Context())
	require.NoError(t, err)
	return row
}

// runsOf are the Sync runs of the stream, oldest first.
func (e *tideEnv) runsOf(t *testing.T, connectionID int64, stream string) []*ent.ConnectionSyncRun {
	t.Helper()
	rows, err := e.Unscoped.ConnectionSyncRun.Query().
		Where(connectionsyncrun.ConnectionID(connectionID), connectionsyncrun.StreamID(stream)).
		Order(ent.Asc(connectionsyncrun.FieldID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// tickets are the tickets of the closures recorded in Tidewater.
func (e *tideEnv) tickets(t *testing.T) []any {
	t.Helper()
	rows, err := e.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TidewaterID), event.Action("Ticket Closed")).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Event, _ int) any { return row.Properties["ticket"] })
}

// closureDesk is the support desk of Tidewater, which tells where each read of its closures started.
type closureDesk struct {
	*hookedDesk

	reads []string
}

func newClosureDesk() *closureDesk {
	return &closureDesk{hookedDesk: &hookedDesk{LifecycleSupportDesk: &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactTidewaterReaderEmail}}}
}

func (d *closureDesk) Provider() providerexec.Provider {
	provider := d.hookedDesk.Provider()
	provider.ImportStreams = d
	return provider
}

func (d *closureDesk) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	d.reads = append(d.reads, string(req.GetCheckpoint()))
	return d.hookedDesk.ReadImportPage(ctx, req)
}

// secondPage is where the history of the desk goes on after its first page.
const secondPage = "\x00\xff\x2a"

// executionModes are the ways the app reaches an adapter.
var executionModes = []string{"embedded", "grpc"}

func adapterExecution(t *testing.T, provider providerexec.Provider, mode string) testhelper.Option {
	t.Helper()
	if mode == "grpc" {
		return testhelper.ConfiguredProviderExecution(t, provider)
	}
	return testhelper.WithEmbeddedProvider(provider)
}

func closuresOf(connectionID int64) streamImportAt {
	return streamImportAt{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(connectionID), StreamID: "closures"}
}

// queuedReads are the Connections whose streams wait for a worker.
func (e *tideEnv) queuedReads(t *testing.T) []int64 {
	t.Helper()
	return lo.Map(e.JobsOf(t, connections.StreamReadArgs{}.Kind()), func(args map[string]any, _ int) int64 {
		return int64(args["connection_id"].(float64))
	})
}

// A start reads the history from its beginning, also of an import that ended or was given up.
func TestSiteStreamImportsStart(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"before its first run": fixtures.ConnectionTidewaterIdleDeskID,
		"read to its end":      fixtures.ConnectionTidewaterFinishedDeskID,
		"on hold":              fixtures.ConnectionTidewaterHaltedDeskID,
		"given up":             fixtures.ConnectionTidewaterGivenUpDeskID,
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := newTideEnv(t, adapterExecution(t, newClosureDesk().Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

				started, err := owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(closuresOf(connectionID)))

				require.NoError(t, err)
				assert.Equal(t, siteapi.StreamImportStateRunning, started.State)
				assert.Equal(t, siteapi.StreamImportProgress{}, started.Progress)
				row := env.streamRow(t, connectionID, "closures")
				assert.Empty(t, row.Checkpoint)
				queued := env.queuedReads(t)
				assert.Equal(t, []int64{connectionID}, queued)
			})
		}
	}
}

// A Member without the Permission sees a run and moves none.
func TestSiteStreamImportsAreMovedByWhoManagesIntegrations(t *testing.T) {
	type move func(ctx context.Context, member *siteapi.Client, at streamImportAt) error
	for name, tc := range map[string]struct {
		connectionID int64
		move         move
	}{
		"start": {fixtures.ConnectionTidewaterIdleDeskID, func(ctx context.Context, member *siteapi.Client, at streamImportAt) error {
			_, err := member.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams(at))
			return err
		}},
		"pause": {fixtures.ConnectionTidewaterHalfwayDeskID, func(ctx context.Context, member *siteapi.Client, at streamImportAt) error {
			_, err := member.SiteStreamImportsPause(ctx, siteapi.SiteStreamImportsPauseParams(at))
			return err
		}},
		"resume": {fixtures.ConnectionTidewaterHaltedDeskID, func(ctx context.Context, member *siteapi.Client, at streamImportAt) error {
			_, err := member.SiteStreamImportsResume(ctx, siteapi.SiteStreamImportsResumeParams(at))
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			member := env.SiteActor(t, fixtures.TidewaterMemberEmail)
			before := env.streamRow(t, tc.connectionID, "closures")

			err := tc.move(t.Context(), member, closuresOf(tc.connectionID))

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			after := env.streamRow(t, tc.connectionID, "closures")
			assert.Equal(t, before.ImportState, after.ImportState)
			assert.Equal(t, before.Revision, after.Revision)
		})
	}
}

// An import that runs is not started beside itself, and one of a held Connection waits for it: paused by a
// Member, or stopped since its settings cannot be read (ADR 0349).
func TestSiteStreamImportsStartIsRefused(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"while it runs":          fixtures.ConnectionTidewaterHalfwayDeskID,
		"of a paused Connection": fixtures.ConnectionTidewaterRestingDeskID,
		"of a stopped one":       fixtures.ConnectionTidewaterUnreadableDeskID,
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			before := env.streamRow(t, connectionID, "closures")

			_, err := owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(closuresOf(connectionID)))

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			after := env.streamRow(t, connectionID, "closures")
			assert.Equal(t, before.Checkpoint, after.Checkpoint)
			assert.Equal(t, before.Revision, after.Revision)
		})
	}
}

func TestSiteStreamImportsPauseKeepsThePosition(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	paused, err := owner.SiteStreamImportsPause(t.Context(), siteapi.SiteStreamImportsPauseParams(closuresOf(fixtures.ConnectionTidewaterHalfwayDeskID)))

	require.NoError(t, err)
	assert.Equal(t, siteapi.StreamImportStatePaused, paused.State)
	assert.Equal(t, siteapi.StreamImportProgress{Created: 1}, paused.Progress)
	row := env.streamRow(t, fixtures.ConnectionTidewaterHalfwayDeskID, "closures")
	assert.Equal(t, secondPage, string(row.Checkpoint))
}

func TestSiteStreamImportsResumeGoesOnFromThePosition(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"paused": fixtures.ConnectionTidewaterHaltedDeskID,
		"failed": fixtures.ConnectionTidewaterGivenUpDeskID,
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := newTideEnv(t, adapterExecution(t, newClosureDesk().Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

				resumed, err := owner.SiteStreamImportsResume(t.Context(), siteapi.SiteStreamImportsResumeParams(closuresOf(connectionID)))

				require.NoError(t, err)
				assert.Equal(t, siteapi.StreamImportStateRunning, resumed.State)
				assert.Equal(t, siteapi.StreamImportProgress{Created: 1}, resumed.Progress)
				row := env.streamRow(t, connectionID, "closures")
				assert.Equal(t, secondPage, string(row.Checkpoint))
				assert.Zero(t, row.Progress.Failures, "the failures before are not counted against it")
				queued := env.queuedReads(t)
				assert.Equal(t, []int64{connectionID}, queued)
			})
		}
	}
}

func TestSiteStreamImportsResumeIsRefused(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"with nothing to resume": fixtures.ConnectionTidewaterFinishedDeskID,
		"of a paused Connection": fixtures.ConnectionTidewaterRestingDeskID,
		"of a stopped one":       fixtures.ConnectionTidewaterUnreadableDeskID,
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			before := env.streamRow(t, connectionID, "closures")

			_, err := owner.SiteStreamImportsResume(t.Context(), siteapi.SiteStreamImportsResumeParams(closuresOf(connectionID)))

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			after := env.streamRow(t, connectionID, "closures")
			assert.Equal(t, before.ImportState, after.ImportState)
			assert.Equal(t, before.Revision, after.Revision)
		})
	}
}

// A resume reads at once, though a try of the paused run still waits for its retry.
func TestSiteStreamImportsResumeReadsAtOnce(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	// test writes: no fixture holds a queued job, and the one that waits is what the resume must overtake
	_, err := testhelper.RiverClientOn(t, env.SQLDB).Insert(t.Context(), connections.StreamReadArgs{
		WorkspaceID: fixtures.TidewaterID, ConnectionID: fixtures.ConnectionTidewaterHaltedDeskID, StreamID: "closures",
	}, &river.InsertOpts{ScheduledAt: time.Now().Add(time.Hour)})
	require.NoError(t, err)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	_, err = owner.SiteStreamImportsResume(t.Context(), siteapi.SiteStreamImportsResumeParams(closuresOf(fixtures.ConnectionTidewaterHaltedDeskID)))

	require.NoError(t, err)
	waiting := lo.Map(env.JobRowsOf(t, connections.StreamReadArgs{}.Kind()), func(row *rivertype.JobRow, _ int) bool {
		return row.ScheduledAt.After(time.Now().Add(time.Minute))
	})
	assert.Equal(t, []bool{false}, waiting)
}

// The import of a held Connection reads as paused, which it is until the Connection goes on.
func TestSiteStreamImportsGetSaysWhereARunStands(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		want         siteapi.StreamImportState
	}{
		"running":                {fixtures.ConnectionTidewaterHalfwayDeskID, siteapi.StreamImportStateRunning},
		"of a paused Connection": {fixtures.ConnectionTidewaterRestingDeskID, siteapi.StreamImportStatePaused},
		"of a stopped one":       {fixtures.ConnectionTidewaterUnreadableDeskID, siteapi.StreamImportStatePaused},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
			member := env.SiteActor(t, fixtures.TidewaterMemberEmail)

			read, err := member.SiteStreamImportsGet(t.Context(), closuresOf(tc.connectionID))

			require.NoError(t, err)
			assert.Equal(t, tc.want, read.State)
			assert.Equal(t, siteapi.StreamImportProgress{Created: 1}, read.Progress)
		})
	}
}

// The second page of the history holds one closure of the first again, and one of a person nobody knows.
func TestAStreamImportReadsTheHistoryToItsEnd(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))

			outcome := env.work(t.Context(), fixtures.ConnectionTidewaterStartedDeskID, "closures")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			assert.Equal(t, []string{"", secondPage}, desk.reads)
			row := env.streamRow(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
			assert.Equal(t, importstream.Complete, row.ImportState)
			assert.Equal(t, int64(2), row.Progress.Created)
			assert.Equal(t, int64(2), row.Progress.Skipped)
			tickets := env.tickets(t)
			assert.ElementsMatch(t, []any{"old-a", "old-b"}, tickets)
		})
	}
}

func TestAStreamImportGoesOnFromTheCommittedPage(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))

			outcome := env.work(t.Context(), fixtures.ConnectionTidewaterHalfwayDeskID, "closures")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			assert.Equal(t, []string{secondPage}, desk.reads)
			row := env.streamRow(t, fixtures.ConnectionTidewaterHalfwayDeskID, "closures")
			assert.Equal(t, importstream.Complete, row.ImportState)
		})
	}
}

// A failed read keeps what was read and is tried again, until eight in a row give the run up.
func TestAStreamImportCountsAFailedRead(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		outcome      jobrun.Outcome
		state        importstream.Phase
		failures     int
	}{
		"the first": {fixtures.ConnectionTidewaterHalfwayDeskID, jobrun.Outcome{Wait: 10 * time.Second}, importstream.InProgress, 1},
		"the last":  {fixtures.ConnectionTidewaterFailingDeskID, jobrun.Outcome{}, importstream.Failed, 8},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				desk := newClosureDesk()
				desk.betweenPages = func() error { return errors.New("desk outage") }
				env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))

				outcome := env.work(t.Context(), tc.connectionID, "closures")

				assert.Equal(t, tc.outcome, outcome)
				row := env.streamRow(t, tc.connectionID, "closures")
				assert.Equal(t, tc.state, row.ImportState)
				assert.Equal(t, tc.failures, row.Progress.Failures)
				assert.Equal(t, int64(1), row.Progress.Created)
				assert.Equal(t, secondPage, string(row.Checkpoint))
			})
		}
	}
}

// A run past the time of its job yields after the page it has read, and its next try goes on.
func TestAStreamImportYieldsAtItsTimeLimit(t *testing.T) {
	desk := newClosureDesk()
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	target := connections.ImportTarget{ConnectionID: fixtures.ConnectionTidewaterStartedDeskID, StreamID: "closures"}

	// test writes: the job is the operation under test
	outcome := testhelper.Module[*connections.Module](env.TestEnv).WorkStream(t.Context(), scoped.New(env.DB, fixtures.TidewaterID), target, env.clock.Now())

	assert.Equal(t, jobrun.Outcome{Yield: true}, outcome)
	assert.Equal(t, []string{""}, desk.reads)
	row := env.streamRow(t, fixtures.ConnectionTidewaterStartedDeskID, "closures")
	assert.Equal(t, importstream.InProgress, row.ImportState)
	assert.Equal(t, secondPage, string(row.Checkpoint))
}

// The page that is being read while the import or its Connection is held moves nothing.
func TestAPageReadWhileItsImportIsHeldIsDropped(t *testing.T) {
	const desk = fixtures.ConnectionTidewaterHalfwayDeskID
	for name, tc := range map[string]struct {
		hold  func(ctx context.Context, owner *siteapi.Client) error
		state importstream.Phase
	}{
		"the import is paused": {func(ctx context.Context, owner *siteapi.Client) error {
			_, err := owner.SiteStreamImportsPause(ctx, siteapi.SiteStreamImportsPauseParams(closuresOf(desk)))
			return err
		}, importstream.Paused},
		"its Connection is paused": {func(ctx context.Context, owner *siteapi.Client) error {
			_, err := owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(desk)})
			return err
		}, importstream.InProgress},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				adapter := newClosureDesk()
				env := newTideEnv(t, adapterExecution(t, adapter.Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
				ctx := context.WithoutCancel(t.Context())
				// test writes: the hold arrives while the page is read, which is the rule under test
				adapter.betweenPages = func() error { return tc.hold(ctx, owner) }

				outcome := env.work(t.Context(), desk, "closures")

				assert.Equal(t, jobrun.Outcome{}, outcome)
				assert.Equal(t, []string{secondPage}, adapter.reads)
				row := env.streamRow(t, desk, "closures")
				assert.Equal(t, tc.state, row.ImportState)
				assert.Equal(t, int64(1), row.Progress.Created)
				assert.Equal(t, secondPage, string(row.Checkpoint))
				runs := storedRuns(env.runsOf(t, desk, "closures"))
				assert.Equal(t, []storedRun{{Kind: syncrun.Import, State: syncrun.Running, Counts: runCounts{Created: 1}}}, runs)
				tickets := env.tickets(t)
				assert.Empty(t, tickets)
			})
		}
	}
}

// A Connection whose settings turn out unreadable stops alone (ADR 0349): its page is dropped as a paused
// Connection's is, and the import keeps its position.
func TestAPageReadWhileTheSettingsBecomeUnreadableIsDropped(t *testing.T) {
	const connectionID = fixtures.ConnectionTidewaterHalfwayDeskID
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	lost, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	desk := newClosureDesk()
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	ctx := context.WithoutCancel(t.Context())
	desk.betweenPages = func() error {
		review(ctx, t, env.TestEnv, lost, testhelper.RunningOnly(t, desk.Manifest()))
		return nil
	}

	outcome := env.work(t.Context(), connectionID, "closures")

	assert.Equal(t, jobrun.Outcome{}, outcome)
	row := env.streamRow(t, connectionID, "closures")
	assert.Equal(t, importstream.InProgress, row.ImportState)
	assert.Equal(t, int64(1), row.Progress.Created)
	assert.Equal(t, secondPage, string(row.Checkpoint))
	tickets := env.tickets(t)
	assert.Empty(t, tickets)
}

func TestAStreamImportOfAHeldConnectionReadsNothing(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"paused":  fixtures.ConnectionTidewaterRestingDeskID,
		"stopped": fixtures.ConnectionTidewaterUnreadableDeskID,
	} {
		t.Run(name, func(t *testing.T) {
			desk := newClosureDesk()
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))
			before := env.streamRow(t, connectionID, "closures")

			outcome := env.work(t.Context(), connectionID, "closures")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			assert.Empty(t, desk.reads)
			after := env.streamRow(t, connectionID, "closures")
			assert.Equal(t, before.Revision, after.Revision)
		})
	}
}

// The sweep queues every import that runs, so one goes on once its Connection is no longer held.
func TestTheSweepQueuesTheImportsThatMayRun(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	env.EnqueueJob(t, jobs.SweepStreamImportsArgs{})

	env.PerformEnqueuedJobs(t, jobs.SweepStreamImportsArgs{})

	desks := lo.Filter(env.queuedReads(t), func(id int64, _ int) bool {
		return id >= fixtures.ConnectionTidewaterIdleDeskID && id <= fixtures.ConnectionTidewaterUnreadableDeskID
	})
	assert.ElementsMatch(t, []int64{
		fixtures.ConnectionTidewaterStartedDeskID, fixtures.ConnectionTidewaterHalfwayDeskID, fixtures.ConnectionTidewaterFailingDeskID,
	}, desks)
}

// A service that throttles the account, or a read of it, has the import wait: nothing is counted
// against the run, which here has one failure left (ADR 0351).
func TestAStreamImportWaitsOutAThrottle(t *testing.T) {
	const connectionID = fixtures.ConnectionTidewaterFailingDeskID
	for name, throttle := range map[string]func(*closureDesk){
		"of the read":            func(d *closureDesk) { d.betweenPages = func() error { return errThrottledPage } },
		"of the check before it": func(d *closureDesk) { d.throttled.Store(true) },
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				desk := newClosureDesk()
				throttle(desk)
				env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))

				outcome := env.work(t.Context(), connectionID, "closures")

				env.assertPutOff(t, outcome, connectionID)
			})
		}
	}
}

// assertPutOff fails unless the job waits and its run, which has one failure left, counts none for it.
func (e *tideEnv) assertPutOff(t *testing.T, outcome jobrun.Outcome, connectionID int64) {
	t.Helper()
	require.NoError(t, outcome.Err)
	assert.Positive(t, outcome.Wait)
	row := e.streamRow(t, connectionID, "closures")
	assert.Equal(t, importstream.InProgress, row.ImportState)
	assert.Equal(t, 7, row.Progress.Failures)
	runs := lo.Map(e.runsOf(t, connectionID, "closures"), func(run *ent.ConnectionSyncRun, _ int) syncrun.State { return run.RunState })
	assert.Equal(t, []syncrun.State{syncrun.Running}, runs)
}
