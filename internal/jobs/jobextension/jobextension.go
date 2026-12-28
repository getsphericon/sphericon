// Package jobextension is what the job runner (internal/jobs) is given to run: the registrations of
// its jobs (Registration). It is a leaf, so an Edition's job runner (ADR 0111) declares its own
// without importing the runner, which imports the domain modules; the composition root passes them
// to jobs.Registrations. Both runners queue a fan-out with its QueueEach.
package jobextension

import (
	"context"
	"encoding/json"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// Registration is one job the runner works: its kind, how its worker is added to river and, for a
// periodic job, its schedule. It is made with OfWorkspace, OfInstance or Scheduled.
type Registration struct {
	Kind string
	// Add adds the typed worker to river's workers.
	Add func(*river.Workers)
	// Erased is the same worker with its args left encoded, for rivertest.NewWorker, which needs a
	// typed worker of each registration of a list. Plugins that the args declare for the work
	// phase are not seen through it.
	Erased river.Worker[RawArgs]
	// Periodic is the job river queues on the schedule of a periodic job, nil for any other.
	Periodic *river.PeriodicJob
}

// OfWorkspace registers the worker of a job of one Workspace: its args name the Workspace, where the
// erase of the Workspace finds the job (jobkind.WorkspaceArg).
func OfWorkspace[A interface {
	river.JobArgs
	jobkind.NamesWorkspace
}](worker river.Worker[A]) Registration {
	return register(worker)
}

// OfInstance registers the worker of a job of the Instance, which no Workspace owns.
func OfInstance[A river.JobArgs](worker river.Worker[A]) Registration {
	return register(worker)
}

// Scheduled registers the worker of a periodic job of the Instance, queued when says, so a schedule
// never names other args than its worker works.
func Scheduled[A river.JobArgs](when Schedule, worker river.Worker[A]) Registration {
	var args A
	r := OfInstance(worker)
	r.Periodic = when(args)
	return r
}

// Schedule makes the periodic job of args: when river queues it.
type Schedule func(args river.JobArgs) *river.PeriodicJob

// Every queues args every interval, and once when the client starts.
func Every(interval time.Duration) Schedule {
	return func(args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(interval),
			func() (river.JobArgs, *river.InsertOpts) { return args, nil },
			&river.PeriodicJobOpts{RunOnStart: true})
	}
}

func register[A river.JobArgs](worker river.Worker[A]) Registration {
	var args A
	return Registration{
		Kind:   args.Kind(),
		Add:    func(workers *river.Workers) { river.AddWorker(workers, worker) },
		Erased: erasedWorker[A]{worker},
	}
}

// RawArgs are the args of a job as river stored them, which a Registration's Erased worker decodes.
type RawArgs struct{ json.RawMessage }

// Kind is empty: the args stand for those of any kind.
func (RawArgs) Kind() string { return "" }

// erasedWorker is worker over encoded args: it decodes them and passes on the worker's middleware,
// timeout, next retry and work.
type erasedWorker[A river.JobArgs] struct{ worker river.Worker[A] }

func (e erasedWorker[A]) Middleware(job *rivertype.JobRow) []rivertype.WorkerMiddleware {
	return e.worker.Middleware(job)
}

// NextRetry and Timeout of args that do not decode are river's defaults; Work reports the failure.
func (e erasedWorker[A]) NextRetry(job *river.Job[RawArgs]) time.Time {
	typed, err := decode[A](job)
	if err != nil {
		return time.Time{}
	}
	return e.worker.NextRetry(typed)
}

func (e erasedWorker[A]) Timeout(job *river.Job[RawArgs]) time.Duration {
	typed, err := decode[A](job)
	if err != nil {
		return 0
	}
	return e.worker.Timeout(typed)
}

func (e erasedWorker[A]) Work(ctx context.Context, job *river.Job[RawArgs]) error {
	typed, err := decode[A](job)
	if err != nil {
		return err
	}
	return e.worker.Work(ctx, typed)
}

func decode[A river.JobArgs](job *river.Job[RawArgs]) (*river.Job[A], error) {
	typed := &river.Job[A]{JobRow: job.JobRow}
	err := json.Unmarshal(job.Args.RawMessage, &typed.Args)
	return typed, err
}
