// Package capturedrevenue selects the Form submit that counts an Order (ADR 0095).
package capturedrevenue

import (
	"sort"
	"time"
)

// LastSubmit chooses the last submit of one Contact and Form in the Attribution
// window strictly before the Order. History is ordered by submit time, then ID.
func LastSubmit[T any](history []T, at func(T) time.Time, placed time.Time, days int) (T, bool) {
	i := sort.Search(len(history), func(i int) bool { return !at(history[i]).Before(placed) })
	if i == 0 || at(history[i-1]).Before(placed.AddDate(0, 0, -days)) {
		var none T
		return none, false
	}
	return history[i-1], true
}
