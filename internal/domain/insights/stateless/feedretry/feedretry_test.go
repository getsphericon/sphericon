package feedretry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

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
		syncrun.RecordsRejected:       syncrun.Wait,
		syncrun.StreamUnsupported:     syncrun.Wait,
		syncrun.ServiceUnavailable:    syncrun.Wait,
		syncrun.RequestRefused:        syncrun.Wait,
	} {
		assert.Equal(t, want, feedretry.Action(code), code)
		assert.Equal(t, want == syncrun.Authorize, feedretry.Stops(code), code)
	}
}
