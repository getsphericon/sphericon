package visitorcutoff_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitorcutoff"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

func TestAVisitorIsKeptForTheMonthsOfThePeriod(t *testing.T) {
	tests := map[string]struct {
		now    time.Time
		period visitorretention.Period
		want   time.Time
	}{
		"thirteen months": {
			time.Date(2027, 1, 15, 3, 0, 0, 0, time.UTC), visitorretention.ThirteenMonths, time.Date(2025, 12, 15, 3, 0, 0, 0, time.UTC),
		},
		"a day the earlier month has not": {
			time.Date(2027, 3, 31, 3, 0, 0, 0, time.UTC), visitorretention.OneMonth, time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC),
		},
		"a leap day": {
			time.Date(2028, 2, 29, 3, 0, 0, 0, time.UTC), visitorretention.TwentyFiveMonths, time.Date(2026, 1, 29, 3, 0, 0, 0, time.UTC),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := visitorcutoff.Before(tc.now, tc.period)

			assert.Equal(t, tc.want, got)
		})
	}
}

// What one run deletes up to is never kept by a later one, and a shorter period keeps less.
func TestTheMomentMovesForwardWithTimeAndWithAShorterPeriod(t *testing.T) {
	periods := rapid.Custom(func(t *rapid.T) visitorretention.Period {
		return visitorretention.Period(rapid.SampledFrom(visitorretention.ThirteenMonths.Values()).Draw(t, "period"))
	})
	rapid.Check(t, func(t *rapid.T) {
		now := time.Unix(rapid.Int64Range(1_600_000_000, 2_200_000_000).Draw(t, "now"), 0)
		later := now.Add(time.Duration(rapid.Int64Range(0, int64(90*24*time.Hour)).Draw(t, "later")))
		one, other := periods.Draw(t, "one"), periods.Draw(t, "other")

		moment := visitorcutoff.Before(now, one)

		require.True(t, moment.Before(now))
		require.False(t, visitorcutoff.Before(later, one).Before(moment), "the moment moved back")
		require.Equal(t, one.Months() < other.Months(), visitorcutoff.Before(now, other).Before(moment))
	})
}
