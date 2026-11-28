package orders_test

import (
	"math"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
)

// sampleOf is the Sample of values, summed by hand.
func sampleOf(values ...float64) orders.Sample {
	return orders.Sample{N: len(values), Sum: lo.Sum(values), Squares: lo.SumBy(values, func(v float64) float64 { return v * v })}
}

// A worked example: the Control group's values 0, 0, 10, 30 (mean 10, variance 200) against the
// rest's 10, 20, 30, 40 (mean 25, variance 500/3). The difference is 15, its standard error
// √(200/4 + 500/12) = 9.5743, and the 95% interval 15 ± 1.95996 × 9.5743.
func TestCompareWorkedExample(t *testing.T) {
	got := orders.Compare(sampleOf(0, 0, 10, 30), sampleOf(10, 20, 30, 40))

	assert.InDelta(t, 10, got.ControlGroup, 1e-9)
	assert.InDelta(t, 25, got.Rest, 1e-9)
	assert.InDelta(t, 15, got.Difference, 1e-9)
	require.NotNil(t, got.Lower)
	require.NotNil(t, got.Upper)
	assert.InDelta(t, -3.765, *got.Lower, 1e-3)
	assert.InDelta(t, 33.765, *got.Upper, 1e-3)
}

// The difference is the rest's mean minus the Control group's, and the interval, when there is one,
// is centred on it.
func TestCompareCentresTheIntervalOnTheDifference(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		value := rapid.Float64Range(-1e6, 1e6)
		control := rapid.SliceOfN(value, 2, 50).Draw(t, "control")
		rest := rapid.SliceOfN(value, 2, 50).Draw(t, "rest")

		got := orders.Compare(sampleOf(control...), sampleOf(rest...))

		want := lo.Mean(rest) - lo.Mean(control)
		assert.InDelta(t, want, got.Difference, 1e-6*math.Max(1, math.Abs(want)))
		require.NotNil(t, got.Lower)
		require.NotNil(t, got.Upper)
		assert.LessOrEqual(t, *got.Lower, got.Difference+1e-6)
		assert.GreaterOrEqual(t, *got.Upper, got.Difference-1e-6)
		assert.InDelta(t, got.Difference-*got.Lower, *got.Upper-got.Difference, 1e-6*math.Max(1, *got.Upper-*got.Lower))
	})
}

// A group of fewer than two Contacts has no variance to estimate, so there is no interval; an empty
// group's mean is zero.
func TestCompareGivesNoIntervalUnderTwoContacts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		small := rapid.SliceOfN(rapid.Float64Range(0, 1000), 0, 1).Draw(t, "small")
		other := rapid.SliceOfN(rapid.Float64Range(0, 1000), 0, 20).Draw(t, "other")

		got := orders.Compare(sampleOf(small...), sampleOf(other...))
		swapped := orders.Compare(sampleOf(other...), sampleOf(small...))

		assert.Nil(t, got.Lower)
		assert.Nil(t, got.Upper)
		assert.Nil(t, swapped.Lower)
		assert.Nil(t, swapped.Upper)
		assert.False(t, math.IsNaN(got.Difference))
	})
}
