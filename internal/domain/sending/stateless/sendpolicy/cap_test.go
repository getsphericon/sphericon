package sendpolicy_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

func TestABroadcastOverItsCapIsSkipped(t *testing.T) {
	standing := sendpolicy.Standing{Period: 24 * time.Hour, Release: now.Add(time.Hour)}

	out, err := sendpolicy.OverCap(messagekind.Broadcast, []sendpolicy.Standing{standing}, time.Time{}, now)

	require.NoError(t, err)
	assert.Equal(t, sendpolicy.CapOutcome{Skip: skipreason.FrequencyCap}, out)
}

func TestAnAutomationSendWaitsUntilAPlaceFrees(t *testing.T) {
	release := now.Add(time.Hour)

	out, err := sendpolicy.OverCap(messagekind.Automation, []sendpolicy.Standing{{Period: 24 * time.Hour, Release: release}}, time.Time{}, now)

	require.NoError(t, err)
	assert.Equal(t, sendpolicy.CapOutcome{Until: release}, out)
}

// One period from when its wait began is the most an Automation send waits: then it is Skipped.
func TestAnAutomationSendWhoseWaitReachedItsBoundIsSkipped(t *testing.T) {
	since := now.Add(-24 * time.Hour)

	out, err := sendpolicy.OverCap(messagekind.Automation, []sendpolicy.Standing{{Period: 24 * time.Hour, Release: now.Add(time.Hour)}}, since, now)

	require.NoError(t, err)
	assert.Equal(t, sendpolicy.CapOutcome{Skip: skipreason.FrequencyCap}, out)
}

func TestAKindThatNeverCountsIsNeverOverACap(t *testing.T) {
	for _, kind := range []messagekind.Kind{messagekind.Transactional, messagekind.Confirmation, messagekind.Preference} {
		_, err := sendpolicy.OverCap(kind, nil, time.Time{}, now)

		require.ErrorContains(t, err, "is never over a Frequency cap", kind)
	}
}

// drawStanding is a Destination's standing: a period and, for most, a release moment.
func drawStanding(t *rapid.T) sendpolicy.Standing {
	st := sendpolicy.Standing{Period: time.Duration(rapid.Int64Range(1, int64(30*24*time.Hour)).Draw(t, "period"))}
	released := rapid.Bool().Draw(t, "released")
	offset := time.Duration(rapid.Int64Range(-int64(time.Hour), int64(60*24*time.Hour)).Draw(t, "release"))
	return withRelease(st, released, now.Add(offset))
}

func withRelease(st sendpolicy.Standing, released bool, at time.Time) sendpolicy.Standing {
	if released {
		st.Release = at
	}
	return st
}

// momentOf is the model: a standing's release moment, or the bound one period after the wait began
// when no release comes sooner.
func momentOf(st sendpolicy.Standing, begun time.Time) time.Time {
	bound := begun.Add(st.Period)
	if st.Release.IsZero() || !st.Release.Before(bound) {
		return bound
	}
	return st.Release
}

// A place frees at the earliest of the Destinations' moments, each no later than one period after the
// wait began.
func TestAPlaceFreesAtTheEarliestMomentWithinOnePeriodOfTheWaitsStart(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		standings := rapid.SliceOfN(rapid.Custom(drawStanding), 1, 5).Draw(t, "standings")
		ago := time.Duration(rapid.Int64Range(0, int64(48*time.Hour)).Draw(t, "ago"))

		until := sendpolicy.PlaceFrees(standings, now.Add(-ago), now)
		unwaited := sendpolicy.PlaceFrees(standings, time.Time{}, now)

		moments := lo.Map(standings, func(st sendpolicy.Standing, _ int) time.Time { return momentOf(st, now.Add(-ago)) })
		assert.Equal(t, lo.MinBy(moments, time.Time.Before), until)
		begunNow := lo.Map(standings, func(st sendpolicy.Standing, _ int) time.Time { return momentOf(st, now) })
		assert.Equal(t, lo.MinBy(begunNow, time.Time.Before), unwaited, "a wait with no start begins at now")
	})
}

// A cap is never exceeded: whatever the standings, a Broadcast over its cap is Skipped, never sent
// or deferred, and an Automation send is either Skipped or deferred to a moment after now and
// no later than one period of any of the caps after its wait began.
func TestAnOverCapSendIsNeverLetThroughNorWaitsPastTheBound(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		standings := rapid.SliceOfN(rapid.Custom(drawStanding), 1, 5).Draw(t, "standings")
		ago := time.Duration(rapid.Int64Range(0, int64(48*time.Hour)).Draw(t, "ago"))
		since := now.Add(-ago)

		broadcast, err := sendpolicy.OverCap(messagekind.Broadcast, standings, since, now)
		require.NoError(t, err)
		assert.Equal(t, sendpolicy.CapOutcome{Skip: skipreason.FrequencyCap}, broadcast)

		automation, err := sendpolicy.OverCap(messagekind.Automation, standings, since, now)
		require.NoError(t, err)
		waits := !automation.Until.IsZero()
		assert.Equal(t, waits, automation.Skip == "", "an Automation send either waits or is Skipped")
		assert.True(t, !waits || automation.Until.After(now))
		for _, st := range standings {
			assert.True(t, !waits || !automation.Until.After(since.Add(st.Period)), "never past one period of a cap")
		}
	})
}
