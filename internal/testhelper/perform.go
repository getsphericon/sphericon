package testhelper

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
)

// A test works the jobs it queued the way ActiveJob's perform_enqueued_jobs does: the code under
// test queues through the real river client, the jobs wait in the test's transaction, and
// PerformEnqueuedJobs works them with their real workers through river's own test executor
// (rivertest.Worker.WorkJob): args decoded, the application's middleware and the worker's timeout
// applied, the job completed (or set to retry) in the queue.

// maxPerformRounds bounds PerformEnqueuedJobs: each round works the jobs the previous one queued.
const maxPerformRounds = 20

// performFunc works one queued job in tx, as rivertest.Worker.WorkJob does.
type performFunc func(ctx context.Context, tb testing.TB, tx *sql.Tx, job *rivertype.JobRow) (*rivertest.WorkResult, error)

// performers are workers PerformEnqueuedJobs works the jobs of, by kind, over the test's
// connection.
type performers map[string]performFunc

// add registers worker under the kind of its args, worked with the worker client's configuration
// cfg (workerConfig).
func add[T river.JobArgs](tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, worker river.Worker[T]) {
	tb.Helper()
	var args T
	p[args.Kind()] = rivertest.NewWorker(tb, riverdatabasesql.New(sqlDB), cfg, worker).WorkJob
}

// registrations are the jobs of the Instance as production registers them (app.JobRegistrations),
// and the job of the harness's own consumer of the events.
func (env *TestEnv) registrations(tb testing.TB) []jobextension.Registration {
	tb.Helper()
	registered, err := do.Invoke[app.JobRegistrations](env.injector)
	require.NoError(tb, err)
	return append(slices.Clone(registered), jobextension.OfWorkspace(recordedWorker{}))
}

// workerConfig is the worker client's river configuration (jobs.WorkerConfig) over the container's
// Workspaces, with every worker registered, so that river refuses a job of an unknown kind queued
// from within a job.
func (env *TestEnv) workerConfig(tb testing.TB) *river.Config {
	tb.Helper()
	cfg := jobs.WorkerConfig(Module[*workspaces.Module](env))
	cfg.Workers = river.NewWorkers()
	for _, r := range env.registrations(tb) {
		r.Add(cfg.Workers)
	}
	return cfg
}

// PerformEnqueuedJobs works the jobs waiting in the test's queue, by their priority and then the oldest
// first, as river takes them, each by its real worker in a transaction on the test's connection, until none is left, so a job a job queues is
// worked too. With only, it works the jobs of those kinds and leaves the others waiting. A worker
// that fails, or a waiting job with no registration, fails the test.
func (env *TestEnv) PerformEnqueuedJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.performEnqueuedJobs(t, true, nil, river.SortOrderAsc, only...)
}

// TryPerformEnqueuedJobs is PerformEnqueuedJobs that leaves a job whose worker fails to retry, as
// river does, and goes on with the rest: a test of a failure that stays in its own job reads the
// jobs' states afterwards (JobRowsOf).
func (env *TestEnv) TryPerformEnqueuedJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.performEnqueuedJobs(t, false, nil, river.SortOrderAsc, only...)
}

// mailKinds are the jobs that send mail, which SystemMail runs before a read: the Staff invitation
// delivery, and the Notices (ADR 0105): the
// Notices' event consumer, which queues the sends, and the sends.
var mailKinds = []river.JobArgs{jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{}, jobs.SendNotifyNoticeArgs{}, staffmembers.DeliverInvitationArgs{}}

// performMail works the queued Notices (mailKinds) for SystemMail, leaving one whose worker fails
// to retry.
func (env *TestEnv) performMail() {
	env.tb.Helper()
	env.performEnqueuedJobs(env.tb, false, nil, river.SortOrderAsc, mailKinds...)
}

// PerformEnqueuedJobsNewestFirst exercises consumers without a FIFO assumption, using the same
// River executor and middleware as PerformEnqueuedJobs.
func (env *TestEnv) PerformEnqueuedJobsNewestFirst(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.performEnqueuedJobs(t, true, nil, river.SortOrderDesc, only...)
}

// performEnqueuedJobs is PerformEnqueuedJobs for the waiting jobs that match (all of them when match
// is nil), each round by their priority and then in order of their ids; without mustSucceed a job whose worker fails is left to retry, as
// river leaves it, and the test goes on.
func (env *TestEnv) performEnqueuedJobs(tb testing.TB, mustSucceed bool, match func(*rivertype.JobRow) bool, order river.SortOrder, only ...river.JobArgs) {
	tb.Helper()
	params := river.NewJobListParams().States(rivertype.JobStateAvailable).
		OrderBy(river.JobListOrderByID, order).First(maxQueuedJobs)
	if len(only) > 0 {
		params = params.Kinds(kindsOf(only)...)
	}
	defer env.widenForWork()()
	for range maxPerformRounds {
		res, err := env.riverClient.JobList(tb.Context(), params)
		require.NoError(tb, err)
		slices.SortStableFunc(res.Jobs, func(a, b *rivertype.JobRow) int { return cmp.Compare(a.Priority, b.Priority) })
		worked := 0
		for _, job := range res.Jobs {
			if match != nil && !match(job) {
				continue
			}
			worked++
			perform, ok := env.workerOf(tb, job.Kind)
			require.Truef(tb, ok, "testhelper: no job of the kind %q is registered", job.Kind)
			_, workErr := env.performIn(tb.Context(), tb, perform, job)
			if mustSucceed {
				require.NoError(tb, workErr, job.Kind)
			}
		}
		if worked == 0 {
			return
		}
	}
	tb.Fatalf("testhelper: the jobs still queued jobs after %d rounds", maxPerformRounds)
}

// workerOf is the env's worker of the jobs of kind, built at the first such job a test works: each is
// a river client of its own, and a test works few of the kinds there are.
func (env *TestEnv) workerOf(tb testing.TB, kind string) (performFunc, bool) {
	tb.Helper()
	if perform, ok := env.workers[kind]; ok {
		return perform, true
	}
	registered, ok := lo.Find(env.registrations(tb), func(r jobextension.Registration) bool { return r.Kind == kind })
	if !ok {
		return nil, false
	}
	if env.workers == nil {
		env.workers, env.workersConfig = performers{}, env.workerConfig(tb)
	}
	env.workers[kind] = rivertest.NewWorker(tb, riverdatabasesql.New(env.SQLDB), env.workersConfig, registered.Raw).WorkJob
	return env.workers[kind], true
}

// performOne is performIn for one job outside PerformEnqueuedJobs: it opens the second connection
// the work needs and returns what the job did and the worker's error.
func (env *TestEnv) performOne(tb testing.TB, perform performFunc, job *rivertype.JobRow) (*rivertest.WorkResult, error) {
	tb.Helper()
	defer env.widenForWork()()
	return env.performIn(tb.Context(), tb, perform, job)
}

// performIn works job in a transaction of its own and commits what it did, the job's new state
// included, as river does when a job ends.
func (env *TestEnv) performIn(ctx context.Context, tb testing.TB, perform performFunc, job *rivertype.JobRow) (*rivertest.WorkResult, error) {
	tb.Helper()
	tx, err := env.SQLDB.BeginTx(ctx, nil)
	require.NoError(tb, err)
	res, workErr := perform(ctx, tb, tx, job)
	require.NoError(tb, tx.Commit())
	return res, workErr
}

// widenForWork gives a rolled-back env the second connection a job's work needs, until the
// returned func narrows it back, one more for every job worked from within another's work. txdb maps it onto the same transaction: river's test executor
// holds a nested transaction on one while the worker's queries take the other (river discussion
// #1214); with one, the worker would wait forever. Only for this: two goroutines' nested
// transactions on one transaction would interleave. A committed env's pool needs nothing.
func (env *TestEnv) widenForWork() (narrow func()) {
	if env.committed {
		return func() {}
	}
	env.working++
	env.SQLDB.SetMaxOpenConns(1 + env.working)
	return func() {
		env.working--
		env.SQLDB.SetMaxOpenConns(1 + env.working)
	}
}
