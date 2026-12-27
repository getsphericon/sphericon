package places

import "time"

// Carried is what the calls made at once of one account were seen to carry (ADR 0409): an account
// queues no more jobs than that, whatever its limit's window, so that a slow provider's jobs do not
// run only to find no place. The zero Carried has seen no refusal and bounds nothing.
type Carried struct {
	// Jobs is the bound, zero while there is none.
	Jobs float64
	// shrunk is when a refusal last lowered Jobs.
	shrunk time.Time
}

// shrinkEvery is how long after one lowering of the bound the next may follow: the refusals of jobs
// queued before it arrive within it, and lower nothing twice.
const shrinkEvery = 2 * time.Second

// Of is the window of an account whose limit allows window jobs.
func (c Carried) Of(window int) int {
	if c.Jobs <= 0 {
		return window
	}
	return min(window, int(c.Jobs))
}

// Refused is c after a job of an account with a window of window found no place among the calls at
// once: a fifth less, at least PerAccount.
func (c Carried) Refused(window int, now time.Time) Carried {
	if now.Sub(c.shrunk) < shrinkEvery {
		return c
	}
	return Carried{Jobs: max(float64(c.Of(window))*0.8, PerAccount), shrunk: now}
}

// Answered is c after a send went through: a bound grows by one job for every two windows of sends,
// and is gone once it passes MaxWindow.
func (c Carried) Answered() Carried {
	if c.Jobs <= 0 {
		return c
	}
	c.Jobs += 1 / (2 * c.Jobs)
	if c.Jobs >= MaxWindow {
		return Carried{}
	}
	return c
}
