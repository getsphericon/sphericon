package feedretry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedretry"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

func TestPauseGrowsUpToTheInterval(t *testing.T) {
	for _, tc := range []struct {
		failures int
		interval time.Duration
		want     time.Duration
	}{
		{1, 3 * time.Hour, 5 * time.Minute},
		{2, 3 * time.Hour, 10 * time.Minute},
		{3, 3 * time.Hour, 20 * time.Minute},
		{6, 3 * time.Hour, 160 * time.Minute},
		{7, 3 * time.Hour, 3 * time.Hour},
		{3, 30 * time.Minute, 20 * time.Minute},
		{4, 30 * time.Minute, 30 * time.Minute},
		{100_000, 24 * time.Hour, 24 * time.Hour},
	} {
		assert.Equal(t, tc.want, feedretry.Pause(tc.failures, tc.interval), "%d failures, every %s", tc.failures, tc.interval)
	}
}

// Whatever the interval, the pause of each failure in a row is twice the one before until it is the interval,
// where it stays.
func TestPauseDoublesUntilItIsTheInterval(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		interval := time.Duration(rapid.Int64Range(int64(time.Minute), int64(7*24*time.Hour)).Draw(rt, "interval"))
		failures := rapid.IntRange(1, 1000).Draw(rt, "failures")
		pause, next := feedretry.Pause(failures, interval), feedretry.Pause(failures+1, interval)
		assert.Positive(rt, pause)
		assert.LessOrEqual(rt, pause, interval)
		assert.Equal(rt, min(2*pause, interval), next)
	})
}

func TestNext(t *testing.T) {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		inARow               int
		scheduled, runsUntil time.Duration
		want                 time.Duration
	}{
		"the load of the interval had failed":  {inARow: 2, want: 10 * time.Minute},
		"a load asked for, the interval later": {inARow: 2, scheduled: time.Hour, want: 10 * time.Minute},
		"a load asked for, the interval soon":  {inARow: 2, scheduled: 3 * time.Minute, want: 3 * time.Minute},
		"a call may run past the pause":        {inARow: 1, runsUntil: 12 * time.Minute, want: 12 * time.Minute},
		"a call may run past the interval":     {inARow: 1, scheduled: 2 * time.Minute, runsUntil: 12 * time.Minute, want: 12 * time.Minute},
		"a call ends before the pause does":    {inARow: 3, runsUntil: 12 * time.Minute, want: 20 * time.Minute},
	} {
		got := feedretry.Next(feedretry.Failure{
			At: at, InARow: tc.inARow, Interval: 3 * time.Hour, Scheduled: at.Add(tc.scheduled), RunsUntil: at.Add(tc.runsUntil),
		})
		assert.Equal(t, at.Add(tc.want), got, name)
	}
}

// A server that is back within two and a half hours is never told of.
func TestTheWorkspaceIsToldOnlyAfterTheTriesOfAShortOutage(t *testing.T) {
	var tries []time.Duration
	at := feedretry.Pause(1, 24*time.Hour)
	for at < feedretry.NoticeAfter {
		tries = append(tries, at)
		at += feedretry.Pause(len(tries)+1, 24*time.Hour)
	}
	assert.Equal(t, []time.Duration{
		5 * time.Minute, 15 * time.Minute, 35 * time.Minute, 75 * time.Minute, 155 * time.Minute,
	}, tries)
}

func TestStopsAtWhatOnlyAPersonMends(t *testing.T) {
	for code, want := range map[syncrun.ErrorCode]syncrun.Action{
		syncrun.AuthorizationRejected: syncrun.Authorize,
		syncrun.PermissionDenied:      syncrun.Authorize,
		syncrun.SetupRequired:         syncrun.Authorize,
		syncrun.SettingsRejected:      syncrun.Authorize,
		syncrun.ForeignTables:         syncrun.Authorize,
		syncrun.RecordsRejected:       syncrun.Wait,
		syncrun.StreamUnsupported:     syncrun.Wait,
		syncrun.ServiceUnavailable:    syncrun.Wait,
		syncrun.RequestRefused:        syncrun.Wait,
	} {
		assert.Equal(t, want, feedretry.Action(code), code)
		assert.Equal(t, want == syncrun.Authorize, feedretry.Stops(code), code)
	}
}
