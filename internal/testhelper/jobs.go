package testhelper

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The jobs a test queues wait in its transaction until PerformEnqueuedJobs (perform.go) works
// them; a test that needs a job waiting in the queue puts one there and reads it back through
// these helpers. They use
// river's own insert-only client over the test's connection (the same txdb connection the
// ent client rides), so nothing here touches the river table directly.

// kindsOf is the kind of each args.
func kindsOf(args []river.JobArgs) []string {
	kinds := make([]string, len(args))
	for i, a := range args {
		kinds[i] = a.Kind()
	}
	return kinds
}

// maxQueuedJobs bounds a JobsOf read; a test queues a handful.
// A test helper read bound; not in the contract.
const maxQueuedJobs = 1000

// waitingStates are the states of a job that has not run yet or waits to run again.
var waitingStates = []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStateScheduled, rivertype.JobStateRetryable}

// RiverClientOn is river's insert-only client over sqlDB with no middleware, for a test that
// queues or reads jobs on a database of its own (RealDB): it queues even a job a production
// client would refuse, such as one of a Workspace that names none.
func RiverClientOn(tb testing.TB, sqlDB *sql.DB) *river.Client[*sql.Tx] {
	tb.Helper()
	rc, err := river.NewClient(riverdatabasesql.New(sqlDB), &river.Config{})
	require.NoError(tb, err)
	return rc
}

// EnqueueJob puts one available job of args into the queue.
func (env *TestEnv) EnqueueJob(t *testing.T, args river.JobArgs) {
	t.Helper()
	_, err := env.riverClient.Insert(t.Context(), args, nil)
	require.NoError(t, err)
}

// DeleteJobs deletes the jobs of the kinds of only that have not ended, as a job is gone when
// river gives up on it unseen (a process killed on its last try, whose job the rescuer discards):
// no worker runs them again.
func (env *TestEnv) DeleteJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.forEachJob(t, only, waitingStates, func(id int64) error {
		_, err := env.riverClient.JobDelete(t.Context(), id)
		return err
	})
}

// forEachJob calls do on each job of the kinds of only that is in one of states.
func (env *TestEnv) forEachJob(t *testing.T, only []river.JobArgs, states []rivertype.JobState, do func(id int64) error) {
	t.Helper()
	require.NotEmpty(t, only)
	res, err := env.riverClient.JobList(t.Context(), river.NewJobListParams().Kinds(kindsOf(only)...).
		States(states...).First(maxQueuedJobs))
	require.NoError(t, err)
	for _, job := range res.Jobs {
		require.NoError(t, do(job.ID))
	}
}

// EnqueueJobs puts one available job of each args into the queue, in one insert.
func (env *TestEnv) EnqueueJobs(t *testing.T, args ...river.JobArgs) {
	t.Helper()
	params := make([]river.InsertManyParams, len(args))
	for i, a := range args {
		params[i] = river.InsertManyParams{Args: a}
	}
	_, err := env.riverClient.InsertMany(t.Context(), params)
	require.NoError(t, err)
}

// EnqueueScheduledJob puts one job of args into the queue scheduled for at, as a job queued for
// later (a scheduled Broadcast, an Enrollment's wait) waits.
func (env *TestEnv) EnqueueScheduledJob(t *testing.T, args river.JobArgs, at time.Time) {
	t.Helper()
	_, err := env.riverClient.Insert(t.Context(), args, &river.InsertOpts{ScheduledAt: at})
	require.NoError(t, err)
}

// EnqueueRunningJob puts one job of args into the queue already in the running state, as
// a worker holds it.
func (env *TestEnv) EnqueueRunningJob(t *testing.T, args river.JobArgs) {
	t.Helper()
	env.enqueueIn(t, args, rivertype.JobStateRunning)
}

// EnqueueDiscardedJob puts one job of args into the queue already discarded, as river leaves
// a job that ran out of attempts.
func (env *TestEnv) EnqueueDiscardedJob(t *testing.T, args river.JobArgs) {
	t.Helper()
	env.enqueueIn(t, args, rivertype.JobStateDiscarded)
}

// AddJobQueue puts a running queue of this name into river's table, as a worker that serves it does.
func (env *TestEnv) AddJobQueue(t *testing.T, name string) {
	t.Helper()
	// Only a working river client writes a queue, through its driver.
	_, err := riverdatabasesql.New(env.SQLDB).GetExecutor().QueueCreateOrSetUpdatedAt(t.Context(), &riverdriver.QueueCreateOrSetUpdatedAtParams{
		Metadata: []byte("{}"),
		Name:     name,
	})
	require.NoError(t, err)
}

// JobQueuePaused reports whether the queue of this name is paused.
func (env *TestEnv) JobQueuePaused(t *testing.T, name string) bool {
	t.Helper()
	queue, err := env.riverClient.QueueGet(t.Context(), name)
	require.NoError(t, err)
	return queue.PausedAt != nil
}

// queueOf is the queue of args: its own InsertOpts', else the default.
func queueOf(args river.JobArgs) string {
	if withOpts, ok := args.(river.JobArgsWithInsertOpts); ok && withOpts.InsertOpts().Queue != "" {
		return withOpts.InsertOpts().Queue
	}
	return river.QueueDefault
}

// enqueueIn puts one job of args into its queue (the args' own InsertOpts, else the default) in
// state. river's insert API only creates waiting jobs, so this goes through the driver's full
// insert, which takes a state.
func (env *TestEnv) enqueueIn(t *testing.T, args river.JobArgs, state rivertype.JobState) {
	t.Helper()
	encoded, err := json.Marshal(args)
	require.NoError(t, err)
	queue := queueOf(args)
	now := time.Now()
	var finalized *time.Time
	if state == rivertype.JobStateDiscarded {
		finalized = &now
	}
	_, err = riverdatabasesql.New(env.SQLDB).GetExecutor().JobInsertFull(t.Context(), &riverdriver.JobInsertFullParams{
		Attempt:     1,
		AttemptedAt: &now,
		AttemptedBy: []string{"test-worker"},
		EncodedArgs: encoded,
		FinalizedAt: finalized,
		Kind:        args.Kind(),
		MaxAttempts: river.MaxAttemptsDefault,
		Priority:    river.PriorityDefault,
		Queue:       queue,
		State:       state,
	})
	require.NoError(t, err)
}

// JobsOf returns the args of the queued jobs of kind, oldest first.
func (env *TestEnv) JobsOf(t *testing.T, kind string) []map[string]any {
	t.Helper()
	return argsOf[map[string]any](t, env.JobRowsOf(t, kind))
}

// listRows is the jobs params selects, oldest first. It fails the test when a job is queued past
// the bound of a read, so a test never asserts on part of the queue.
func listRows(t *testing.T, rc *river.Client[*sql.Tx], params *river.JobListParams) []*rivertype.JobRow {
	t.Helper()
	res, err := rc.JobList(t.Context(), params.OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(maxQueuedJobs+1))
	require.NoError(t, err)
	if len(res.Jobs) > maxQueuedJobs {
		t.Fatalf("testhelper: the test queued more jobs than a read returns (%d)", maxQueuedJobs)
	}
	return res.Jobs
}

// argsOf is the args of each job of rows, decoded into T.
func argsOf[T any](t *testing.T, rows []*rivertype.JobRow) []T {
	t.Helper()
	out := make([]T, 0, len(rows))
	for _, job := range rows {
		var args T
		require.NoError(t, json.Unmarshal(job.EncodedArgs, &args))
		out = append(out, args)
	}
	return out
}

// oldestIn is the oldest job of kinds in one of states, whatever its schedule says, or nil.
func (env *TestEnv) oldestIn(t *testing.T, states []rivertype.JobState, kinds ...string) *rivertype.JobRow {
	t.Helper()
	res, err := env.riverClient.JobList(t.Context(), river.NewJobListParams().Kinds(kinds...).States(states...).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(1))
	require.NoError(t, err)
	if len(res.Jobs) == 0 {
		return nil
	}
	return res.Jobs[0]
}

// ErrBroadcastWaits is what TryDeliverQueuedBroadcasts returns when a Broadcast's job waits
// instead of ending: a Hold (the Broadcast records its reason), a Deferral or a live claim.
var ErrBroadcastWaits = errors.New("testhelper: a Broadcast job waits")

// maxBroadcastJobRuns bounds a delivery: every recipient's job runs at most its attempts.
const maxBroadcastJobRuns = maxQueuedJobs * broadcasts.RecipientAttempts

// DeliverQueuedBroadcasts works the send jobs of the Broadcasts waiting in the queue through the
// Instance's Outbound module (DeliverQueuedBroadcastsThrough) and fails the test unless each ended.
// Nothing works the queue under txdb, so a test that sends a Broadcast and then needs it
// delivered calls this.
func (env *TestEnv) DeliverQueuedBroadcasts(t *testing.T) {
	t.Helper()
	err := env.TryDeliverQueuedBroadcasts(t)
	require.NoError(t, err)
}

// TryDeliverQueuedBroadcasts is DeliverQueuedBroadcasts for a test that expects the send to wait
// (a Hold): it returns ErrBroadcastWaits, or a plan job's error, instead of failing the test.
func (env *TestEnv) TryDeliverQueuedBroadcasts(t *testing.T) error {
	t.Helper()
	return env.DeliverQueuedBroadcastsThrough(t, Module[*outboundmessages.Module](env))
}

// DeliverQueuedBroadcastsThrough works the queued plan jobs of the Broadcasts and the recipients'
// jobs they queue through mod, by their real workers, oldest first and whatever their schedule
// says, so a recipient queued for later is sent at once. A failed send is retried until its attempts run out
// and the recipient is given up, as river would. It stops at the first job that waits
// (ErrBroadcastWaits) and at a plan job's error.
func (env *TestEnv) DeliverQueuedBroadcastsThrough(t *testing.T, mod *outboundmessages.Module) error {
	t.Helper()
	return env.deliverQueuedBroadcasts(t, mod, broadcasts.SendArgs{}.Kind(), broadcasts.SendRecipientArgs{}.Kind())
}

// PlanQueuedBroadcastsThrough works only the queued plan jobs of the Broadcasts through mod (a plan,
// or the wake of a Continue) and leaves the jobs of the recipients they queue, and those already
// queued, waiting, so a test can read what the plan scheduled before anything is sent.
func (env *TestEnv) PlanQueuedBroadcastsThrough(t *testing.T, mod *outboundmessages.Module) {
	t.Helper()
	err := env.deliverQueuedBroadcasts(t, mod, broadcasts.SendArgs{}.Kind())
	require.NoError(t, err)
}

// WorkDueRecipientJobsThrough works the recipients' jobs that are due through mod, by their real
// worker, and those they queue, until every job left sleeps or has ended.
func (env *TestEnv) WorkDueRecipientJobsThrough(t *testing.T, mod *outboundmessages.Module) {
	t.Helper()
	workers := env.broadcastWorkers(t, mod)
	kind := broadcasts.SendRecipientArgs{}.Kind()
	for range maxBroadcastJobRuns {
		job := env.oldestIn(t, []rivertype.JobState{rivertype.JobStateAvailable}, kind)
		if job == nil {
			return
		}
		_, err := env.performOne(t, workers[kind], job)
		require.NoError(t, err)
	}
	require.FailNow(t, "the recipients' jobs did not run out")
}

// broadcastWorkers are the workers of the Broadcasts' jobs, sending through mod.
func (env *TestEnv) broadcastWorkers(t *testing.T, mod *outboundmessages.Module) performers {
	t.Helper()
	conditions := condition.New(mod.Now)
	del := broadcasts.NewDelivery(env.Bus, mod, conditions, segments.New(env.Bus, conditions, mod.Now), mod.Now)
	cfg := env.workerConfig(t)
	workers := performers{}
	add(t, workers, env.SQLDB, cfg, jobs.NewSendBroadcastWorker(env.Unscoped, del))
	add(t, workers, env.SQLDB, cfg, jobs.NewSendRecipientWorker(env.Unscoped, del))
	return workers
}

func (env *TestEnv) deliverQueuedBroadcasts(t *testing.T, mod *outboundmessages.Module, kinds ...string) error {
	t.Helper()
	workers := env.broadcastWorkers(t, mod)
	for range maxBroadcastJobRuns {
		job := env.oldestIn(t, waitingStates, kinds...)
		if job == nil {
			return nil
		}
		worked, workErr := env.performOne(t, workers[job.Kind], job)
		if worked != nil && worked.EventKind == river.EventKindJobSnoozed {
			return ErrBroadcastWaits
		}
		if workErr != nil && job.Kind == (broadcasts.SendArgs{}).Kind() {
			return workErr
		}
	}
	require.FailNow(t, "the Broadcast jobs did not run out")
	return nil
}

// SendBroadcastThrough sends Broadcast id as a person's Send does (broadcasts.Module.Send, which
// claims it and queues its plan job) and delivers it through mod (DeliverQueuedBroadcastsThrough).
// A Broadcast already sending, which no Send claims again, gets the plan job its claim queued.
func (env *TestEnv) SendBroadcastThrough(t *testing.T, mod *outboundmessages.Module, id int64) error {
	t.Helper()
	ctx := t.Context()
	b := env.Unscoped.Broadcast.GetX(ctx, id)
	env.claimBroadcast(t, b)
	return env.DeliverQueuedBroadcastsThrough(t, mod)
}

// claimBroadcast queues the plan job of b: through the Broadcasts module's Send, or, for a
// Broadcast already sending, directly.
func (env *TestEnv) claimBroadcast(t *testing.T, b *ent.Broadcast) {
	t.Helper()
	if b.SendState == sendstate.Sending {
		env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: b.WorkspaceID, BroadcastID: b.ID})
		return
	}
	// test writes: the Send that claims the Broadcast: callers assert what it delivers and its send state
	_, err := Module[*broadcasts.Module](env).Send(t.Context(), scoped.New(env.DB, b.WorkspaceID), b.ID, b.Revision)
	require.NoError(t, err)
}

// ExitEnrollment ends the Contact's active Enrollment in the Automation through the automations
// module in a transaction of the env's bus on the Workspace of s. It reports whether one was
// ended.
func (env *TestEnv) ExitEnrollment(ctx context.Context, s *scoped.Scoped, automationID, contactID int64) (bool, error) {
	var exited bool
	err := env.Bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		// test writes: the helper is the Automation exit whose result callers assert
		exited, err = Module[*automations.Module](env).Exit(ctx, ts, automationID, contactID)
		return err
	})
	return exited, err
}

// Steps is the step execution RunNextStep works with: the container's, as production builds it (the
// run fence, the rule opt-outer, the delivery client and the env's clock), so a step of a run that
// is no longer active is refused as it is there. The fence holds a connection beside the send's
// own, so a step that sends runs on a `Committed()` env; on a rolled-back one (one connection)
// only steps that send nothing can run.
func (env *TestEnv) Steps() *automations.StepExecution {
	return Module[*automations.StepExecution](env)
}

// RunNextStep takes the oldest waiting step job of an Enrollment from the queue, works it through
// mod by its real worker with river's test executor (the application's middleware applied, as
// PerformEnqueuedJobs works a job) and deletes the job, the way a finished job leaves the queue. It
// reports whether there was a job. The job is run whatever its schedule says: a step that is early
// for its Enrollment's resume time queues itself again, so a test that lets waits pass gives the
// module a clock past them.
func (env *TestEnv) RunNextStep(t *testing.T, mod *automations.StepExecution) bool {
	t.Helper()
	return env.runNextStep(t, env.stepWorker(t, mod))
}

// stepWorker is the step jobs' worker over mod, worked as PerformEnqueuedJobs works a job.
func (env *TestEnv) stepWorker(t *testing.T, mod *automations.StepExecution) performFunc {
	t.Helper()
	p := performers{}
	add(t, p, env.SQLDB, env.workerConfig(t), jobs.NewRunStepWorker(env.Unscoped, mod))
	return p[automations.RunStepArgs{}.Kind()]
}

// runNextStep is RunNextStep through work.
func (env *TestEnv) runNextStep(t *testing.T, work performFunc) bool {
	t.Helper()
	row := env.oldestIn(t, waitingStates, automations.RunStepArgs{}.Kind())
	if row == nil {
		return false
	}
	_, err := env.performOne(t, work, row)
	require.NoError(t, err)
	_, err = env.riverClient.JobDelete(t.Context(), row.ID)
	require.NoError(t, err)
	return true
}

// JobRowsOf returns the queued jobs of kind as river holds them, oldest first.
func (env *TestEnv) JobRowsOf(t *testing.T, kind string) []*rivertype.JobRow {
	t.Helper()
	return listRows(t, env.riverClient, river.NewJobListParams().Kinds(kind))
}

// StampJobsRunning leaves every job of kind that has not ended the way river leaves one a worker took since
// ago and has not ended, as the job of a process that died stays.
func (env *TestEnv) StampJobsRunning(t *testing.T, kind string, since time.Duration) {
	t.Helper()
	// raw sql: river_job has no ent schema and river exposes no call that sets a row's state or attempt time
	_, err := env.SQLDB.ExecContext(t.Context(),
		`UPDATE river_job SET state = 'running', attempted_at = now() - make_interval(secs => $2) WHERE kind = $1 AND finalized_at IS NULL`,
		kind, since.Seconds())
	require.NoError(t, err)
}

// StampJobsRetryable leaves every queued job of kind the way river leaves one whose attempt failed and
// whose next is in after.
func (env *TestEnv) StampJobsRetryable(t *testing.T, kind string, after time.Duration) {
	t.Helper()
	// raw sql: river_job has no ent schema and river exposes no call that sets a row's state or schedule
	_, err := env.SQLDB.ExecContext(t.Context(),
		`UPDATE river_job SET state = 'retryable', attempt = 5, scheduled_at = now() + make_interval(secs => $2) WHERE kind = $1`,
		kind, after.Seconds())
	require.NoError(t, err)
}

// RecordJobFailure gives the queued job id an error, metadata, a tag and a worker the way a failed
// attempt leaves them in river's row, each holding marker, so a test can assert the marker never
// reaches a reader that must not show them.
func (env *TestEnv) RecordJobFailure(t *testing.T, id int64, marker string) {
	t.Helper()
	failure := Document(t, map[string]any{"at": "2026-01-01T00:00:00Z", "attempt": 1, "error": marker, "trace": marker})
	// raw sql: river_job has no ent schema and river exposes no call that sets a row's errors or metadata
	_, err := env.SQLDB.ExecContext(t.Context(),
		`UPDATE river_job SET errors = ARRAY[$2]::jsonb[], metadata = jsonb_build_object($3::text, $3::text),
			tags = ARRAY[$3], attempted_by = ARRAY[$3] WHERE id = $1`, id, failure, marker)
	require.NoError(t, err)
}

// JobSchedules returns when the queued jobs of kind are due, oldest first.
func (env *TestEnv) JobSchedules(t *testing.T, kind string) []time.Time {
	t.Helper()
	rows := env.JobRowsOf(t, kind)
	out := make([]time.Time, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ScheduledAt)
	}
	return out
}

// RunQueuedSteps runs the waiting step jobs through mod, oldest first, until none is left: the
// steps an Enrollment's own jobs queue are run too, so an Automation is driven to its end
// (or to the HTTP step job, which this does not run).
func (env *TestEnv) RunQueuedSteps(t *testing.T, mod *automations.StepExecution) {
	t.Helper()
	work := env.stepWorker(t, mod)
	for range maxQueuedJobs {
		if !env.runNextStep(t, work) {
			return
		}
	}
	require.FailNow(t, "the queued steps did not run out")
}
