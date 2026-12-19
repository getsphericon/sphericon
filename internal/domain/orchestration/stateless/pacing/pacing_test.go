package pacing_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/pacing"
)

var start = time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)

// Whatever the rate (some, like 3 and 7, do not divide a second, so the step is rounded), the start and
// the number of sends, sends that may all go at once are put exactly one step apart.
func TestSpreadPutsEverySendOneStepApartFromTheStart(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 500).Draw(rt, "n")
		perSecond := rapid.SampledFrom([]int{1, 2, 3, 6, 7, 13, 40, 99, 250, 999, 1000}).Draw(rt, "perSecond")
		later := time.Duration(rapid.Int64Range(0, int64(24*time.Hour/time.Microsecond)).Draw(rt, "later")) * time.Microsecond
		step := time.Second / time.Duration(perSecond)
		from := start.Add(later)

		times := pacing.Spread(lo.Times(n, func(int) time.Time { return from }), step, lo.Times(n, func(int) int { return 1 }))

		require.Equal(t, lo.Times(n, func(i int) time.Time { return from.Add(time.Duration(i) * step) }), times)
	})
}

// A send never goes before its earliest moment and never within the calls of the send before it.
func TestSpreadKeepsEachSendAfterItsEarliestAndAfterTheCallsBeforeIt(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 50).Draw(rt, "n")
		step := time.Duration(rapid.Int64Range(1, int64(time.Second)).Draw(rt, "step"))
		earliest := rapid.SliceOfN(rapid.Custom(func(rt *rapid.T) time.Time {
			return start.Add(time.Duration(rapid.Int64Range(0, int64(time.Hour)).Draw(rt, "offset")))
		}), n, n).Draw(rt, "earliest")
		calls := rapid.SliceOfN(rapid.IntRange(1, 5), n, n).Draw(rt, "calls")

		times := pacing.Spread(earliest, step, calls)

		notBeforeEarliest := lo.Map(times, func(at time.Time, i int) bool { return !at.Before(earliest[i]) })
		afterTheCallsBefore := lo.Map(times[1:], func(at time.Time, i int) bool {
			return !at.Before(times[i].Add(time.Duration(calls[i]) * step))
		})
		require.NotContains(rt, notBeforeEarliest, false, "a send goes before its earliest moment")
		require.NotContains(rt, afterTheCallsBefore, false, "a send goes within the calls of the one before")
	})
}
