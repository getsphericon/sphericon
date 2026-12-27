// Package dailylimit is the rule of a maximum per 24 hours (ADR 0406, ADR 0312), the same for a
// Connection's Provider limit and a Workspace's Send cap: how many messages still count, whether one
// may go and when, and when the last of many goes.
package dailylimit

import (
	"math"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

const (
	// countedHours is how many hours of the clock count at any moment: the running one and the 24
	// before it. The oldest of them began up to 25 hours ago, so a message comes back when all of its
	// hour is a day old, up to an hour later than at the provider and never earlier.
	countedHours = 25
	// headroomShare is the share of a maximum that is its Daily headroom: one in headroomShare.
	headroomShare = 10
)

// BroadcastPart is what Broadcasts may bring the messages counted of a maximum of perDay to: all of
// it less the Daily headroom, its tenth rounded down.
func BroadcastPart(perDay int) int { return perDay - perDay/headroomShare }

// Sent is the messages that went out by the hour of the clock, in hours since the Unix epoch.
type Sent map[int64]int

func hourOf(at time.Time) int64 { return at.Unix() / int64(time.Hour/time.Second) }

func startOf(hour int64) time.Time {
	return time.Unix(hour*int64(time.Hour/time.Second), 0).UTC()
}

// Counted is how many messages count at now.
func (s Sent) Counted(now time.Time) int { return s.countedIn(hourOf(now)) }

func (s Sent) countedIn(hour int64) int {
	n := 0
	for sentIn, messages := range s {
		if sentIn > hour-countedHours {
			n += messages
		}
	}
	return n
}

// Add is the counts with n more messages at now, less the hours that no longer count. A clock behind
// the one that counted last adds to the last hour, so that no message comes back early.
func (s Sent) Add(n int, now time.Time) Sent {
	return s.addIn(n, max(hourOf(now), lo.Max(lo.Keys(s))))
}

func (s Sent) addIn(n int, hour int64) Sent {
	added := lo.PickBy(s, func(sentIn int64, _ int) bool { return sentIn > hour-countedHours })
	added[hour] += n
	return added
}

// Limit is a maximum per 24 hours, at least 1, and what went out under it.
type Limit struct {
	PerDay int
	Sent   Sent
}

// part is what a message may bring the count to.
func (l Limit) part(broadcast bool) int {
	if broadcast {
		return BroadcastPart(l.PerDay)
	}
	return l.PerDay
}

// OpensAt is the moment, from now on, one more message may go: now when it may at once. broadcast
// says it is of a Broadcast, which leaves the Daily headroom free.
func (l Limit) OpensAt(broadcast bool, now time.Time) time.Time {
	part, hour := l.part(broadcast), hourOf(now)
	counted := l.Sent.countedIn(hour)
	if counted < part {
		return now
	}
	hours := lo.Filter(lo.Keys(l.Sent), func(sentIn int64, _ int) bool { return sentIn > hour-countedHours })
	slices.Sort(hours)
	for _, sentIn := range hours {
		if counted -= l.Sent[sentIn]; counted < part {
			return startOf(sentIn + countedHours)
		}
	}
	return now
}

// Ceiling is one of the limits a Queue goes out under.
type Ceiling struct {
	Limit
	// Cause names the limit.
	Cause deferralcause.Cause
	// Elsewhere is how many messages of other Broadcasts go out under this limit and not under the
	// Queue's others: those of a Workspace's other accounts, under its Send cap. They are taken to go
	// first.
	Elsewhere int
}

// Queue is what the messages of the Broadcasts of one account go out under.
type Queue struct {
	// PerSecond is how many go a second, nil when nothing says.
	PerSecond *int
	// Ceilings are the maximums per 24 hours. Of two that stop the messages alike, the first is named.
	Ceilings []Ceiling
}

// Under is the queue with the maximum of cause alone: what that limit by itself does to it.
func (q Queue) Under(cause deferralcause.Cause) Queue {
	return Queue{Ceilings: lo.Filter(q.Ceilings, func(c Ceiling, _ int) bool { return c.Cause == cause })}
}

// Opens is the moment, from now on, the next message may go and the limit it waits for: now and ""
// when no maximum per 24 hours holds it back.
func (q Queue) Opens(now time.Time) (time.Time, deferralcause.Cause) {
	opens, cause := now, deferralcause.Cause("")
	for _, c := range q.Ceilings {
		if at := c.OpensAt(true, now); at.After(opens) {
			opens, cause = at, c.Cause
		}
	}
	return opens, cause
}

// End is when the last message of a Queue goes.
type End struct {
	At time.Time
	// WaitedFor is the maximum per 24 hours the last messages wait for, "" when none holds any back.
	WaitedFor deferralcause.Cause
}

// Last is when the last of n messages goes, the first of them at from: in each hour as many go as the
// ceilings and the rate let out, and the rest in the hours after it.
func (q Queue) Last(n int, from time.Time) End {
	run := queueRun{Queue: Queue{PerSecond: q.PerSecond, Ceilings: slices.Clone(q.Ceilings)}, left: n}
	end := End{At: from}
	for at := from; run.left > 0; at = startOf(hourOf(at) + 1) {
		went, short := run.hour(at)
		if short != "" {
			end.WaitedFor = short
		}
		hour := hourOf(at)
		end.At = startOf(hour + run.skipped).Add(at.Sub(startOf(hour)) + q.lasts(went))
		run.skipRepeats()
	}
	return end
}

// fits is how many messages the rate lets start within d.
func (q Queue) fits(d time.Duration) int {
	if q.PerSecond == nil {
		return math.MaxInt
	}
	return int(d * time.Duration(*q.PerSecond) / time.Second)
}

// lasts is how long n messages take at the rate.
func (q Queue) lasts(n int) time.Duration {
	if q.PerSecond == nil {
		return 0
	}
	return time.Duration(n) * time.Second / time.Duration(*q.PerSecond)
}

// queueRun walks a Queue hour by hour.
type queueRun struct {
	Queue
	left int
	// cycle is what went in each hour of the running stretch of countedHours, the Queue's own messages
	// first and then those elsewhere under each ceiling; previous is the stretch before it.
	cycle, previous [][]int
	// skipped is the hours skipRepeats left out.
	skipped int64
}

// hour lets out what may go from at to the end of its hour. short is the limit that kept the rest
// back, "" when the rate did or none is left.
func (r *queueRun) hour(at time.Time) (went int, short deferralcause.Cause) {
	hour := hourOf(at)
	went = r.fits(startOf(hour + 1).Sub(at))
	row := make([]int, 1, 1+len(r.Ceilings))
	for i := range r.Ceilings {
		c := &r.Ceilings[i]
		room := max(c.part(true)-c.Sent.countedIn(hour), 0)
		first := min(c.Elsewhere, room)
		c.Elsewhere -= first
		c.Sent = c.Sent.addIn(first, hour)
		row = append(row, first)
		if room-first < went {
			went, short = room-first, c.Cause
		}
	}
	if r.left <= went {
		went, short = r.left, ""
	}
	for i := range r.Ceilings {
		r.Ceilings[i].Sent = r.Ceilings[i].Sent.addIn(went, hour)
	}
	r.left -= went
	row[0] = went
	r.cycle = append(r.cycle, row)
	return went, short
}

// skipRepeats leaves out the stretches that would go as the last one did. What an hour lets out
// follows from the 24 hours before it, so once a stretch repeats the one before, all do until a
// count runs out: a large Broadcast under a small maximum is not walked for years.
func (r *queueRun) skipRepeats() {
	if len(r.cycle) < countedHours {
		return
	}
	sent := lo.SumBy(r.cycle, func(row []int) int { return lo.Sum(row) })
	if sent > 0 && slices.EqualFunc(r.cycle, r.previous, slices.Equal) {
		left := append([]int{r.left}, lo.Map(r.Ceilings, func(c Ceiling, _ int) int { return c.Elsewhere })...)
		repeats := math.MaxInt
		perCycle := make([]int, len(left))
		for i := range left {
			perCycle[i] = lo.SumBy(r.cycle, func(row []int) int { return row[i] })
			if perCycle[i] > 0 {
				// The last whole stretch is walked, so that the run ends in it as it would have.
				repeats = min(repeats, max(left[i]/perCycle[i]-1, 0))
			}
		}
		r.left -= repeats * perCycle[0]
		for i := range r.Ceilings {
			r.Ceilings[i].Elsewhere -= repeats * perCycle[1+i]
		}
		r.skipped += int64(repeats) * countedHours
	}
	r.previous, r.cycle = r.cycle, nil
}
