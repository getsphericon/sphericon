// Package manyvariants decides when a Split test has more Variants than its audience is worth (ADR
// 0152): each Variant's test group is then small.
package manyvariants

// SmallAudience is the size under which a Split test of more than two Variants is warned of. The
// warning carries it, so no text states a number of its own.
const SmallAudience = 100_000

// Warned says whether a Split test of variants Variants to recipients Recipients is warned of.
func Warned(variants, recipients int) bool { return variants > 2 && recipients < SmallAudience }
