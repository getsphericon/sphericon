package jobs

import (
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// attemptOf is the attempt of job as a module reads it, without the queue.
func attemptOf(job *rivertype.JobRow) jobrun.Attempt {
	return jobrun.Attempt{Number: job.Attempt, Limit: job.MaxAttempts, CreatedAt: job.CreatedAt}
}

// riverResult is a module's outcome of one run of a job as river reads it: a yield is a snooze to
// run again at once and a wait one to run after it, neither spending an attempt; a cancel ends the
// job; and any other error spends an attempt, river retrying it until the last.
func riverResult(out jobrun.Outcome) error {
	if out.Yield {
		return river.JobSnooze(0)
	}
	if out.Wait > 0 {
		return river.JobSnooze(out.Wait)
	}
	if out.Cancel != nil {
		return river.JobCancel(out.Cancel)
	}
	return out.Err
}
