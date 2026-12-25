// Package askedparameters keeps the sets of parameters a topic subscription was asked for since the
// last change its service confirmed, which an adapter is told so that it can remove what an earlier
// call registered (ADR 0385).
package askedparameters

import (
	"maps"
	"slices"
)

// With is asked with parameters, listed once. While the list does not fit a request, sets are dropped,
// the oldest first, after the first one: that one was last confirmed, so a service most likely holds
// it. The newest is never dropped: of two that do not fit, the older goes.
func With(asked []map[string]string, parameters map[string]string, fits func([]map[string]string) bool) []map[string]string {
	result := slices.Clone(asked)
	if !slices.ContainsFunc(result, func(set map[string]string) bool { return maps.Equal(set, parameters) }) {
		result = append(result, parameters)
	}
	for len(result) > 1 && !fits(result) {
		oldest := min(1, len(result)-2)
		result = slices.Delete(result, oldest, oldest+1)
	}
	return result
}
