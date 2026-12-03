// Package ratio is the share a report states as a rate: one count over another, such as a
// Broadcast's open rate or the Overview's Engagement rates (GLOSSARY "Engagement rates").
package ratio

// Of is num/denom as a float32, in [0,1] when num counts a part of denom; a zero denominator
// yields 0, not Inf.
func Of(num, denom int) float32 {
	if denom <= 0 {
		return 0
	}
	return float32(num) / float32(denom)
}
