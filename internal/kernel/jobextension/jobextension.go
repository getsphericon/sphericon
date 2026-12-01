// Package jobextension is what a package outside the job runner (internal/jobs) hands it to run:
// its workers and its periodic jobs. It is a leaf, so the Enterprise job runner (ee/jobs, ADR 0111)
// and the Instance's own jobs declare theirs without importing the runner, which imports the domain
// modules; the composition root passes them to jobs.NewClient. Both runners queue a fan-out with
// its QueueEach.
package jobextension

import (
	"time"

	"github.com/riverqueue/river"
)

// Extension plugs extra workers and periodic jobs into the job client.
type Extension struct {
	Workers func(*river.Workers)
	// Every are the jobs the client queues on a fixed interval, each also once at start.
	Every []Every
}

// Every is a periodic job: Args queued every Interval, and once when the client starts.
type Every struct {
	Interval time.Duration
	Args     river.JobArgs
}
