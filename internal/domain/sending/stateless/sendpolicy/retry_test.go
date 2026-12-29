package sendpolicy_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// A Deferral takes a jitter in [0, 1), up to a fifth of the delay, so each case states the band
// the retry falls in: the delay itself, and that plus a fifth.

var now = time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)

// jitterGen draws the jitter the caller draws from rand.Float64.
func jitterGen() *rapid.Generator[float64] { return rapid.Float64Range(0, 0.999999) }

func deferral(wait time.Duration, backlog int, jitter float64) sendpolicy.Retry {
	return sendpolicy.Deferral{Cause: deferralcause.SlowDown, Wait: wait}.Retry(backlog, now, jitter)
}

// A Deferral waits its wait (floored at a second) scaled by the recipients still ahead of it, capped at
// an hour, or at a longer wait the provider asked for, plus bounded jitter.
func TestADeferralRetriesAfterTheScaledWait(t *testing.T) {
	for _, c := range []struct {
		name    string
		wait    time.Duration
		backlog int
		base    time.Duration
	}{
		{"floored at a second", 100 * time.Millisecond, 0, time.Second},
		{"each one ahead adds a token's wait", 500 * time.Millisecond, 4, 2500 * time.Millisecond},
		{"14 per second, 99 ahead", 70 * time.Millisecond, 99, 7 * time.Second},
		{"the ones ahead add up to an hour at most", 20 * time.Minute, 5, time.Hour},
		{"a longer wait the provider asked for is kept", 3 * time.Hour, 3, 3 * time.Hour},
		// The product once overflowed int64, wrapped negative and woke the job after the floor.
		{"a long wait behind a huge backlog waits the ceiling", 48 * time.Hour, 52_916, 48 * time.Hour},
	} {
		low := deferral(c.wait, c.backlog, 0)
		high := deferral(c.wait, c.backlog, 0.999999)

		assert.True(t, low.Wanted, c.name)
		assert.Equal(t, c.base, low.After, c.name)
		assert.Greater(t, high.After, c.base, c.name)
		assert.LessOrEqual(t, high.After, c.base+c.base/5, c.name)
	}
}

// For every wait and backlog the retry agrees with the model: the wait scaled by the
// recipients ahead, clamped to [1s, 1h] or to the wait when that is longer, plus at most a fifth of that. So it never wakes
// sooner than the floor, never later than the ceiling plus jitter, and a longer backlog
// never makes it wake sooner.
func TestADeferralDelayAgreesWithTheModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wait := time.Duration(rapid.Int64Range(0, int64(48*time.Hour)).Draw(t, "wait"))
		backlog := rapid.IntRange(0, 100_000).Draw(t, "backlog")

		retry := deferral(wait, backlog, jitterGen().Draw(t, "jitter"))

		base := min(max(float64(wait)*float64(1+backlog), float64(time.Second)), float64(max(wait, time.Hour)))
		assert.GreaterOrEqual(t, float64(retry.After), base-1)
		assert.LessOrEqual(t, float64(retry.After), base*1.2+1)
	})
}

// A Deferral caused by the Send cap or the Provider limit asks again within the bound, jitter included,
// whatever the wait and the backlog ahead: a raised limit is noticed within minutes. It
// still never wakes sooner than the floor, and a longer backlog never makes it wake sooner.
func TestADeferralOfALimitAlwaysRetriesWithinTheBound(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wait := time.Duration(rapid.Int64Range(0, int64(48*time.Hour)).Draw(t, "wait"))
		backlog := rapid.IntRange(0, 100_000).Draw(t, "backlog")
		cause := rapid.SampledFrom([]deferralcause.Cause{deferralcause.SendCap, deferralcause.ProviderLimit}).Draw(t, "cause")

		retry := sendpolicy.Deferral{Cause: cause, Wait: wait}.Retry(backlog, now, jitterGen().Draw(t, "jitter"))

		assert.True(t, retry.Wanted)
		assert.GreaterOrEqual(t, retry.After, time.Second)
		assert.LessOrEqual(t, retry.After, 10*time.Minute)
		base := min(max(float64(wait)*float64(1+backlog), float64(time.Second)), float64(10*time.Minute)/1.2)
		assert.GreaterOrEqual(t, float64(retry.After), base-1)
	})
}

// A per-recipient Deferral (a Frequency cap, a Sending window) wakes at its release moment plus at
// most a minute of jitter, however far off the moment is and whatever the backlog: neither the
// backlog nor a per-source ceiling moves it. A moment already past is due now.
func TestAPerRecipientDeferralRetriesAtItsReleaseMoment(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ahead := time.Duration(rapid.Int64Range(-int64(time.Hour), int64(7*24*time.Hour)).Draw(t, "ahead"))
		backlog := rapid.IntRange(0, 100_000).Draw(t, "backlog")
		cause := rapid.SampledFrom([]deferralcause.Cause{deferralcause.FrequencyCap, deferralcause.SendingWindow}).Draw(t, "cause")
		until := now.Add(ahead)

		retry := sendpolicy.Deferral{Cause: cause, Until: until}.Retry(backlog, now, jitterGen().Draw(t, "jitter"))

		due := lo.Latest(until, now)
		assert.True(t, retry.Wanted)
		wake := now.Add(retry.After)
		assert.False(t, wake.Before(due), "never before the release moment, nor before now")
		assert.Less(t, wake.Sub(due), time.Minute, "within a minute of it")
	})
}

// A 23-hour wait for a place under the Frequency cap is not cut to the hour a per-source Deferral is
// capped at.
func TestAPerRecipientDeferralIsNotCappedByThePerSourceCeiling(t *testing.T) {
	retry := sendpolicy.Deferral{Cause: deferralcause.FrequencyCap, Until: now.Add(23 * time.Hour)}.Retry(0, now, 0.5)

	assert.GreaterOrEqual(t, retry.After, 23*time.Hour)
	assert.Less(t, retry.After, 23*time.Hour+time.Minute)
}

// A place among the calls made at once frees each time a call ends, so a send that found none comes back
// well within a second, spread over a fifth, and the backlog is not waited for (ADR 0409).
func TestADeferralForWantOfAPlaceComesBackSoonWhateverTheBacklog(t *testing.T) {
	d := sendpolicy.Deferral{Cause: deferralcause.SlowDown, Wait: 10 * time.Millisecond, NoPlace: true}

	first := d.Retry(500, now, 0)
	last := d.Retry(500, now, 0.999999)

	assert.Equal(t, 350*time.Millisecond, first.After)
	assert.Greater(t, last.After, 419*time.Millisecond)
	assert.LessOrEqual(t, last.After, 420*time.Millisecond)
	assert.Zero(t, d.Backlog())
}

// Only want of a place has the shorter floor: whatever else a source waits for, it waits a second at least.
func TestADeferralNotForWantOfAPlaceWaitsASecondAtLeast(t *testing.T) {
	for _, cause := range []deferralcause.Cause{
		deferralcause.SendCap, deferralcause.ProviderLimit, deferralcause.SlowDown, deferralcause.NotAnswering,
	} {
		retry := sendpolicy.Deferral{Cause: cause, Wait: 10 * time.Millisecond}.Retry(0, now, 0)

		assert.Equal(t, time.Second, retry.After, cause)
	}
}

// A Hold waits the backoff, whatever the source.
func TestAHoldRetriesAfterTheBackoff(t *testing.T) {
	retry := sendpolicy.HoldRetry()

	assert.True(t, retry.Wanted)
	assert.Equal(t, 15*time.Minute, retry.After)
}

// Backlog is the count past which the retry no longer differs: a longer backlog is retried as it is.
func TestARetryIsTheSameBeyondTheBacklogItTellsApart(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wait := time.Duration(rapid.Int64Range(1, int64(48*time.Hour)).Draw(t, "wait"))
		cause := rapid.SampledFrom([]deferralcause.Cause{deferralcause.SendCap, deferralcause.ProviderLimit}).Draw(t, "cause")
		more := rapid.IntRange(0, 100_000).Draw(t, "more")
		d := sendpolicy.Deferral{Cause: cause, Wait: wait}

		bound := d.Backlog()

		assert.Equal(t, d.Retry(bound, now, 0), d.Retry(bound+more, now, 0))
	})
}

// Three waiters of a quarter of an hour fill the hour a Deferral waits at most, so the fourth is
// already past what the retry tells apart, and a caller counts no further.
func TestABacklogIsCountedNoFurtherThanTheCeiling(t *testing.T) {
	assert.Equal(t, 4, sendpolicy.Deferral{Wait: 15 * time.Minute}.Backlog())
	assert.Zero(t, sendpolicy.Deferral{Wait: 2 * time.Hour}.Backlog())
}

func TestADeferralThatNamesItsEndOrWaitsForNothingHasNoBacklog(t *testing.T) {
	assert.Zero(t, sendpolicy.Deferral{Until: now.Add(time.Hour), Wait: time.Hour}.Backlog())
	assert.Zero(t, sendpolicy.Deferral{}.Backlog())
}
