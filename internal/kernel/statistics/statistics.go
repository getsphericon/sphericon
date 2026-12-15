// Package statistics compares two means with an interval that stays valid however often it is
// read (ADR 0192). A proportion is the mean of 0s and 1s.
//
// The interval is the normal-mixture confidence sequence, the mixture sequential probability ratio
// test of Johari et al. in its interval form, on the difference of the two means. Its variance is
// unpooled, each arm's own sample variance over its own size, so arms of unequal size are handled.
// It is closed form (square roots and logarithms), with no dependency.
package statistics

import "math"

// Level is the share of runs allowed to be wrongly significant, divided over the comparisons read.
const Level = 0.05

// mixingRatio is the mixture's variance over the variance of the difference at 1,000 samples per
// arm: the ratio c that minimises 2(1+c)/c * ln(sqrt(1+c)/Level), so that the interval is
// tightest at 1,000 per arm. The minimum solves a transcendental equation with no closed form, so
// it is a constant, found numerically for the Level.
const mixingRatio = 8.211968379

// tightestAt is the samples per arm at which the interval is tightest.
const tightestAt = 1000

// Status is what a comparison says.
type Status string

const (
	// Collecting: an arm is below the minimum, so no judgement is made. The estimate and its
	// interval are still given.
	Collecting Status = "collecting"
	// Significant: the interval excludes zero.
	Significant Status = "significant"
	// NotSignificant: the interval contains zero.
	NotSignificant Status = "not_significant"
)

// Direction is the sign of a significant difference.
type Direction string

const (
	// NoDirection is the direction of a comparison that is not significant.
	NoDirection Direction = ""
	// Better: the variant's mean is above the control's.
	Better Direction = "better"
	// Worse: the variant's mean is below the control's.
	Worse Direction = "worse"
)

// Arm is one side of a comparison: its samples and their mean and sample variance.
type Arm struct {
	// N is the number of samples.
	N int
	// Successes is the number of samples that count towards the minimum (conversions, clicks,
	// credited Orders).
	Successes int
	Mean      float64
	// Variance is the sample variance (n-1 in the denominator).
	Variance float64
}

// Proportion is the arm of n samples of which successes are 1 and the rest 0.
//
// Its variance comes from the smoothed rate (successes+1)/(n+2), not the raw one. The interval
// treats the variance as known, and a raw estimate collapses to zero in a small arm with few
// successes, so that arm looked precise and a chance difference was called significant (a 90/10
// simulation was wrong in 7% of runs). Smoothing keeps the variance off zero while the arm is
// small and vanishes as it grows. The mean stays the raw rate.
func Proportion(n, successes int) Arm {
	if n <= 0 {
		return Arm{}
	}
	var variance float64
	if n > 1 {
		smoothed := float64(successes+1) / float64(n+2)
		variance = float64(n) * smoothed * (1 - smoothed) / float64(n-1)
	}
	return Arm{N: n, Successes: successes, Mean: float64(successes) / float64(n), Variance: variance}
}

// Sample is the arm of n samples with the given mean and sample variance, of which successes count
// towards the minimum.
func Sample(n, successes int, mean, variance float64) Arm {
	return Arm{N: n, Successes: successes, Mean: mean, Variance: variance}
}

// Moments is the arm of n samples known by their sum and the sum of their squares, of which
// successes count towards the minimum: the mean and the sample variance follow from the two sums,
// so a caller that cannot hold every sample (a message's revenue, zero for most) still gives an
// arm. A variance the rounding of the sums took below zero is zero.
func Moments(n, successes int, sum, sumSquares float64) Arm {
	if n <= 0 {
		return Arm{}
	}
	mean := sum / float64(n)
	var variance float64
	if n > 1 {
		variance = max(0, (sumSquares-float64(n)*mean*mean)/float64(n-1))
	}
	return Arm{N: n, Successes: successes, Mean: mean, Variance: variance}
}

// Minimum is what each arm needs before a comparison is judged. The zero value asks for nothing.
type Minimum struct {
	Samples   int
	Successes int
}

// Options sets the level and the minimum of a comparison.
type Options struct {
	// Comparisons is how many comparisons the Level is divided over (Bonferroni). Below 1 it is 1.
	Comparisons int
	Minimum     Minimum
}

// Comparison is the variant against the control.
type Comparison struct {
	// Difference is the variant's mean minus the control's.
	Difference float64
	// Lower and Upper bound the true difference. They are -Inf and +Inf while the interval has no
	// width to give: an arm of fewer than two samples, or two arms with no variance at all.
	Lower, Upper float64
	Status       Status
	Direction    Direction
}

// Compare compares the variant with the control. The result holds however often it is read.
func Compare(control, variant Arm, opts Options) Comparison {
	got := Comparison{
		Difference: variant.Mean - control.Mean,
		Lower:      math.Inf(-1),
		Upper:      math.Inf(1),
		Status:     NotSignificant,
	}
	if r, ok := radius(control, variant, Level/float64(max(opts.Comparisons, 1))); ok {
		got.Lower, got.Upper = got.Difference-r, got.Difference+r
	}
	switch {
	case below(control, opts.Minimum) || below(variant, opts.Minimum):
		got.Status = Collecting
	case got.Lower > 0:
		got.Status, got.Direction = Significant, Better
	case got.Upper < 0:
		got.Status, got.Direction = Significant, Worse
	}
	return got
}

func below(a Arm, m Minimum) bool { return a.N < m.Samples || a.Successes < m.Successes }

// radius is the half-width of the interval at level alpha, from the mixture's likelihood ratio
// against zero reaching 1/alpha. With V the variance of the difference and tau2 the mixture's:
//
//	|d| >= sqrt(2 V (V+tau2) / tau2 * ln(sqrt((V+tau2)/V) / alpha))
//
// tau2 is mixingRatio times the variance the difference would have at 1,000 samples per arm.
func radius(control, variant Arm, alpha float64) (float64, bool) {
	if control.N < 2 || variant.N < 2 {
		return 0, false
	}
	v := control.Variance/float64(control.N) + variant.Variance/float64(variant.N)
	tau2 := mixingRatio * (control.Variance + variant.Variance) / tightestAt
	if v <= 0 || tau2 <= 0 {
		return 0, false
	}
	return math.Sqrt(2 * v * (v + tau2) / tau2 * math.Log(math.Sqrt((v+tau2)/v)/alpha)), true
}
