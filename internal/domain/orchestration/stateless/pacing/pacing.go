// Package pacing is the timeline of a Broadcast's sends (ADR 0312): each send's time from the
// earliest moment it may go and the calls to the provider it makes.
package pacing

import "time"

// Spread is each send's time: a send starts at its earliest moment, or as many steps after the send
// before it as that one's calls to the provider make, whichever is later, a step being one call's
// share of the limit. One timeline, so the Provider limit holds across the earliest moments.
func Spread(earliest []time.Time, step time.Duration, calls []int) []time.Time {
	times := make([]time.Time, len(calls))
	var next time.Time
	for i, n := range calls {
		times[i] = earliest[i]
		if next.After(times[i]) {
			times[i] = next
		}
		next = times[i].Add(time.Duration(n) * step)
	}
	return times
}
