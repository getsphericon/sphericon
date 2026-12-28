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
	// maxSteps bounds the walk of an estimate, over a year of hours: what goes repeats long before it
	// (skipRepeats), and a page that shows an estimate never waits for one that would not end.
	maxSteps = 10_000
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

// Add is the counts with n more messages at now (HourAt), less the hours that no longer count.
func (s Sent) Add(n int, now time.Time) Sent { return s.addIn(n, s.HourAt(now)) }

// HourAt is the hour a message at now is counted in, the one to take it back from (TakeBack): the
// clock's, or the last hour counted when the clock is behind it, so that no message comes back early.
func (s Sent) HourAt(now time.Time) int64 { return max(hourOf(now), lo.Max(lo.Keys(s))) }

// TakeBack is the counts with n messages fewer in the hour they were counted in: ones that did not go
// out after all. An hour never goes below zero, and one the counts no longer hold is left alone.
func (s Sent) TakeBack(n int, hour int64) Sent {
	return lo.MapValues(s, func(messages int, sentIn int64) int {
		if sentIn != hour {
			return messages
		}
		return max(messages-n, 0)
	})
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
	// Elsewhere are the messages of other Broadcasts that go out under this limit and not under the
	// Queue's others: those of a Workspace's other accounts, under its Send cap. Once they may go, they
	// are taken to go first. An estimate from now takes them all to go at once; only that of a later
	// start lets each go from its own moment (PlannedEnd).
	Elsewhere []Batch
}

// OpensUnder is OpensAt of every ceiling together, and the limit that opens last, the first of two
// alike: now and "" when none holds the message back.
func OpensUnder(ceilings []Ceiling, broadcast bool, now time.Time) (time.Time, deferralcause.Cause) {
	opens, cause := now, deferralcause.Cause("")
	for _, c := range ceilings {
		if at := c.OpensAt(broadcast, now); at.After(opens) {
			opens, cause = at, c.Cause
		}
	}
	return opens, cause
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
	return OpensUnder(q.Ceilings, true, now)
}

// Batch is messages that may go from one moment on: a due moment of a Local-time schedule, or a start;
// the zero From is at once.
type Batch struct {
	From     time.Time
	Messages int
}

// End is when the last message of a Queue goes.
type End struct {
	At time.Time
	// WaitedFor is the maximum per 24 hours the last messages wait for, "" when none holds any back.
	WaitedFor deferralcause.Cause
	// OnDue says every earlier message was out when the last ones came, so their own moment sets the end.
	OnDue bool
}

// Last is when the messages of the batches that come by until are all out, going from the moment from
// on: in each hour as many go as the ceilings and the rate let out, and the rest in the hours after
// it. Those of a later batch count while the earlier ones still go.
func (q Queue) Last(from, until time.Time, batches ...Batch) End {
	return q.walk(from, until, from, batches)
}

// PlannedEnd is Last, going from now on, of messages planned to start at start, one of the batches: it
// ends when they are all out, never before start. Unlike Last it forgets the waits that are over before
// start: only what holds a message back from start on is waited for.
func (q Queue) PlannedEnd(now, start time.Time, batches ...Batch) End {
	end := q.walk(now, start, start, batches)
	end.At = lo.Latest(end.At, start)
	return end
}

// walk is Last, where a wait that is over by since is forgotten. With since at from, the estimate is
// from now.
func (q Queue) walk(from, until, since time.Time, batches []Batch) End {
	fromNow := !since.After(from)
	run := queueRun{
		PerSecond: q.PerSecond, Ceilings: slices.Clone(q.Ceilings),
		coming:    inOrder(batches),
		elsewhere: make([]int, len(q.Ceilings)),
		ahead: lo.Map(q.Ceilings, func(c Ceiling, _ int) []Batch {
			if fromNow {
				return lo.Map(c.Elsewhere, func(b Batch, _ int) Batch { return Batch{Messages: b.Messages} })
			}
			return inOrder(c.Elsewhere)
		}),
	}
	run.arrive(from)
	end := End{At: from}
	at := from
	for range maxSteps {
		// Before the break: with no message planned at since, the walk ends right here.
		if at.Equal(since) {
			end.WaitedFor, end.OnDue = "", false
		}
		if run.left == 0 && !run.awaits(until) {
			break
		}
		next := run.nextStep(at)
		went, short := run.step(at, next)
		if short != "" {
			end.WaitedFor = short
		}
		end.At = at.UTC().Add(q.lasts(went))
		idle := run.left == 0
		if run.arrive(next) > 0 && idle {
			end.WaitedFor, end.OnDue = "", true
		}
		at = run.skipRepeats(next)
	}
	return end
}

// inOrder is the batches by the moment they may go from.
func inOrder(batches []Batch) []Batch {
	return slices.SortedFunc(slices.Values(batches), func(a, b Batch) int { return a.From.Compare(b.From) })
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

	// left is the messages that may go and have not, coming the batches still ahead, in order.
	left   int
	coming []Batch
	// elsewhere and ahead are left and coming of the messages elsewhere under each ceiling.
	elsewhere []int
	ahead     [][]Batch
	// cycle is what went in each hour of the running stretch of countedHours, the Queue's own messages
	// first and then those elsewhere under each ceiling; previous is the stretch before it.
	cycle, previous [][]int
}

// arrive takes in the batches that come by at and says how many messages they hold.
func (r *queueRun) arrive(at time.Time) int {
	came := 0
	for len(r.coming) > 0 && !r.coming[0].From.After(at) {
		came += r.coming[0].Messages
		r.coming = r.coming[1:]
	}
	r.left += came
	arrived := came
	for i := range r.ahead {
		for len(r.ahead[i]) > 0 && !r.ahead[i][0].From.After(at) {
			arrived += r.ahead[i][0].Messages
			r.elsewhere[i] += r.ahead[i][0].Messages
			r.ahead[i] = r.ahead[i][1:]
		}
	}
	// Messages that arrive break the pattern skipRepeats looks for.
	if arrived > 0 {
		r.cycle, r.previous = nil, nil
	}
	return came
}

// awaits says a batch that comes by until is still ahead.
func (r *queueRun) awaits(until time.Time) bool {
	return len(r.coming) > 0 && !r.coming[0].From.After(until)
}

// nextStep is the end of the step that starts at at: the end of its hour, or the next batch in it.
// With nothing left to go it is the next batch, however far.
func (r *queueRun) nextStep(at time.Time) time.Time {
	next := at.Truncate(time.Hour).Add(time.Hour)
	first, ok := r.nextArrival()
	if !ok {
		return next
	}
	idle := r.left == 0 && lo.Sum(r.elsewhere) == 0
	if idle || !first.After(next) {
		return first
	}
	return next
}

// nextArrival is when the next batch still ahead comes, of the Queue or elsewhere; false with none.
func (r *queueRun) nextArrival() (time.Time, bool) {
	heads := lo.FilterMap(append([][]Batch{r.coming}, r.ahead...), func(batches []Batch, _ int) (time.Time, bool) {
		if len(batches) == 0 {
			return time.Time{}, false
		}
		return batches[0].From, true
	})
	if len(heads) == 0 {
		return time.Time{}, false
	}
	return slices.MinFunc(heads, time.Time.Compare), true
}

// step lets out what may go from at to next, within one hour unless nothing is left to go. short is the limit that kept the rest
// back, "" when the rate did or none is left.
func (r *queueRun) step(at, next time.Time) (went int, short deferralcause.Cause) {
	hour := hourOf(at)
	// A longer step has nothing to let out, and the rate of years overflows a Duration.
	went = r.fits(min(next.Sub(at), time.Hour))
	row := make([]int, 1, 1+len(r.Ceilings))
	for i := range r.Ceilings {
		c := &r.Ceilings[i]
		room := max(c.part(true)-c.Sent.countedIn(hour), 0)
		first := min(r.elsewhere[i], room)
		r.elsewhere[i] -= first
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

// skipRepeats leaves out the stretches that would go as the last one did, and says where the walk goes
// on from next. What an hour lets out follows from the 24 hours before it, so once a stretch repeats the
// one before, all do until a count runs out or a batch arrives: a large Broadcast under a small maximum
// is not walked for years, before a later batch comes or after. The counts move on with the walk.
func (r *queueRun) skipRepeats(next time.Time) time.Time {
	if len(r.cycle) < countedHours {
		return next
	}
	// Within a stretch every message counted at its start comes back, so something goes in each second one.
	if !slices.EqualFunc(r.cycle, r.previous, slices.Equal) {
		r.previous, r.cycle = r.cycle, nil
		return next
	}
	left := append([]int{r.left}, r.elsewhere...)
	repeats := math.MaxInt
	perCycle := make([]int, len(left))
	for i := range left {
		perCycle[i] = lo.SumBy(r.cycle, func(row []int) int { return row[i] })
		if perCycle[i] > 0 {
			// The last whole stretch is walked, so that the run ends in it as it would have.
			repeats = min(repeats, max(left[i]/perCycle[i]-1, 0))
		}
	}
	if arrival, ok := r.nextArrival(); ok {
		repeats = min(repeats, int(arrival.Sub(next)/(countedHours*time.Hour)))
	}
	r.left -= repeats * perCycle[0]
	for i := range r.elsewhere {
		r.elsewhere[i] -= repeats * perCycle[1+i]
	}
	hours := int64(repeats) * countedHours
	for i := range r.Ceilings {
		c := &r.Ceilings[i]
		c.Sent = lo.MapKeys(c.Sent, func(_ int, sentIn int64) int64 { return sentIn + hours })
	}
	r.previous, r.cycle = r.cycle, nil
	// In seconds: the years a large Broadcast takes overflow a Duration.
	return time.Unix(next.Unix()+hours*int64(time.Hour/time.Second), int64(next.Nanosecond())).UTC()
}
