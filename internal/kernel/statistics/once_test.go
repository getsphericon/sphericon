package statistics_test

import (
	"math/rand/v2"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/statistics"
)

// clicks is the arm of n messages of which k were clicked, with its own sample variance.
func clicks(n, k int) statistics.Arm {
	return statistics.Moments(n, k, float64(k), float64(k))
}

// The z of 100 against 130 clicks of 1,000 is 2.10, of 100 against 127 it is 1.89.
func TestASingleReadIsSignificantAbove196StandardErrors(t *testing.T) {
	leader, significant := statistics.ReadOnce([]statistics.Arm{clicks(1000, 100), clicks(1000, 130)})
	assert.Equal(t, 1, leader)
	assert.True(t, significant)

	leader, significant = statistics.ReadOnce([]statistics.Arm{clicks(1000, 127), clicks(1000, 100)})
	assert.Zero(t, leader)
	assert.False(t, significant)
}

// The leader is compared with the runner-up and no other: well ahead of the last and close to the
// second is not significant.
func TestASingleReadComparesTheLeaderWithTheRunnerUp(t *testing.T) {
	leader, significant := statistics.ReadOnce([]statistics.Arm{clicks(1000, 20), clicks(1000, 130), clicks(1000, 127)})
	assert.Equal(t, 1, leader)
	assert.False(t, significant)
}

func TestAnExactTieGoesToTheFirstArm(t *testing.T) {
	leader, significant := statistics.ReadOnce([]statistics.Arm{clicks(100, 1), clicks(300, 3), clicks(100, 1)})
	assert.Zero(t, leader)
	assert.False(t, significant)
}

// An arm of fewer than two samples has no sample variance, and arms that do not vary give no
// standard error: neither is called significant.
func TestASingleReadWithoutAStandardErrorIsNotSignificant(t *testing.T) {
	for _, arms := range [][]statistics.Arm{
		{clicks(1, 1), clicks(500, 100)},
		{clicks(500, 500), clicks(500, 0)},
		{clicks(0, 0), clicks(0, 0)},
	} {
		_, significant := statistics.ReadOnce(arms)
		assert.False(t, significant, "%v", arms)
	}
}

// Equal Variants name a false Winner in about 5% of runs or fewer, with 2 and with 8 of them.
func TestEqualVariantsNameAFalseWinnerInAboutFivePercentOfRuns(t *testing.T) {
	const (
		runs     = 4000
		messages = 500
		rate     = 0.1
	)
	for _, variants := range []int{2, 8} {
		random := rand.New(rand.NewPCG(1599, uint64(variants))) //nolint:gosec // a seeded generator: the simulation must repeat
		arms := make([]statistics.Arm, variants)
		named := 0
		for range runs {
			for i := range arms {
				arms[i] = clicks(messages, sampled(random, messages, rate))
			}
			_, significant := statistics.ReadOnce(arms)
			named += count(significant)
		}
		assert.LessOrEqual(t, float64(named)/runs, 0.06, "%d variants", variants)
	}
}

// sampled is how many of n messages are clicked when each is with the probability rate.
func sampled(random *rand.Rand, n int, rate float64) int {
	k := 0
	for range n {
		if random.Float64() < rate {
			k++
		}
	}
	return k
}

// count is 1 for true and 0 for false.
func count(b bool) int {
	if b {
		return 1
	}
	return 0
}

// The expected sizes are the textbook two-proportion ones (two-sided alpha 0.05, power 0.8), worked
// out independently of the code: a 20% lift on 5% needs 8,158 messages per arm, on 10% 3,841.
func TestTheSampleSizeOfALiftOnARate(t *testing.T) {
	assert.Equal(t, 8158, statistics.SampleSize(0.05, 0.2))
	assert.Equal(t, 3841, statistics.SampleSize(0.1, 0.2))
	assert.Zero(t, statistics.SampleSize(0, 0.2), "no rate to lift")
	assert.Zero(t, statistics.SampleSize(0.9, 0.2), "a lift past every message")
}

// anyArms draws the arms of a Split test, each with its messages and the clicked ones of them.
func anyArms(t *rapid.T) []statistics.Arm {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) statistics.Arm {
		n := rapid.IntRange(0, 10_000).Draw(t, "messages")
		return clicks(n, rapid.IntRange(0, n).Draw(t, "clicked"))
	}), 2, 8).Draw(t, "arms")
}

// The leader has the highest mean, and is the first arm that has it.
func TestTheLeaderIsTheFirstArmOfTheHighestMean(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		arms := anyArms(t)

		leader, _ := statistics.ReadOnce(arms)

		means := lo.Map(arms, func(a statistics.Arm, _ int) float64 { return a.Mean })
		assert.Equal(t, lo.IndexOf(means, lo.Max(means)), leader)
	})
}

// An arm behind every other changes nothing: only the runner-up is compared.
func TestAnArmBehindTheOthersChangesNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		arms := anyArms(t)
		behind := statistics.Arm{N: 1000, Mean: -1, Variance: 1}

		leader, significant := statistics.ReadOnce(arms)
		withLeader, withSignificant := statistics.ReadOnce(append(arms, behind))

		assert.Equal(t, leader, withLeader)
		assert.Equal(t, significant, withSignificant)
	})
}

// Whatever the rate, a larger lift is found with no more messages, and no lift needs fewer than one.
func TestALargerLiftNeedsNoMoreMessages(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rate := rapid.Float64Range(0.001, 0.5).Draw(t, "rate")
		small := rapid.Float64Range(0.01, 0.9).Draw(t, "lift")
		large := rapid.Float64Range(small, 0.9).Draw(t, "larger lift")

		needed, neededLarge := statistics.SampleSize(rate, small), statistics.SampleSize(rate, large)

		assert.GreaterOrEqual(t, needed, neededLarge)
		assert.Positive(t, neededLarge)
	})
}
