package dailylimit_test

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

var noon = time.Date(2030, time.March, 4, 12, 0, 0, 0, time.UTC)

// at is noon and the given hours and minutes after it.
func at(hours, minutes int) time.Time {
	return noon.Add(time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute)
}

func TestABroadcastLeavesTheLastTenthOfTheMaximum(t *testing.T) {
	for perDay, want := range map[int]int{50_000: 45_000, 200: 180, 19: 18, 10: 9, 9: 9, 1: 1} {
		assert.Equal(t, want, dailylimit.BroadcastPart(perDay), "of %d", perDay)
	}
}

func TestASendWaitsUntilTheHourOfEarlierMessagesComesBack(t *testing.T) {
	// 60 sent within the hour of noon, 40 within the hour of 15:00.
	sent := dailylimit.Sent(nil).Add(60, at(0, 10)).Add(40, at(3, 59))
	for name, c := range map[string]struct {
		perDay    int
		broadcast bool
		now       time.Time
		want      time.Time
	}{
		"room for one more":                          {101, false, at(4, 0), at(4, 0)},
		"the maximum is spent":                       {100, false, at(4, 0), at(25, 0)},
		"a day after the first, its hour still full": {100, false, at(24, 30), at(25, 0)},
		"the hour is over a day old":                 {100, false, at(25, 0), at(25, 0)},
		"a broadcast stops at its part":              {110, true, at(4, 0), at(25, 0)},
		"an automation goes on past it":              {110, false, at(4, 0), at(4, 0)},
		"a broadcast has room under its part":        {112, true, at(4, 0), at(4, 0)},
		"a lowered maximum waits for both hours":     {40, false, at(4, 0), at(28, 0)},
		"the hour that came back is not waited for":  {40, false, at(25, 0), at(28, 0)},
		"nothing counts once both hours are back":    {1, true, at(28, 0), at(28, 0)},
	} {
		limit := dailylimit.Limit{PerDay: c.perDay, Sent: sent}

		assert.Equal(t, c.want, limit.OpensAt(c.broadcast, c.now), name)
	}
}

// Whatever went out before and after a message, taking it back leaves the counts of the others.
func TestTakingAMessageBackLeavesTheCountsOfTheOthers(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		moments := rapid.SliceOfN(rapid.IntRange(0, 20*60), 1, 40).Draw(t, "minutes")
		slices.Sort(moments)
		taken := rapid.IntRange(0, len(moments)-1).Draw(t, "taken back")
		before, message, after := moments[:taken], moments[taken], moments[taken+1:]
		hour := sentAt(nil, before).HourAt(at(0, message))

		back := sentAt(nil, moments).TakeBack(1, hour)

		others := sentAt(sentAt(nil, before), after)
		for later := range 48 {
			assert.Equal(t, others.Counted(at(later, 0)), back.Counted(at(later, 0)), "at hour %d", later)
		}
	})
}

// sentAt is sent with one more message at each of the minutes after noon.
func sentAt(sent dailylimit.Sent, minutes []int) dailylimit.Sent {
	return lo.Reduce(minutes, func(sent dailylimit.Sent, minute int, _ int) dailylimit.Sent { return sent.Add(1, at(0, minute)) }, sent)
}

// Whatever the maximum and the moments messages are asked for at, no 24 hours hold more than it.
func TestNoTwentyFourHoursHoldMoreThanTheMaximum(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		perDay := rapid.IntRange(1, 60).Draw(t, "per day")
		var sent dailylimit.Sent
		asks := rapid.IntRange(1, 300).Draw(t, "asks")
		went := make([]time.Time, 0, asks)
		now := noon
		for range asks {
			now = now.Add(time.Duration(rapid.IntRange(0, 90).Draw(t, "minutes")) * time.Minute)
			limit := dailylimit.Limit{PerDay: perDay, Sent: sent}
			opens := limit.OpensAt(rapid.Bool().Draw(t, "broadcast"), now)
			now = opens // a refused one asks again at the moment it was given
			sent = sent.Add(1, now)
			went = append(went, now)
		}

		assert.LessOrEqual(t, mostWithinADay(went), perDay)
	})
}

// mostWithinADay is the most of the moments, in order, that any 24 hours hold.
func mostWithinADay(moments []time.Time) int {
	most, first := 0, 0
	for last, moment := range moments {
		for moment.Sub(moments[first]) >= 24*time.Hour {
			first++
		}
		most = max(most, last-first+1)
	}
	return most
}

// The counts hold only the hours that still count, however long the messages go on.
func TestTheCountsForgetTheHoursThatCameBack(t *testing.T) {
	var sent dailylimit.Sent
	for hour := range 100 {
		sent = sent.Add(1, at(hour, 0))
	}

	oldest := slices.Min(slices.Collect(maps.Keys(sent)))
	assert.Equal(t, at(75, 0).Unix()/3600, oldest)
	assert.Equal(t, 25, sent.Counted(at(99, 0)))
}

// A message comes off the hour it was counted in, whatever has been counted since.
func TestAMessageTakenBackComesOffItsOwnHour(t *testing.T) {
	firstHour, laterHour := dailylimit.Sent(nil).HourAt(at(0, 10)), dailylimit.Sent(nil).HourAt(at(2, 0))
	sent := dailylimit.Sent(nil).Add(3, at(0, 10)).Add(2, at(2, 0))
	for name, c := range map[string]struct {
		n    int
		hour int64
		want dailylimit.Sent
	}{
		"of an earlier hour":          {1, firstHour, dailylimit.Sent{firstHour: 2, laterHour: 2}},
		"all of an hour":              {2, laterHour, dailylimit.Sent{firstHour: 3, laterHour: 0}},
		"never below zero":            {5, laterHour, dailylimit.Sent{firstHour: 3, laterHour: 0}},
		"an hour that is not counted": {1, firstHour - 30, dailylimit.Sent{firstHour: 3, laterHour: 2}},
	} {
		assert.Equal(t, c.want, sent.TakeBack(c.n, c.hour), name)
	}
	assert.Equal(t, 5, sent.Counted(at(2, 0)), "the counts it was taken from stay as they were")
}

// A clock behind the last one counts in the last hour, and that hour is the one to take back from.
func TestAClockThatRanBackNamesTheHourItCountedIn(t *testing.T) {
	ahead := dailylimit.Sent(nil).Add(1, at(2, 0))

	hour := ahead.HourAt(at(1, 0))

	assert.Equal(t, at(2, 0).Unix()/3600, hour)
	assert.Equal(t, ahead, ahead.Add(1, at(1, 0)).TakeBack(1, hour))
}

// accountQueue is an account of 50,000 messages per 24 hours at 14 a second, with nothing sent.
func accountQueue() dailylimit.Queue {
	return dailylimit.Queue{PerSecond: new(14), Ceilings: []dailylimit.Ceiling{
		{PerDay: 50_000, Cause: deferralcause.ProviderLimit},
	}}
}

// last is the end of n messages that may all go from the moment from on.
func last(q dailylimit.Queue, n int, from time.Time) dailylimit.End {
	return q.Last(from, from, dailylimit.Batch{From: from, Messages: n})
}

// 120,000 messages go in three parts, 45,000, 45,000 and 30,000, each about a day after the one before.
func TestALargeBroadcastGoesInPartsADayApart(t *testing.T) {
	for name, c := range map[string]struct {
		n    int
		from time.Time
		want dailylimit.End
	}{
		"within its part": {45_000, at(0, 0), dailylimit.End{At: at(0, 0).Add(45_000 * time.Second / 14)}},
		"in three parts": {120_000, at(0, 0), dailylimit.End{
			At: at(50, 0).Add(30_000 * time.Second / 14), WaitedFor: deferralcause.ProviderLimit,
		}},
		// 25,200 go before 13:00 and 19,800 after it, and come back an hour apart too.
		"from the middle of an hour": {120_000, at(0, 30), dailylimit.End{
			At: at(51, 0).Add(4_800 * time.Second / 14), WaitedFor: deferralcause.ProviderLimit,
		}},
		"nothing left": {0, at(0, 30), dailylimit.End{At: at(0, 30)}},
	} {
		assert.Equal(t, c.want, last(accountQueue(), c.n, c.from), name)
	}
}

// The messages of a Local-time schedule go no sooner than they are due, and wait for the limit from there.
func TestMessagesGoOnceTheyAreDue(t *testing.T) {
	due := func(hours, n int) dailylimit.Batch { return dailylimit.Batch{From: at(hours, 0), Messages: n} }
	taking := func(n int) time.Duration { return time.Duration(n) * time.Second / 14 }
	for name, c := range map[string]struct {
		until   time.Time
		batches []dailylimit.Batch
		want    dailylimit.End
	}{
		"within their part": {at(20, 0), []dailylimit.Batch{due(20, 1_400), due(0, 1_400)}, dailylimit.End{At: at(20, 0).Add(taking(1_400)), OnDue: true}},
		"more than their part": {at(20, 0), []dailylimit.Batch{due(20, 90_000)}, dailylimit.End{
			At: at(45, 0).Add(taking(45_000)), WaitedFor: deferralcause.ProviderLimit, OnDue: true,
		}},
		"due while the earlier ones wait": {at(20, 0), []dailylimit.Batch{due(0, 46_000), due(20, 1_000)}, dailylimit.End{
			At: at(25, 0).Add(taking(2_000)), WaitedFor: deferralcause.ProviderLimit,
		}},
		"another's due after the end": {at(0, 0), []dailylimit.Batch{due(0, 1_400), due(20, 1_400)}, dailylimit.End{At: at(0, 0).Add(taking(1_400))}},
	} {
		assert.Equal(t, c.want, accountQueue().Last(at(0, 0), c.until, c.batches...), name)
	}
}

func TestTheStricterOfTwoMaximumsDecides(t *testing.T) {
	limit := func(perDay int, sent dailylimit.Sent) dailylimit.Limit {
		return dailylimit.Limit{PerDay: perDay, Sent: sent}
	}
	// The account's maximum is spent until 25:00, and the Workspace's lets 54 go at a time.
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{
		{Limit: limit(60, nil), Cause: deferralcause.SendCap},
		{Limit: limit(100, dailylimit.Sent(nil).Add(100, at(0, 0))), Cause: deferralcause.ProviderLimit},
	}}

	opens, cause := q.Opens(at(1, 0))
	end := last(q, 100, at(1, 0))

	assert.Equal(t, at(25, 0), opens)
	assert.Equal(t, deferralcause.ProviderLimit, cause)
	assert.Equal(t, dailylimit.End{At: at(50, 0), WaitedFor: deferralcause.SendCap}, end)
}

func TestNothingWaitsWhileThereIsRoom(t *testing.T) {
	opens, cause := accountQueue().Opens(at(0, 7))

	assert.Equal(t, at(0, 7), opens)
	assert.Empty(t, cause)
}

// atOnce is messages that may go at once.
func atOnce(messages int) []dailylimit.Batch {
	return []dailylimit.Batch{{Messages: messages}}
}

// A maximum of 1,000 a day, 900 left to send now and 500 planned: three days ahead the 900 are gone,
// two hours ahead they still count, and all 500 wait for them to come back.
func TestAPlannedStartFindsWhatGoesBeforeItSent(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{PerDay: 1_000, Cause: deferralcause.ProviderLimit}}}
	for _, c := range []struct {
		start int
		want  dailylimit.End
	}{
		{72, dailylimit.End{At: at(72, 0)}},
		{2, dailylimit.End{At: at(25, 0), WaitedFor: deferralcause.ProviderLimit}},
	} {
		end := q.PlannedEnd(at(0, 0), at(c.start, 0), dailylimit.Batch{Messages: 900}, dailylimit.Batch{From: at(c.start, 0), Messages: 500})

		assert.Equal(t, c.want, end, "a start in %d hours", c.start)
	}
}

// What waited before the start and is out by then does not hold the planned ones back.
func TestAWaitOverByThePlannedStartIsNotWaitedFor(t *testing.T) {
	q := dailylimit.Queue{PerSecond: new(1), Ceilings: []dailylimit.Ceiling{{PerDay: 9, Cause: deferralcause.SendCap}}}

	end := q.PlannedEnd(at(0, 0), at(25, 0), dailylimit.Batch{Messages: 10}, dailylimit.Batch{From: at(25, 0), Messages: 5})

	assert.Equal(t, dailylimit.End{At: at(25, 0).Add(6 * time.Second)}, end)
}

// The messages elsewhere go from their own moment: ones that come after these have gone leave them alone,
// and ones that come long before them are gone by then.
func TestMessagesElsewhereGoFromTheirOwnMoment(t *testing.T) {
	for _, c := range []struct {
		name             string
		elsewhere, start int
	}{
		{"come after these have gone", 30, 2},
		{"gone long before these come", 1, 72},
	} {
		q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{
			PerDay: 100, Cause: deferralcause.SendCap, Elsewhere: []dailylimit.Batch{{From: at(c.elsewhere, 0), Messages: 90}},
		}}}

		end := q.PlannedEnd(at(0, 0), at(c.start, 0), dailylimit.Batch{From: at(c.start, 0), Messages: 50})

		assert.Equal(t, dailylimit.End{At: at(c.start, 0)}, end, c.name)
	}
}

// The hours with nothing to send are not walked, however far the planned start is.
func TestAPlannedStartYearsAheadIsReached(t *testing.T) {
	q := dailylimit.Queue{PerSecond: new(1_000), Ceilings: []dailylimit.Ceiling{{PerDay: 1_000, Cause: deferralcause.ProviderLimit}}}
	start := at(0, 0).AddDate(3, 0, 0)

	end := q.PlannedEnd(at(0, 0), start, dailylimit.Batch{Messages: 900}, dailylimit.Batch{From: start, Messages: 500})

	assert.Equal(t, dailylimit.End{At: start.Add(500 * time.Millisecond)}, end)
}

// The thousand counted before are gone long before the start, and nothing is planned there.
func TestNothingPlannedWaitsForNothing(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{PerDay: 1_000, Cause: deferralcause.ProviderLimit}}}

	end := q.PlannedEnd(at(0, 0), at(72, 0), dailylimit.Batch{Messages: 1_000}, dailylimit.Batch{From: at(72, 0)})

	assert.Equal(t, dailylimit.End{At: at(72, 0)}, end)
}

// A thousand at one a day are still going 420 days on, more hours than an estimate walks one by one:
// the planned one goes after them.
func TestABacklogLongerThanTheWalkReachesThePlannedStart(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{PerDay: 1, Cause: deferralcause.ProviderLimit}}}
	start := at(420*24, 0)

	end := q.PlannedEnd(at(0, 0), start, dailylimit.Batch{Messages: 1_000}, dailylimit.Batch{From: start, Messages: 1})

	assert.Equal(t, dailylimit.End{At: at(1_000*25, 0), WaitedFor: deferralcause.ProviderLimit}, end)
}

// The messages of other accounts go first under the Send cap they share, and leave the account alone.
func TestMessagesElsewhereGoFirstUnderTheirLimit(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{
		{PerDay: 100, Cause: deferralcause.SendCap, Elsewhere: atOnce(120)},
		{PerDay: 1000, Cause: deferralcause.ProviderLimit},
	}}

	// 90 elsewhere, a day later 30 more and 60 of these, then the last 10.
	assert.Equal(t, dailylimit.End{At: at(50, 0), WaitedFor: deferralcause.SendCap}, last(q, 70, at(0, 0)))
	assert.Equal(t, dailylimit.End{At: at(25, 0), WaitedFor: deferralcause.SendCap}, last(q, 60, at(0, 0)))
}

// What goes elsewhere leaves less of the limit than the rate would let out.
func TestMessagesElsewhereAndTheRateShareTheHour(t *testing.T) {
	// Broadcasts may send 4,000 of 4,444, and 3,600 go in an hour.
	q := dailylimit.Queue{PerSecond: new(1), Ceilings: []dailylimit.Ceiling{
		{PerDay: 4_444, Cause: deferralcause.SendCap, Elsewhere: atOnce(1_000)},
	}}

	end := last(q, 3_001, at(0, 0))

	assert.Equal(t, dailylimit.End{At: at(25, 0).Add(time.Second), WaitedFor: deferralcause.SendCap}, end)
}

func TestOfTwoMaximumsAlikeTheFirstIsNamed(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{
		{PerDay: 9, Cause: deferralcause.SendCap},
		{PerDay: 9, Cause: deferralcause.ProviderLimit},
	}}

	end := last(q, 10, at(0, 0))

	assert.Equal(t, dailylimit.End{At: at(25, 0), WaitedFor: deferralcause.SendCap}, end)
}

func TestUnderIsOneMaximumAlone(t *testing.T) {
	q := dailylimit.Queue{PerSecond: new(1), Ceilings: []dailylimit.Ceiling{
		{PerDay: 9, Cause: deferralcause.SendCap},
		{PerDay: 5, Cause: deferralcause.ProviderLimit},
	}}

	end := last(q.Under(deferralcause.SendCap), 9, at(0, 0))

	assert.Equal(t, dailylimit.End{At: at(0, 0)}, end)
}

// A thousand messages elsewhere at one a day go before these two, over almost three years.
func TestManyMessagesElsewhereAreNotWalked(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{PerDay: 1, Cause: deferralcause.SendCap, Elsewhere: atOnce(1_000)}}}

	end := last(q, 2, noon)

	assert.Equal(t, noon.Unix()+1_001*25*3600, end.At.Unix())
}

// A million messages at one a day end after a million days of 25 hours, and are not walked one by one.
func TestAnEstimateOfManyYearsIsNotWalked(t *testing.T) {
	q := dailylimit.Queue{Ceilings: []dailylimit.Ceiling{{PerDay: 1, Cause: deferralcause.SendCap}}}

	end := last(q, 1_000_001, noon)

	assert.Equal(t, noon.Unix()+1_000_000*25*3600, end.At.Unix())
}

// The estimate is what sending the messages one at a time under the same limits comes to: from now
// (Last), and of a start planned later (PlannedEnd), where the messages elsewhere come at their own
// moments.
func TestTheEstimateIsWhatSendingOneByOneComesTo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Rates and moments on whole seconds, so that a message starts at the turn of every hour.
		q := dailylimit.Queue{PerSecond: new(rapid.IntRange(1, 2).Draw(t, "per second"))}
		from := at(24, 0).Add(time.Duration(rapid.IntRange(0, 3599).Draw(t, "seconds")) * time.Second)
		for _, cause := range []deferralcause.Cause{deferralcause.SendCap, deferralcause.ProviderLimit} {
			var sent dailylimit.Sent
			for hour := range 25 {
				sent = sent.Add(rapid.IntRange(0, 30).Draw(t, "sent"), at(hour, 0))
			}
			others := rapid.IntRange(0, 2).Draw(t, "batches elsewhere")
			elsewhere := make([]dailylimit.Batch, 0, others)
			for range others {
				after := time.Duration(rapid.IntRange(0, 2_000_000).Draw(t, "seconds to elsewhere")) * time.Second
				elsewhere = append(elsewhere, dailylimit.Batch{From: from.Add(after), Messages: rapid.IntRange(1, 500).Draw(t, "elsewhere")})
			}
			q.Ceilings = append(q.Ceilings, dailylimit.Ceiling{
				PerDay: rapid.IntRange(1, 400).Draw(t, "per day"), Sent: sent, Cause: cause, Elsewhere: elsewhere,
			})
		}
		later := rapid.IntRange(0, 2).Draw(t, "later batches")
		batches := make([]dailylimit.Batch, 0, 1+later)
		batches = append(batches, dailylimit.Batch{From: from, Messages: rapid.IntRange(1, 3000).Draw(t, "messages")})
		until := from
		for range later {
			until = until.Add(time.Duration(rapid.IntRange(0, 2_000_000).Draw(t, "seconds later")) * time.Second)
			batches = append(batches, dailylimit.Batch{From: until, Messages: rapid.IntRange(1, 500).Draw(t, "later messages")})
		}
		end := q.Last(from, until, batches...)
		planned := q.PlannedEnd(from, until, batches...)

		wantEnd, _ := oneByOne(estimatedFor(q, from, from), from, until, batches)
		assert.Equal(t, wantEnd, end.At)
		wantPlanned, waits := oneByOne(estimatedFor(q, from, until), from, until, batches)
		assert.Equal(t, wantPlanned, planned.At)
		waited := planned.WaitedFor != ""
		assert.Equal(t, waits, waited, "something is held back from the planned start on")
	})
}

// estimatedFor is q as an estimate from the moment from takes it for a start at start: with that start no
// later than from, the messages elsewhere go at once.
func estimatedFor(q dailylimit.Queue, from, start time.Time) dailylimit.Queue {
	if start.After(from) {
		return q
	}
	q.Ceilings = slices.Clone(q.Ceilings)
	for i, c := range q.Ceilings {
		q.Ceilings[i].Elsewhere = atOnce(lo.SumBy(c.Elsewhere, func(b dailylimit.Batch) int { return b.Messages }))
	}
	return q
}

// oneByOne sends the messages of the batches in order, from the moment from on, each at the first moment
// it has come and every ceiling lets it go. The messages elsewhere under a ceiling take its room as soon
// as they have come and there is some: at their own moment, and at the turn of each hour. It says when
// the last message is out, and whether a ceiling held one back at since or later.
func oneByOne(q dailylimit.Queue, from, since time.Time, batches []dailylimit.Batch) (end time.Time, waits bool) {
	q.Ceilings = slices.Clone(q.Ceilings)
	pending := make([]int, len(q.Ceilings))
	came := make([]map[int]bool, len(q.Ceilings))
	for i := range came {
		came[i] = map[int]bool{}
	}
	// takeElsewhere lets what has come elsewhere by at take the room there is.
	takeElsewhere := func(at time.Time) {
		for i, c := range q.Ceilings {
			for j, b := range c.Elsewhere {
				if !came[i][j] && !b.From.After(at) {
					came[i][j], pending[i] = true, pending[i]+b.Messages
				}
			}
			n := min(pending[i], max(dailylimit.BroadcastPart(c.PerDay)-c.Sent.Counted(at), 0))
			pending[i] -= n
			if n > 0 {
				q.Ceilings[i].Sent = c.Sent.Add(n, at)
			}
		}
	}
	// nextRoom is the next moment the messages elsewhere may take room after at.
	nextRoom := func(at time.Time) time.Time {
		next := at.Truncate(time.Hour).Add(time.Hour)
		for _, c := range q.Ceilings {
			for _, b := range c.Elsewhere {
				if b.From.After(at) && b.From.Before(next) {
					next = b.From
				}
			}
		}
		return next
	}
	now, turn := from, from
	takeElsewhere(from)
	// reach takes the turns up to at.
	reach := func(at time.Time) {
		for next := nextRoom(turn); !next.After(at); next = nextRoom(turn) {
			turn = next
			takeElsewhere(turn)
		}
	}
	for _, batch := range batches {
		now = lo.Latest(now, batch.From)
		for range batch.Messages {
			for {
				reach(now)
				opens, _ := q.Opens(now)
				if opens.Equal(now) {
					break
				}
				next := nextRoom(now)
				waits = waits || next.After(since)
				now = next
			}
			for i, c := range q.Ceilings {
				q.Ceilings[i].Sent = c.Sent.Add(1, now)
			}
			now = now.Add(time.Second / time.Duration(*q.PerSecond))
		}
	}
	return now.UTC(), waits
}
