package testhelper

import (
	"context"
	"database/sql"
	mathrand "math/rand/v2"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"

	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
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

// performers are the workers PerformEnqueuedJobs works the jobs of, by kind, built over the test's
// connection with the test's senders. river keeps the kind of each worker it is given to itself,
// so the list is written out here; a kind missing from it fails PerformEnqueuedJobs by name.
type performers map[string]performFunc

// add registers worker under the kind of its args, worked with the worker client's configuration
// cfg (jobs.WorkerConfig).
func add[T river.JobArgs](tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, worker river.Worker[T]) {
	tb.Helper()
	var args T
	p[args.Kind()] = rivertest.NewWorker(tb, riverdatabasesql.New(sqlDB), cfg, worker).WorkJob
}

// Workers takes the workers of an Edition's jobs (WithEdition), through AddWorker.
type Workers struct {
	tb         testing.TB
	performers performers
	db         *sql.DB
	cfg        *river.Config
}

// AddWorker has PerformEnqueuedJobs work the jobs of T with worker.
func AddWorker[T river.JobArgs](w Workers, worker river.Worker[T]) {
	w.tb.Helper()
	add(w.tb, w.performers, w.db, w.cfg, worker)
}

// PerformEnqueuedJobs works the jobs waiting in the test's queue, oldest first, each by its real
// worker in a transaction on the test's connection, until none is left, so a job a job queues is
// worked too. With only, it works the jobs of those kinds and leaves the others waiting. A worker
// that fails, or a waiting job with no worker in performers, fails the test.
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
// is nil), in order of their ids; without mustSucceed a job whose worker fails is left to retry, as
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
		worked := 0
		for _, job := range res.Jobs {
			if match != nil && !match(job) {
				continue
			}
			worked++
			perform, ok := env.workersFor(tb)[job.Kind]
			require.Truef(tb, ok, "testhelper: no worker for the job kind %q in performers", job.Kind)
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

// workersFor is the env's workers, built at the first job a test works: a read of SystemMail with
// nothing queued builds none.
func (env *TestEnv) workersFor(tb testing.TB) performers {
	tb.Helper()
	if env.workers == nil {
		env.workers = env.buildWorkers(tb)
	}
	return env.workers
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

// addStreamImportWorkers registers the workers of the Import streams and of their sweep.
func addStreamImportWorkers(tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, injector do.Injector, unscoped *ent.Unscoped) {
	tb.Helper()
	add(tb, p, sqlDB, cfg, jobs.NewPeriodicWorker[jobs.SweepStreamImportsArgs](jobs.Deps{Unscoped: unscoped, Connections: do.MustInvoke[*connections.Module](injector)}))
	add(tb, p, sqlDB, cfg, jobs.NewSweepTopicSubscriptionsWorker(unscoped, do.MustInvoke[*connections.Module](injector), do.MustInvoke[app.Clock](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewReapplyTopicSubscriptionWorker(unscoped, do.MustInvoke[*connections.Module](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewStreamReadWorker(unscoped, do.MustInvoke[*connections.Module](injector), do.MustInvoke[app.Clock](injector)))
}

// addAdAudienceWorkers registers the workers of the Ad audiences and of their sweep.
func addAdAudienceWorkers(tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, injector do.Injector, unscoped *ent.Unscoped) {
	tb.Helper()
	audiences := do.MustInvoke[*adaudiences.Module](injector)
	add(tb, p, sqlDB, cfg, jobs.NewSweepAdAudiencesWorker(unscoped, audiences, do.MustInvoke[app.Clock](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewSyncAdAudienceWorker(unscoped, audiences))
}

// addResultCreditWorkers adds the workers that credit the Results: of a recorded Event, of the
// Events an Identify stitched onto its Contact, and of the past with its sweep.
func addResultCreditWorkers(tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, injector do.Injector, client *ent.Client) {
	tb.Helper()
	results := do.MustInvoke[*workspaceresults.Module](injector)
	add(tb, p, sqlDB, cfg, jobs.NewResultCreditWorker(client, results))
	add(tb, p, sqlDB, cfg, jobs.NewVisitorResultCreditWorker(client, results))
	unscoped := do.MustInvoke[*ent.Unscoped](injector)
	add(tb, p, sqlDB, cfg, jobs.NewRecountResultWorker(unscoped, results, do.MustInvoke[app.Clock](injector)))
	add(tb, p, sqlDB, cfg, jobs.NewSweepResultRecountsWorker(results, unscoped))
}

// addWebhookWorkers adds the workers of a Webhook endpoint's deliveries: the fan-out of a domain
// event, a delivery's attempt and its redelivery.
func addWebhookWorkers(tb testing.TB, p performers, sqlDB *sql.DB, cfg *river.Config, injector do.Injector) {
	tb.Helper()
	unscoped, endpoints := do.MustInvoke[*ent.Unscoped](injector), do.MustInvoke[*webhookendpoints.Module](injector)
	add(tb, p, sqlDB, cfg, jobs.NewDeliverWebhookWorker(unscoped, endpoints, mathrand.Float64))
	add(tb, p, sqlDB, cfg, jobs.NewRedeliverWebhookWorker(unscoped, endpoints))
	add(tb, p, sqlDB, cfg, jobs.NewWebhookEventWorker(unscoped, auditlog.Forwarder(jobs.NewWebhookDispatcher(do.MustInvoke[app.Clock](injector)), do.MustInvoke[*auditlog.Log](injector)), do.MustInvoke[*events.Registry](injector)))
}
