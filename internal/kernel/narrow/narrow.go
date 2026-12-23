// Package narrow converts Go's int and int64 to the int32 the API contracts use for counts and
// page numbers. The conversion saturates at the int32 bounds, so a value too large for the wire
// is capped rather than wrapped into a negative number.
package narrow

import "math"

// Int32 is n as an int32, capped at math.MinInt32 and math.MaxInt32.
func Int32[T ~int | ~int64](n T) int32 {
	return int32(max(min(n, math.MaxInt32), math.MinInt32))
}

// Uint32 is n as a uint32, capped at 0 and math.MaxUint32.
func Uint32[T ~int | ~int64](n T) uint32 {
	return uint32(min(max(int64(n), 0), math.MaxUint32))
}
