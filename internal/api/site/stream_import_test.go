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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

// deskImport is a configured, never started import of the desk's ticket closures.
type deskImport struct {
	env        *testhelper.TestEnv
	desk       *hookedDesk
	clock      *testhelper.Clock
	owner      *siteapi.Client
	workspace  siteapi.EntityID
	connection siteapi.EntityID
}

func setupDeskImport(t *testing.T, mode string) *deskImport {
	t.Helper()
	return setupImportOf(t, mode, (*hookedDesk).Provider)
}

// setupImportOf is setupDeskImport over the adapter wrap makes of the desk.
func setupImportOf(t *testing.T, mode string, wrap func(*hookedDesk) providerexec.Provider) *deskImport {
	t.Helper()
	desk := &hookedDesk{LifecycleSupportDesk: &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactAliceEmail}}
	adapter := wrap(desk)
	execution := testhelper.WithEmbeddedProvider(adapter)
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, adapter)
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now), supportDeskJourneyFixtures())
	d := &deskImport{env: env, desk: desk, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	// test writes: authorize the desk the test imports from.
	account, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.SupportDeskProviderID, Name: "Support desk", Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: d.workspace})
	require.NoError(t, err)
	d.connection = account.ID
	// test writes: configure the stream the test imports.
	saved, err := d.owner.SiteStreamImportsUpdate(t.Context(), &siteapi.SetStreamImportInput{
		SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{},
	}, siteapi.SiteStreamImportsUpdateParams{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
	require.NoError(t, err)
	require.Equal(t, siteapi.StreamImportStateIdle, saved.State)
	return d
}

func (d *deskImport) read(t *testing.T, client *siteapi.Client) *siteapi.StreamImport {
	t.Helper()
	run, err := client.SiteStreamImportsGet(t.Context(), siteapi.SiteStreamImportsGetParams{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
	require.NoError(t, err)
	return run
}

func (d *deskImport) start(ctx context.Context, client *siteapi.Client) (*siteapi.StreamImport, error) {
	// test writes: the run is the operation under test.
	return client.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
}

func (d *deskImport) pause(ctx context.Context, client *siteapi.Client) (*siteapi.StreamImport, error) {
	// test writes: the run is the operation under test.
	return client.SiteStreamImportsPause(ctx, siteapi.SiteStreamImportsPauseParams{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
}

func (d *deskImport) resume(ctx context.Context, client *siteapi.Client) (*siteapi.StreamImport, error) {
	// test writes: the run is the operation under test.
	return client.SiteStreamImportsResume(ctx, siteapi.SiteStreamImportsResumeParams{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
}

// work runs the queued imports until none waits to run at once.
func (d *deskImport) work(t *testing.T) {
	t.Helper()
	d.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
}

func (d *deskImport) assertRecordedOnce(t *testing.T) {
	t.Helper()
	history, err := d.owner.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceID: d.workspace, Action: siteapi.NewOptString("Ticket Closed")})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{`"old-a"`, `"old-b"`}, closureTickets(history.Items))
}

func inBothModes(t *testing.T, test func(t *testing.T, d *deskImport)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, setupDeskImport(t, mode)) })
	}
}

func TestSiteStreamImportRunsInTheBackground(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := t.Context()
		member := d.env.SiteActor(t, fixtures.MemberMaryEmail)
		_, err := d.start(ctx, member)
		testhelper.SiteRefusal(t, err, http.StatusForbidden)

		started, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		assert.Equal(t, siteapi.StreamImportStateRunning, started.State)
		_, err = d.start(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		now1 := d.read(t, member)
		assert.Equal(t, siteapi.StreamImportStateRunning, now1.State, "a Member without the Permission sees the run")
		_, err = d.pause(ctx, member)
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
		_, err = d.resume(ctx, member)
		testhelper.SiteRefusal(t, err, http.StatusForbidden)

		d.work(t)
		done := d.read(t, member)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
		assert.Equal(t, siteapi.StreamImportProgress{Created: 2, Skipped: 2}, done.Progress)
		d.assertRecordedOnce(t)
		_, err = d.resume(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)

		again, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		assert.Equal(t, siteapi.StreamImportProgress{}, again.Progress, "a new run starts from the beginning")
		d.work(t)
		now2 := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportProgress{Skipped: 4}, now2.Progress)
		d.assertRecordedOnce(t)
	})
}

func TestSiteStreamImportRetriesFromTheCommittedPage(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		var down atomic.Bool
		down.Store(true)
		d.desk.betweenPages = func() error {
			if down.Load() {
				return errors.New("desk outage")
			}
			return nil
		}
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.work(t)
		waiting := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateRunning, waiting.State)
		assert.EqualValues(t, 1, waiting.Progress.Created)

		down.Store(false)
		d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
		d.work(t)
		now3 := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, now3.State)
		d.assertRecordedOnce(t)
	})
}

func TestSiteStreamImportFailsAfterRepeatedFailuresAndResumes(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		down := true
		d.desk.betweenPages = func() error {
			if down {
				return errors.New("desk outage")
			}
			return nil
		}
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.work(t)
		for range 7 {
			d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
			d.work(t)
		}
		failed := d.read(t, d.owner)
		require.Equal(t, siteapi.StreamImportStateFailed, failed.State)
		assert.EqualValues(t, 1, failed.Progress.Created)

		down = false
		resumed, err := d.resume(t.Context(), d.owner)
		require.NoError(t, err)
		assert.Equal(t, siteapi.StreamImportStateRunning, resumed.State)
		d.work(t)
		now4 := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, now4.State)
		d.assertRecordedOnce(t)
	})
}

func TestSiteStreamImportContinuesPastItsTimeLimit(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		d.desk.betweenPages = func() error {
			d.clock.Advance(time.Hour)
			return nil
		}
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.work(t)
		now5 := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, now5.State)
		d.assertRecordedOnce(t)
	})
}

func TestSiteStreamImportPausesAndResumes(t *testing.T) {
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
		paused := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStatePaused, paused.State)
		assert.EqualValues(t, 1, paused.Progress.Created, "the page read while pausing moves nothing")

		_, err = d.resume(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		done := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
		assert.Equal(t, siteapi.StreamImportProgress{Created: 2, Skipped: 2}, done.Progress)
		d.assertRecordedOnce(t)
	})
}

func TestSiteStreamImportFollowsItsConnectionsPause(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		d.desk.betweenPages = func() error {
			d.desk.betweenPages = nil
			// test writes: a Member pauses the Connection while the second page is being read.
			_, err := d.owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
			assert.NoError(t, err)
			return nil
		}
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		paused := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStatePaused, paused.State)
		assert.EqualValues(t, 1, paused.Progress.Created)
		_, err = d.resume(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		_, err = d.start(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)

		_, err = d.owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
		require.NoError(t, err)
		d.env.EnqueueJob(t, jobs.SweepStreamImportsArgs{})
		d.env.PerformEnqueuedJobs(t, jobs.SweepStreamImportsArgs{}, connections.StreamReadArgs{})
		now6 := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, now6.State)
		d.assertRecordedOnce(t)
	})
}

// A Connection whose settings cannot be read stops alone (ADR 0349): its run waits, as a paused
// Connection's does, and goes on once the settings read again.
func TestSiteStreamImportWaitsForAStoppedConnection(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		keyset, err := secrets.GenerateKeysetBase64()
		require.NoError(t, err)
		lost, err := secrets.NewCipher(keyset)
		require.NoError(t, err)
		judge := func(cipher *secrets.Cipher) {
			// test writes: the background job of an Instance, with the key the settings open for or another.
			review(ctx, t, d.env, cipher, testhelper.RunningOnly(t, d.desk.Manifest()))
		}
		d.desk.betweenPages = func() error {
			d.desk.betweenPages = nil
			judge(lost)
			return nil
		}
		_, err = d.start(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		waiting := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStatePaused, waiting.State)
		assert.EqualValues(t, 1, waiting.Progress.Created)
		_, err = d.start(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		_, err = d.resume(ctx, d.owner)
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		d.env.EnqueueJob(t, jobs.SweepStreamImportsArgs{})
		d.env.PerformEnqueuedJobs(t, jobs.SweepStreamImportsArgs{}, connections.StreamReadArgs{})
		held := d.read(t, d.owner)
		assert.Equal(t, waiting, held)

		judge(d.env.Cipher)
		d.env.EnqueueJob(t, jobs.SweepStreamImportsArgs{})
		d.env.PerformEnqueuedJobs(t, jobs.SweepStreamImportsArgs{}, connections.StreamReadArgs{})
		done := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
		d.assertRecordedOnce(t)
	})
}

// Two starts that meet at the Workspace's lock make one run and one job.
func TestSiteStreamImportStartsOnce(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { testStreamImportStartsOnce(t, mode) })
	}
}

func testStreamImportStartsOnce(t *testing.T, mode string) {
	t.Helper()
	desk := &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactAliceEmail}
	execution := testhelper.WithEmbeddedProvider(desk.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, desk.Provider())
	}
	env := testhelper.Setup(t, execution, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: authorize the desk and configure the stream both starts name.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.SupportDeskProviderID, Name: "Support desk", Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: the stream is configured over the same actor the two starts come from.
	_, err = owner.SiteStreamImportsUpdate(ctx, &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}},
		siteapi.SiteStreamImportsUpdateParams{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "closures"})
	require.NoError(t, err)

	start := testhelper.Writer{Name: "start", Run: func() error {
		// test writes: the start is the operation under test.
		_, err := owner.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "closures"})
		return err
	}}
	second := start
	second.Name = "second start"
	errs := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.AcmeID), start, second)

	require.NoError(t, errs["start"])
	testhelper.SiteRefusal(t, errs["second start"], http.StatusConflict)
	queued := env.JobsOf(t, connections.StreamReadArgs{}.Kind())
	assert.Equal(t, []any{"closures"}, lo.Map(queued, func(args map[string]any, _ int) any { return args["stream_id"] }))
}

// A resume reads at once, though a try of the paused run still waits for its retry.
func TestSiteStreamImportResumedReadsAtOnce(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := t.Context()
		var down atomic.Bool
		down.Store(true)
		d.desk.betweenPages = func() error {
			if down.Load() {
				return errors.New("desk outage")
			}
			return nil
		}
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		_, err = d.pause(ctx, d.owner)
		require.NoError(t, err)
		down.Store(false)

		_, err = d.resume(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)

		done := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	})
}

// A service that throttles the account, or a read of it, has the import wait: nothing is counted
// against the run, however long it lasts (ADR 0351).
func TestSiteStreamImportWaitsOutAThrottle(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		var throttled atomic.Bool
		throttled.Store(true)
		d.desk.betweenPages = func() error {
			if throttled.Load() {
				return errThrottledPage
			}
			return nil
		}
		_, err := d.start(t.Context(), d.owner)
		require.NoError(t, err)
		d.work(t)
		for i := range 20 {
			// The reads are throttled first, then the check before them too.
			d.desk.throttled.Store(i >= 10)
			d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
			d.work(t)
		}
		waiting := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateRunning, waiting.State)
		runs := syncRuns(t, d.owner, streamImportAt{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: "closures"})
		results := lo.Map(runs, func(r siteapi.SyncRun, _ int) siteapi.SyncRunState { return r.RunState })
		assert.Equal(t, []siteapi.SyncRunState{siteapi.SyncRunStateRunning}, results)

		throttled.Store(false)
		d.desk.throttled.Store(false)
		d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
		d.work(t)

		done := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
		d.assertRecordedOnce(t)
	})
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

// runImport starts the import at, works the queued imports and reads where the run stands.
func runStreamImport(t *testing.T, env *testhelper.TestEnv, client *siteapi.Client, at streamImportAt) *siteapi.StreamImport {
	t.Helper()
	// test writes: start the run whose effects the test asserts.
	_, err := client.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(at))
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	return readStreamImport(t, client, at)
}

// retryImport works the imports waiting to be tried again and reads where the run at stands.
func retryStreamImport(t *testing.T, env *testhelper.TestEnv, client *siteapi.Client, at streamImportAt) *siteapi.StreamImport {
	t.Helper()
	env.RunScheduledJobs(t, connections.StreamReadArgs{})
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	return readStreamImport(t, client, at)
}

func readStreamImport(t *testing.T, client *siteapi.Client, at streamImportAt) *siteapi.StreamImport {
	t.Helper()
	run, err := client.SiteStreamImportsGet(t.Context(), at)
	require.NoError(t, err)
	return run
}
