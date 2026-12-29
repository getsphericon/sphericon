package sendpolicy

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// Retry says whether an Outbound Outcome wants another attempt and after how long. It is
// the one retry policy: a queue adapter turns After into its own wait (a River snooze, an
// Automation run's resume time) and keeps no delay of its own.
type Retry struct {
	// Wanted is true for a Hold and a Deferral, the reversible Outcomes; every other
	// Outcome is final.
	Wanted bool
	// After is how long to wait before asking Outbound send again, from the moment the policy was
	// asked at; zero when not Wanted.
	After time.Duration
}

// HoldBackoff is how long a Hold waits before asking again. A Hold (Workspace suspension,
// an unverified Sending domain, no Integration) is reversible and not the recipient's
// fault, so the caller waits without spending an attempt (ADR 0015).
const HoldBackoff = 15 * time.Minute

// TemplateRetry is how long a source held for its WhatsApp template waits between the one message
// it retries (ADR 0079): Meta's pauses last 3 and 6 hours.
const TemplateRetry = time.Hour

const (
	// deferralFloor is the shortest a per-source Deferral waits, one for want of a place aside: a limit
	// that frees capacity in milliseconds must not turn into a hot retry loop.
	deferralFloor = time.Second
	// NoPlaceFloor is the shortest a Deferral for want of a place waits. With its jitter and the poll of
	// the Broadcasts queue (jobs.Queues, up to 0.55 s) it stays under a second, the longest a Broadcast
	// is to pause before its last sends. A shorter one costs a slow account more tries (ADR 0409).
	NoPlaceFloor = 350 * time.Millisecond
	// deferralCeiling bounds the wait of a Deferral whose cause no setting of ours lifts.
	deferralCeiling = time.Hour
	// deferralJitter is the share of the delay added at random so a wave of deferred jobs
	// does not wake in the same instant.
	deferralJitter = 0.2
	// limitBound is the longest a Deferral caused by the Send cap or the Provider limit waits, jitter
	// included (ADR 0067, ADR 0406): a raised limit is noticed within minutes, with no job rewritten.
	// Its ceiling before jitter leaves room for the jitter under the bound.
	limitBound   = 10 * time.Minute
	limitCeiling = time.Duration(float64(limitBound) / (1 + deferralJitter))
	// releaseJitter is the most added at random to the release moment of a per-recipient Deferral,
	// so the sends a window opening or a place freeing wakes at once do not wake in the same
	// instant, while each still wakes when its moment comes.
	releaseJitter = time.Minute
)

// HoldRetry is the retry of a Hold: HoldBackoff, whatever the source.
func HoldRetry() Retry {
	return Retry{Wanted: true, After: HoldBackoff}
}

// Deferral is what the retry policy reads of a Deferral Outcome.
type Deferral struct {
	// Cause is what spent: the Send cap and the Provider limit have a bound of their own.
	Cause deferralcause.Cause
	// Wait is the wait until capacity returns, for a per-source Deferral.
	Wait time.Duration
	// Until is the release moment of a per-recipient Deferral, zero for a per-source one.
	Until time.Time
	// NoPlace says the send found no place among the calls made at once: a place frees each time
	// a call ends, so no backlog is waited for (ADR 0351).
	NoPlace bool
}

// Retry is the retry policy for the Deferral, asked at now. backlog is how many sends of the same
// source are awake and ahead of this one (each needs a token of its own first; 0 for a source with
// no queue). jitter, in [0, 1), is the random share of the spread the caller draws.
//
// A per-recipient Deferral (Until) waits until its release moment plus up to releaseJitter: the
// moment is the recipient's, so neither the backlog nor a per-source ceiling moves it. A per-source
// Deferral waits the wait until capacity returns scaled by the backlog (none where it ends for
// all at once, together), at least its floor and capped at deferralCeiling, or at a longer wait the provider
// asked for, plus up to deferralJitter of random spread; one caused by the Send cap or the Provider
// limit is capped so that, jitter included, it never waits past limitBound.
func (d Deferral) Retry(backlog int, now time.Time, jitter float64) Retry {
	if !d.Until.IsZero() {
		return Retry{Wanted: true, After: max(d.Until.Sub(now), 0) + time.Duration(float64(releaseJitter)*jitter)}
	}
	// The product saturates at the ceiling instead of overflowing int64: a long wait
	// behind a large backlog would otherwise wrap negative and wake the job after the floor.
	ceiling := d.ceiling()
	if d.together() {
		backlog = 0
	}
	ahead := int64(1 + backlog)
	base := ceiling
	if int64(d.Wait) <= int64(ceiling)/ahead {
		base = min(max(time.Duration(int64(d.Wait)*ahead), d.floor()), ceiling)
	}
	return Retry{Wanted: true, After: base + time.Duration(float64(base)*deferralJitter*jitter)}
}

// together says the wait ends for every send of the source at once: for want of a place, which frees
// each time a call ends, and for a provider that does not answer, whose pause ends for all.
func (d Deferral) together() bool {
	return d.NoPlace || d.Cause == deferralcause.NotAnswering
}

// floor is the shortest a per-source Deferral waits.
func (d Deferral) floor() time.Duration {
	if d.NoPlace {
		return NoPlaceFloor
	}
	return deferralFloor
}

// ceiling is the longest a Deferral of the cause waits.
func (d Deferral) ceiling() time.Duration {
	switch d.Cause {
	case deferralcause.SendCap, deferralcause.ProviderLimit:
		return limitCeiling
	case deferralcause.SlowDown, deferralcause.NotAnswering:
		// A provider that asked for longer refuses a send that comes sooner.
		return max(deferralCeiling, d.Wait)
	case deferralcause.SendingWindow, deferralcause.FrequencyCap:
	}
	return deferralCeiling
}

// Backlog is the largest backlog Retry tells apart: a larger one is retried as this one is, so a
// caller counting the waiters ahead counts no further. Zero when the backlog does not matter (a
// Deferral that names when it ends, ends for all at once or waits for nothing).
func (d Deferral) Backlog() int {
	if !d.Until.IsZero() || d.together() || d.Wait <= 0 {
		return 0
	}
	// wait*(1+backlog) reaches the ceiling at ceiling/wait - 1 waiters; one more is the margin.
	return int(d.ceiling() / d.Wait)
}
