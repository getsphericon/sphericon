package statistics

import (
	"cmp"
	"math"
	"slices"
)

// onceZ is the two-sided 95% point of the standard normal distribution.
const onceZ = 1.96

// ReadOnce is the comparison of a Split test (ADR 0152), which is read once, at its end, and so
// takes the fixed-horizon test and not Compare's always-valid one. It answers the leader, the arm
// with the highest mean (the first of equal ones), and whether the leader's difference from the
// runner-up, and from no other arm, is above onceZ standard errors of it, each arm's own sample
// variance over its own size. There is no correction for the number of arms: against the runner-up,
// more arms only make a false leader rarer. An arm of fewer than two samples has no variance, and two
// arms that do not vary give no standard error: neither is significant.
//
// arms has at least two entries.
func ReadOnce(arms []Arm) (leader int, significant bool) {
	order := make([]int, len(arms))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(arms[b].Mean, arms[a].Mean) })
	first, second := arms[order[0]], arms[order[1]]
	if first.N < 2 || second.N < 2 {
		return order[0], false
	}
	v := first.Variance/float64(first.N) + second.Variance/float64(second.N)
	return order[0], v > 0 && (first.Mean-second.Mean)/math.Sqrt(v) > onceZ
}

// The two-sided 95% point and the one-sided 80% point of the standard normal distribution: a sample
// size is for alpha 0.05 and power 0.8.
const (
	sizeZAlpha = 1.959963985
	sizeZPower = 0.841621234
)

// SampleSize is how many samples each of two arms needs for a ReadOnce of them to find a relative
// lift on rate, four times out of five (the usual size for two proportions). It is zero where there
// is no lift to find: a rate of zero, or one the lift takes to 1 or past it.
func SampleSize(rate, lift float64) int {
	lifted := rate * (1 + lift)
	if rate <= 0 || lifted >= 1 || lifted <= rate {
		return 0
	}
	pooled := (rate + lifted) / 2
	n := sizeZAlpha*math.Sqrt(2*pooled*(1-pooled)) + sizeZPower*math.Sqrt(rate*(1-rate)+lifted*(1-lifted))
	return int(math.Ceil(n * n / ((lifted - rate) * (lifted - rate))))
}
