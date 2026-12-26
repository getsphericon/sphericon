package adsync_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adsync"
)

func TestTheCallDue(t *testing.T) {
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	fresh, old := now.Add(-time.Hour), now.Add(-adsync.Every)
	cases := map[string]struct {
		audience adsync.Audience
		step     adsync.Step
	}{
		"a new audience is sent":                         {adsync.Audience{}, adsync.Replace},
		"a list being processed is read":                 {adsync.Audience{Named: true, Processing: true, SentAt: &fresh}, adsync.Read},
		"one processed too long is sent again":           {adsync.Audience{Named: true, Processing: true, SentAt: &old}, adsync.Replace},
		"a turned-off list is deleted":                   {adsync.Audience{Removed: true, Named: true, Unanswered: true}, adsync.Delete},
		"an unnamed one is found first":                  {adsync.Audience{Removed: true, Unanswered: true}, adsync.Find},
		"nothing at the platform is left to be asked of": {adsync.Audience{Removed: true}, adsync.Forget},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.step, c.audience.Next(now))
		})
	}
}
