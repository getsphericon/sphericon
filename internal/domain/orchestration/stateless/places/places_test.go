package places_test

import (
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

var now = time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)

const jobTimeout = time.Minute

func open(int64) bool { return true }

// offset draws a moment from an hour before now to a day after it.
func offset(rt *rapid.T, label string) time.Time {
	return now.Add(time.Duration(rapid.Int64Range(int64(-time.Hour), int64(24*time.Hour)).Draw(rt, label)))
}

func jobs(rt *rapid.T) []places.Job {
	return rapid.SliceOfN(rapid.Custom(func(rt *rapid.T) places.Job {
		return places.Job{
			Broadcast: rapid.Int64Range(1, 4).Draw(rt, "broadcast"), Recipient: rapid.Int64Range(1, 30).Draw(rt, "recipient"),
			Undecided: rapid.Bool().Draw(rt, "undecided"), Running: rapid.Bool().Draw(rt, "running"),
			AttemptedAt: offset(rt, "attempted"), ScheduledAt: offset(rt, "scheduled"),
			Cause: rapid.SampledFrom([]deferralcause.Cause{"", deferralcause.ProviderLimit, deferralcause.SendingWindow}).Draw(rt, "cause"),
		}
	}), 0, 20).Draw(rt, "jobs")
}

// A decided recipient's job, and one that has run for longer than a job may, hold nothing and make
// no Broadcast live.
func TestAJobThatWillSendNothingCountsForNothing(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dead := lo.Map(jobs(rt), func(j places.Job, i int) places.Job {
			if i%2 == 0 {
				j.Undecided = false
				return j
			}
			j.Running, j.AttemptedAt = true, now.Add(-jobTimeout)
			return j
		})

		tally := places.Count(dead, open, jobTimeout, now)

		require.Zero(rt, tally.Taken)
		require.Empty(rt, tally.Live)
	})
}

// A recipient holds one place however many jobs it has, and no more jobs are ready than hold one.
func TestARecipientHoldsNoMoreThanOnePlace(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		queued := jobs(rt)
		doubled := append(slices.Clone(queued), queued...)

		tally := places.Count(queued, open, jobTimeout, now)
		again := places.Count(doubled, open, jobTimeout, now)

		require.Equal(rt, tally.Taken, again.Taken)
		require.LessOrEqual(rt, tally.Ready, tally.Taken)
	})
}

// A job that sleeps long holds a place only when it waits for a limit of the account, and none while
// its Broadcast is held, which still has a job.
func TestAJobThatSleepsLongHoldsAPlaceOnlyForALimitOfTheAccount(t *testing.T) {
	cases := []struct {
		cause deferralcause.Cause
		open  bool
		want  int
	}{
		{deferralcause.ProviderLimit, true, 1},
		{deferralcause.SendCap, true, 1},
		{deferralcause.SlowDown, true, 1},
		{deferralcause.SendingWindow, true, 0},
		{"", true, 0},
		{deferralcause.ProviderLimit, false, 0},
	}
	for _, c := range cases {
		asleep := places.Job{Broadcast: 1, Recipient: 1, Undecided: true, ScheduledAt: now.Add(places.ShortSleep + time.Second), Cause: c.cause}

		tally := places.Count([]places.Job{asleep}, func(int64) bool { return c.open }, jobTimeout, now)

		assert.Equal(t, c.want, tally.Taken, "%s open=%v", c.cause, c.open)
		assert.True(t, tally.Live[1])
	}
}

func backlogs(rt *rapid.T) []places.Backlog {
	n := rapid.IntRange(1, 4).Draw(rt, "broadcasts")
	return lo.Times(n, func(b int) places.Backlog {
		size := rapid.IntRange(0, 30).Draw(rt, "size")
		return places.Backlog{Broadcast: int64(b + 1), Candidates: lo.Times(size, func(i int) places.Candidate {
			return places.Candidate{Recipient: int64(b*100 + i), From: now, Calls: rapid.IntRange(1, 3).Draw(rt, "calls")}
		})}
	})
}

// With nothing limiting the route, what is queued fills the places and no more: one recipient of each
// Broadcast in turn.
func TestTakeFillsThePlaces(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		waiting := backlogs(rt)
		taken := rapid.IntRange(0, 6).Draw(rt, "taken")

		picks := places.Take(waiting, 0, places.Tally{Taken: taken, Ready: taken}, 0, time.Time{}, now)

		inTurn := lo.Interleave(lo.Map(waiting, func(b places.Backlog, _ int) []int64 {
			return lo.Map(b.Candidates, func(c places.Candidate, _ int) int64 { return c.Recipient })
		})...)
		recipients := lo.Map(picks, func(p places.Pick, _ int) int64 { return p.Recipient })
		require.Equal(rt, append([]int64{}, lo.Slice(inTurn, 0, max(places.PerAccount-taken, 0))...), append([]int64{}, recipients...))
	})
}

// Under a Provider limit each send goes a step per call after the one before it, none before the
// account's next moment or past the horizon.
func TestTakePacesByTheCallsOfEachSend(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		step := time.Duration(rapid.Int64Range(int64(5*time.Millisecond), int64(time.Minute)).Draw(rt, "step"))
		next := now.Add(time.Duration(rapid.Int64Range(int64(-time.Minute), int64(time.Minute)).Draw(rt, "next")))

		picks := places.Take(backlogs(rt), 0, places.Tally{}, step, next, now)

		at := lo.Map(picks, func(p places.Pick, _ int) time.Time { return p.At })
		want := lo.Map(picks, func(_ places.Pick, i int) time.Time {
			if i == 0 {
				return lo.Latest(now, next)
			}
			return picks[i-1].At.Add(time.Duration(picks[i-1].Calls) * step)
		})
		require.Equal(rt, want, at)
		require.Empty(rt, lo.Filter(at, func(t time.Time, _ int) bool { return t.Sub(now) > places.Horizon }))
		require.Empty(rt, lo.Drop(picks, places.PerAccount+places.Ahead(step)))
	})
}

// An account with no job takes turns: after the Broadcast queued last comes the next, around.
func TestTheTurnsGoOnAfterTheLastBroadcast(t *testing.T) {
	two := func(b int64) places.Backlog {
		return places.Backlog{Broadcast: b, Candidates: []places.Candidate{{Recipient: b * 10, From: now}, {Recipient: b*10 + 1, From: now}}}
	}

	picks := places.Take([]places.Backlog{two(1), two(2), two(3)}, 1, places.Tally{}, 0, time.Time{}, now)

	assert.Equal(t, []int64{20, 30, 10, 21}, lo.Map(picks, func(p places.Pick, _ int) int64 { return p.Recipient }))
}

// What the horizon holds bounds the jobs ahead, up to the cap.
func TestAheadIsWhatTheHorizonHolds(t *testing.T) {
	cases := map[time.Duration]int{
		0: 0, time.Hour: 1, places.Horizon: 1, time.Second: 10, 20 * time.Millisecond: 500, 10 * time.Millisecond: places.MaxAhead,
		time.Millisecond: places.MaxAhead,
	}
	for step, want := range cases {
		assert.Equal(t, want, places.Ahead(step), "a step of %s", step)
	}
}

// A held Broadcast with no job gets one, though every place is taken.
func TestAProbeIsQueuedBesideFullPlaces(t *testing.T) {
	held := places.Backlog{Broadcast: 1, Probe: true, Candidates: []places.Candidate{{Recipient: 7}, {Recipient: 8}}}

	picks := places.Take([]places.Backlog{held}, 0, places.Tally{Taken: places.PerAccount}, 0, time.Time{}, now)

	assert.Equal(t, []places.Pick{{Broadcast: 1, Recipient: 7, At: now}}, picks)
}

// The tally of a queue with a job of each kind, at the boundaries of each rule.
func TestCountTellsThePlacesTakenFromTheReadyOnes(t *testing.T) {
	job := func(recipient int64, scheduled time.Duration) places.Job {
		return places.Job{Broadcast: 1, Recipient: recipient, Undecided: true, ScheduledAt: now.Add(scheduled)}
	}
	running := job(4, time.Hour)
	running.Running, running.AttemptedAt = true, now.Add(-jobTimeout+time.Nanosecond)
	dead := job(5, 0)
	dead.Broadcast, dead.Running, dead.AttemptedAt = 2, true, now.Add(-jobTimeout)
	queued := []places.Job{job(1, 0), job(2, time.Second), job(3, places.ShortSleep), running, dead, job(6, places.ShortSleep+time.Nanosecond)}

	tally := places.Count(queued, open, jobTimeout, now)

	assert.Equal(t, places.Tally{Taken: 4, Ready: 1, Live: map[int64]bool{1: true}, Last: 1}, tally)
}

func TestRoomIsThePlacesAndTheHorizonLessWhatIsTaken(t *testing.T) {
	assert.Equal(t, 2, places.Room(places.Tally{Taken: 2}, 0))
	assert.Equal(t, 12, places.Room(places.Tally{Taken: 2}, time.Second))
	assert.Zero(t, places.Room(places.Tally{Taken: 20}, time.Second))
}

// Under a limit of one a second the places go to the sends that are due, and the horizon's ten jobs
// only to later ones, while fewer than four are due.
func TestTakeHoldsJobsAheadOnlyForALaterMoment(t *testing.T) {
	waiting := []places.Backlog{{Broadcast: 1, Candidates: lo.Times(30, func(i int) places.Candidate {
		return places.Candidate{Recipient: int64(i), From: now, Calls: 1}
	})}}
	seconds := func(from, to int) []time.Duration {
		return lo.RepeatBy(to-from+1, func(i int) time.Duration { return time.Duration(from+i) * time.Second })
	}
	cases := []struct {
		name  string
		tally places.Tally
		next  time.Duration
		want  []time.Duration
	}{
		{"an empty account", places.Tally{}, 0, seconds(0, 10)},
		{"one place left", places.Tally{Taken: 3, Ready: 3}, 0, seconds(0, 0)},
		{"every place due", places.Tally{Taken: 4, Ready: 4}, time.Second, []time.Duration{}},
		{"places full, none due", places.Tally{Taken: 4}, time.Second, seconds(1, 10)},
		{"places full, the next one due", places.Tally{Taken: 4}, 0, []time.Duration{}},
		{"the horizon's jobs full", places.Tally{Taken: 14}, time.Second, []time.Duration{}},
	}
	for _, c := range cases {
		picks := places.Take(waiting, 0, c.tally, time.Second, now.Add(c.next), now)

		at := lo.Map(picks, func(p places.Pick, _ int) time.Duration { return p.At.Sub(now) })
		assert.Equal(t, c.want, append([]time.Duration{}, at...), c.name)
	}
}

// With no limit a recipient not due yet holds up no other, and takes a place only within the
// horizon.
func TestARecipientNotYetDueHoldsUpNoOtherWithoutALimit(t *testing.T) {
	one := func(broadcast int64, from time.Duration) places.Backlog {
		return places.Backlog{Broadcast: broadcast, Candidates: []places.Candidate{{Recipient: broadcast, From: now.Add(from)}}}
	}
	recipients := func(picks []places.Pick) []int64 {
		return lo.Map(picks, func(p places.Pick, _ int) int64 { return p.Recipient })
	}

	picks := places.Take([]places.Backlog{one(1, places.Horizon+time.Second), one(2, 0), one(3, places.Horizon)}, 0, places.Tally{}, 0, time.Time{}, now)
	full := places.Take([]places.Backlog{one(1, time.Second)}, 0, places.Tally{Taken: places.PerAccount}, 0, time.Time{}, now)

	assert.Equal(t, []int64{2, 3}, recipients(picks))
	assert.Empty(t, full)
}

// A held Broadcast with nothing due gets no job.
func TestAProbeWithNothingDueQueuesNothing(t *testing.T) {
	picks := places.Take([]places.Backlog{{Broadcast: 1, Probe: true}}, 0, places.Tally{}, 0, time.Time{}, now)

	assert.Empty(t, picks)
}
