// Package places is the rule of the recipient jobs a sending account holds in the queue (ADR 0398):
// which job holds a place, how many places are free, whose turn it is and when each send goes.
package places

import (
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/pacing"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

const (
	// PerAccount is how many recipient jobs of one sending account stand in the queue at once: twice
	// the calls a replica makes at once to an account (maxCallsPerAccount of
	// internal/infra/providerexecutor), so that a place is never idle while the next job is queued.
	PerAccount = 4
	// Horizon is how far ahead a send is queued: twice how often river makes a scheduled job
	// available.
	Horizon = 10 * time.Second
	// MaxAhead is the most jobs an account holds for a later moment beside its places. It is what the
	// horizon holds at 100 sends a second; a higher Provider limit is paced by no more than that.
	MaxAhead = 1000
	// ShortSleep is the longest a job sleeps and keeps its place when no limit of its account is
	// what it waits for: a Hold puts it to sleep for longer.
	ShortSleep = time.Minute
)

// Job is a recipient job of the account that has not ended.
type Job struct {
	Broadcast int64
	Recipient int64
	// Undecided says its recipient is still to be sent to and is not back in the backlog.
	Undecided bool
	// Running says a worker took the job at AttemptedAt and has not ended it.
	Running     bool
	AttemptedAt time.Time
	ScheduledAt time.Time
	// Cause is what its recipient was last put off for, empty when it was not.
	Cause deferralcause.Cause
}

// Tally is what the jobs of an account hold.
type Tally struct {
	// Taken counts the jobs that hold a place, Ready those of them that are due.
	Taken, Ready int
	// Live names the Broadcasts that have a job which will send, whether it holds a place or not.
	Live map[int64]bool
	// Last is the Broadcast of the job queued last.
	Last int64
}

// Count reads the places the jobs hold at now, the jobs in the order they were queued. A job may run
// for no longer than timeout: one that has run longer is of a process that died. open says whether
// a Broadcast sends with no Hold.
func Count(jobs []Job, open func(broadcast int64) bool, timeout time.Duration, now time.Time) Tally {
	t := Tally{Live: map[int64]bool{}}
	counted := map[int64]bool{}
	for _, j := range jobs {
		t.Last = j.Broadcast
		if !j.Undecided || j.Running && now.Sub(j.AttemptedAt) >= timeout {
			continue
		}
		t.Live[j.Broadcast] = true
		if counted[j.Recipient] || !open(j.Broadcast) || !holds(j, now) {
			continue
		}
		counted[j.Recipient] = true
		t.Taken++
		if !j.ScheduledAt.After(now) {
			t.Ready++
		}
	}
	return t
}

// holds says whether a job of an undecided recipient holds a place at now. A job that runs soon
// does, whatever an earlier wait was for; one that sleeps longer only for a limit every send of the
// account meets.
func holds(j Job, now time.Time) bool {
	if j.Running || j.ScheduledAt.Sub(now) <= ShortSleep {
		return true
	}
	switch j.Cause {
	case deferralcause.ProviderLimit, deferralcause.SendCap, deferralcause.SlowDown:
		return true
	case deferralcause.SendingWindow, deferralcause.FrequencyCap:
	}
	return false
}

// Ahead is how many jobs for a later moment an account holds beside its places, at step between two
// calls at its Provider limit; none when nothing limits it.
func Ahead(step time.Duration) int {
	if step <= 0 {
		return 0
	}
	return int(min((Horizon+step-1)/step, MaxAhead))
}

// Room is the most jobs that may be queued beside those of t.
func Room(t Tally, step time.Duration) int {
	return max(PerAccount+Ahead(step)-t.Taken, 0)
}

// Candidate is a recipient of the backlog.
type Candidate struct {
	Recipient int64
	// From is the moment it may be queued from.
	From time.Time
	// Calls is how many calls to the provider its send makes.
	Calls int
}

// Backlog is the candidates of one sending Broadcast, the ones waiting longest first.
type Backlog struct {
	Broadcast int64
	// Probe says the Broadcast is held for a reason that lifts by itself and has no job: its first
	// candidate gets one, places or not, which asks again.
	Probe      bool
	Candidates []Candidate
}

// Pick is a job to queue, due at At.
type Pick struct {
	Broadcast int64
	Recipient int64
	At        time.Time
	Calls     int
}

// Take picks what to queue at now from the backlogs, given by Broadcast id: one recipient of each in
// turn, starting after the Broadcast last, while the account has places. Under a Provider limit, step
// apart per call, the sends stand on one timeline, the first no earlier than next, and none is queued
// further ahead than the horizon.
func Take(backlogs []Backlog, last int64, t Tally, step time.Duration, next, now time.Time) []Pick {
	var picks []Pick
	var order []Pick
	var waiting []Backlog
	for _, b := range turns(backlogs, last) {
		if !b.Probe {
			waiting = append(waiting, b)
		} else if len(b.Candidates) > 0 {
			c := b.Candidates[0]
			picks = append(picks, Pick{Broadcast: b.Broadcast, Recipient: c.Recipient, At: now, Calls: c.Calls})
		}
	}
	room := Room(t, step)
	for i := 0; len(order) < room; i++ {
		before := len(order)
		for _, b := range waiting {
			if i < len(b.Candidates) {
				c := b.Candidates[i]
				order = append(order, Pick{Broadcast: b.Broadcast, Recipient: c.Recipient, At: latest(c.From, now), Calls: c.Calls})
			}
		}
		if len(order) == before {
			break
		}
	}
	if step > 0 {
		pace(order, step, next)
	}
	ahead := Ahead(step)
	for _, p := range order {
		later := p.At.After(now)
		free := t.Taken < PerAccount || later && t.Ready < PerAccount && t.Taken < PerAccount+ahead
		if !free || p.At.Sub(now) > Horizon {
			// On one timeline every send after this one goes later still.
			if step > 0 {
				break
			}
			continue
		}
		picks = append(picks, p)
		t.Taken++
		if !later {
			t.Ready++
		}
	}
	return picks
}

// turns is the backlogs from the one after the Broadcast last, around to it.
func turns(backlogs []Backlog, last int64) []Backlog {
	from := max(slices.IndexFunc(backlogs, func(b Backlog) bool { return b.Broadcast > last }), 0)
	return append(slices.Clone(backlogs[from:]), backlogs[:from]...)
}

// pace moves each pick to its moment on the account's timeline (pacing.Spread).
func pace(order []Pick, step time.Duration, next time.Time) {
	if len(order) == 0 {
		return
	}
	earliest := make([]time.Time, len(order))
	calls := make([]int, len(order))
	for i, p := range order {
		earliest[i], calls[i] = p.At, p.Calls
	}
	earliest[0] = latest(earliest[0], next)
	for i, at := range pacing.Spread(earliest, step, calls) {
		order[i].At = at
	}
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
