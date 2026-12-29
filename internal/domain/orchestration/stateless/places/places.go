// Package places is the rule of the jobs a sending account holds in the queue (ADR 0398), told in the
// words of a Broadcast's recipients; the Steps of Automations that send hold theirs by it too, each
// Enrollment as a recipient (ADR 0419):
// which job holds a place, how many places are free, whose turn it is and how many an account
// queues at its Provider limit.
package places

import (
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

const (
	// PerAccount is how many recipient jobs of one sending account with no Provider limit stand in the queue at once: twice
	// the calls a replica makes at once to an account (maxCallsPerAccount of
	// internal/infra/providerexecutor), so that a place is never idle while the next job is queued.
	PerAccount = 4
	// Horizon is how far ahead of the moment it may go a send is queued: twice how often river makes
	// a scheduled job available.
	Horizon = 10 * time.Second
	// MaxWindow is the most jobs an account queues: what half a second of 100 sends a second takes,
	// which two calls at once carry no more than (ADR 0409).
	MaxWindow = 50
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
	// Taken counts the jobs that hold a place.
	Taken int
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
	case deferralcause.ProviderLimit, deferralcause.SendCap, deferralcause.SlowDown, deferralcause.NotAnswering:
		return true
	case deferralcause.SendingWindow, deferralcause.FrequencyCap:
	}
	return false
}

// Window is how many jobs an account queues at a Provider limit of perSecond messages a second: what
// half a second of the limit takes, so that a job is there for each slot while the next is queued,
// at least what keeps the calls of a limit that allows them busy, and at most MaxWindow. PerAccount
// with no limit.
func Window(perSecond int) int {
	if perSecond <= 0 {
		return PerAccount
	}
	return min(max((perSecond+1)/2, min(PerAccount, perSecond)), MaxWindow)
}

// Room is the most jobs that may be queued beside those of t, in a window of window.
func Room(t Tally, window int) int {
	return max(window-t.Taken, 0)
}

// Candidate is a recipient of the backlog.
type Candidate struct {
	Recipient int64
	// From is the moment it may be queued from.
	From time.Time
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
}

// Take picks what to queue at now from the backlogs, given by Broadcast id: one recipient of each in
// turn, starting after the Broadcast last, while the account's window has room. Each is due at once,
// or at the moment it may be queued from, up to the horizon: the Provider limit sets its pace where
// it is sent (ADR 0409). What is due now is taken before what is due later.
func Take(backlogs []Backlog, last int64, t Tally, window int, now time.Time) []Pick {
	var picks []Pick
	var waiting []Backlog
	for _, b := range turns(backlogs, last) {
		if !b.Probe {
			waiting = append(waiting, b)
		} else if len(b.Candidates) > 0 {
			picks = append(picks, Pick{Broadcast: b.Broadcast, Recipient: b.Candidates[0].Recipient, At: now})
		}
	}
	// What is due now takes the places before what is due later, so that a Broadcast whose moment
	// is near holds up no other of the account.
	room := Room(t, window)
	longest := 0
	for _, b := range waiting {
		longest = max(longest, len(b.Candidates))
	}
	for _, horizon := range []time.Duration{0, Horizon} {
		for i := range longest {
			for _, b := range waiting {
				if i >= len(b.Candidates) || room == 0 {
					continue
				}
				c := b.Candidates[i]
				at := latest(c.From, now)
				later := at.Sub(now)
				// The first pass takes what is due, the second what is not yet.
				if later <= horizon && (horizon == 0 || later > 0) {
					picks = append(picks, Pick{Broadcast: b.Broadcast, Recipient: c.Recipient, At: at})
					room--
				}
			}
		}
	}
	return picks
}

// turns is the backlogs from the one after the Broadcast last, around to it.
func turns(backlogs []Backlog, last int64) []Backlog {
	from := max(slices.IndexFunc(backlogs, func(b Backlog) bool { return b.Broadcast > last }), 0)
	return append(slices.Clone(backlogs[from:]), backlogs[:from]...)
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
