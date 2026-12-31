package capturedrevenue_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/capturedrevenue"
)

func TestLastSubmitIncludesTheWindowStartAndExcludesTheOrderTime(t *testing.T) {
	placed := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	start := placed.AddDate(0, 0, -5)
	at := func(when time.Time) time.Time { return when }
	got, ok := capturedrevenue.LastSubmit([]time.Time{start, placed}, at, placed, 5)
	assert.True(t, ok)
	assert.Equal(t, start, got)
	_, ok = capturedrevenue.LastSubmit([]time.Time{start.Add(-time.Nanosecond), placed}, at, placed, 5)
	assert.False(t, ok)
}

func TestLastSubmitMatchesTheLastEligibleRowIncludingTies(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		placed := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		days := rapid.IntRange(1, 10).Draw(t, "window")
		hours := rapid.SliceOf(rapid.IntRange(-300, 24)).Draw(t, "hours")
		slices.Sort(hours)
		history := make([]int, len(hours))
		for i := range hours {
			history[i] = i
		}
		want, found := lastEligible(hours, days)
		at := func(i int) time.Time { return placed.Add(time.Duration(hours[i]) * time.Hour) }
		got, ok := capturedrevenue.LastSubmit(history, at, placed, days)
		assert.Equal(t, found, ok)
		assert.Equal(t, want, got)
	})
}

func lastEligible(hours []int, days int) (int, bool) {
	var last int
	var found bool
	for i, h := range hours {
		if h >= -24*days && h < 0 {
			last, found = i, true
		}
	}
	return last, found
}
