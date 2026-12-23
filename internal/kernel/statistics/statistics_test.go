package statistics_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/statistics"
)

// Below the minimum the answer is "collecting", yet the estimate and its interval are given.
func TestBelowTheMinimumTheComparisonIsCollecting(t *testing.T) {
	floor := statistics.Minimum{Samples: 100, Successes: 10}
	opts := statistics.Options{Comparisons: 1, Minimum: floor}

	got := statistics.Compare(statistics.Proportion(99, 40), statistics.Proportion(500, 10), opts)
	assert.Equal(t, statistics.Collecting, got.Status, "one arm is short of samples")
	assert.Equal(t, statistics.NoDirection, got.Direction)
	assert.InDelta(t, 10.0/500-40.0/99, got.Difference, 1e-12, "the difference is the variant minus the control")
	assert.Less(t, got.Lower, got.Difference)
	assert.Greater(t, got.Upper, got.Difference)

	got = statistics.Compare(statistics.Proportion(500, 9), statistics.Proportion(500, 200), opts)
	assert.Equal(t, statistics.Collecting, got.Status, "one arm is short of successes")
}

func TestAStrongEffectPastTheMinimumIsSignificantInItsDirection(t *testing.T) {
	opts := statistics.Options{Comparisons: 1, Minimum: statistics.Minimum{Samples: 100, Successes: 10}}

	better := statistics.Compare(statistics.Proportion(1000, 100), statistics.Proportion(1000, 200), opts)
	assert.Equal(t, statistics.Significant, better.Status)
	assert.Equal(t, statistics.Better, better.Direction)
	assert.Greater(t, better.Lower, 0.0)

	worse := statistics.Compare(statistics.Proportion(1000, 200), statistics.Proportion(1000, 100), opts)
	assert.Equal(t, statistics.Significant, worse.Status)
	assert.Equal(t, statistics.Worse, worse.Direction)
	assert.Less(t, worse.Upper, 0.0)
}

func TestNoEffectIsNotSignificant(t *testing.T) {
	opts := statistics.Options{Comparisons: 1, Minimum: statistics.Minimum{Samples: 100, Successes: 10}}
	got := statistics.Compare(statistics.Proportion(1000, 100), statistics.Proportion(1000, 104), opts)
	assert.Equal(t, statistics.NotSignificant, got.Status)
	assert.Equal(t, statistics.NoDirection, got.Direction)
	assert.Less(t, got.Lower, 0.0)
	assert.Greater(t, got.Upper, 0.0)
}

// The expected radii are worked out independently of the code (a script minimising the
// interval's width at 1,000 per arm), for 100/1000 against 130/1000 successes.
func TestTheIntervalIsTightestAtAThousandPerArmAndWidensByBonferroni(t *testing.T) {
	control, variant := statistics.Proportion(1000, 100), statistics.Proportion(1000, 130)

	one := statistics.Compare(control, variant, statistics.Options{Comparisons: 1})
	assert.InDelta(t, 0.043402, (one.Upper-one.Lower)/2, 1e-5)
	assert.InDelta(t, 0.03, one.Difference, 1e-12)

	six := statistics.Compare(control, variant, statistics.Options{Comparisons: 6})
	assert.InDelta(t, 0.052017, (six.Upper-six.Lower)/2, 1e-5, "5% / 6")
}

func TestAnArmOfOneSampleCarriesNoInterval(t *testing.T) {
	got := statistics.Compare(statistics.Proportion(1, 1), statistics.Proportion(500, 100), statistics.Options{Comparisons: 1})
	assert.True(t, math.IsInf(got.Lower, -1))
	assert.True(t, math.IsInf(got.Upper, 1))
	assert.Equal(t, statistics.NotSignificant, got.Status)
}

// A general mean is given its own sample variance; 0.1 and 0.13 with their raw variances give the
// interval worked out independently (a radius of 0.043276).
func TestMeansCarryTheirOwnVariance(t *testing.T) {
	control := statistics.Arm{N: 1000, Successes: 100, Mean: 0.10, Variance: 1000 * 0.10 * 0.90 / 999}
	variant := statistics.Arm{N: 1000, Successes: 130, Mean: 0.13, Variance: 1000 * 0.13 * 0.87 / 999}
	got := statistics.Compare(control, variant, statistics.Options{Comparisons: 1})
	assert.InDelta(t, 0.043276, (got.Upper-got.Lower)/2, 1e-5)
}

// An arm known by the sum of its samples and of their squares has the mean and the sample variance
// of the samples themselves: 0, 0, 2 and 4 sum to 6 and their squares to 20, a mean of 1.5 and a
// variance of 11/3; a lone sample has none.
func TestMomentsGiveTheMeanAndSampleVarianceOfTheirSamples(t *testing.T) {
	got := statistics.Moments(4, 2, 6, 20)

	assert.Equal(t, statistics.Arm{N: 4, Successes: 2, Mean: 1.5, Variance: 11.0 / 3}, got)
	assert.Equal(t, statistics.Arm{N: 1, Mean: 5}, statistics.Moments(1, 0, 5, 25))
}

// run reads the comparison after every sample of a stream and calls visit with each reading.
// Arm sizes follow the weights; the control gets the first weight.
// The comparison is judged only past the minimum the report uses: with fewer samples the arm's
// own sample variance is too rough an estimate of the true one.
func run(rng *rand.Rand, pControl, pVariant float64, controlN, variantN int, visit func(statistics.Comparison) bool) {
	opts := statistics.Options{Comparisons: 1, Minimum: statistics.Minimum{Samples: 100, Successes: 10}}
	var cn, ck, vn, vk int
	for cn < controlN || vn < variantN {
		// Interleave in proportion to the arm sizes, as arrivals do.
		if cn < controlN && (vn >= variantN || rng.IntN(controlN+variantN) < controlN) {
			cn++
			if rng.Float64() < pControl {
				ck++
			}
		} else {
			vn++
			if rng.Float64() < pVariant {
				vk++
			}
		}
		got := statistics.Compare(statistics.Proportion(cn, ck), statistics.Proportion(vn, vk), opts)
		if !visit(got) {
			return
		}
	}
}

// everSignificant is how many of runs no-effect streams were significant at some reading.
func everSignificant(seed uint64, runs int, p float64, controlN, variantN int) int {
	rng := rand.New(rand.NewPCG(1833, seed)) //nolint:gosec // a seeded generator: the simulation must repeat
	ever := 0
	for range runs {
		run(rng, p, p, controlN, variantN, func(c statistics.Comparison) bool {
			if c.Status == statistics.Significant {
				ever++
				return false
			}
			return true
		})
	}
	return ever
}

// coveredThroughout is how many of runs streams had the true effect inside the interval at every
// reading.
func coveredThroughout(seed uint64, runs int, p, effect float64, n int) int {
	rng := rand.New(rand.NewPCG(1833, seed)) //nolint:gosec // a seeded generator: the simulation must repeat
	covered := 0
	for range runs {
		ok := true
		run(rng, p, p+effect, n, n, func(c statistics.Comparison) bool {
			ok = c.Lower <= effect && effect <= c.Upper
			return ok
		})
		if ok {
			covered++
		}
	}
	return covered
}

// Reading after every sample, a no-effect run is wrongly significant at most 5% of the time, the
// property that lets the report be opened whenever someone likes. The base rate is 3%, 600 seeded
// runs a case (a standard error under one point); observed 14 and 18 of 600.
func TestUnderNoEffectReadingAfterEverySampleStaysUnderFivePercent(t *testing.T) {
	const runs = 600
	for name, tc := range map[string]struct{ controlN, variantN int }{
		"50/50": {20000, 20000},
		"90/10": {20000, 2222},
	} {
		t.Run(name, func(t *testing.T) {
			ever := everSignificant(1, runs, 0.03, tc.controlN, tc.variantN)
			t.Logf("%d of %d runs ever significant", ever, runs)
			require.LessOrEqual(t, float64(ever)/runs, 0.05, "%d of %d runs were ever significant", ever, runs)
		})
	}
}

// Under a known effect the interval covers it at every reading, not at one chosen moment.
func TestUnderAKnownEffectTheIntervalCoversItAtEveryReading(t *testing.T) {
	const runs = 300
	covered := coveredThroughout(2, runs, 0.10, 0.03, 5000)
	assert.GreaterOrEqual(t, float64(covered)/runs, 0.95, "%d of %d runs covered the effect throughout", covered, runs)
}
