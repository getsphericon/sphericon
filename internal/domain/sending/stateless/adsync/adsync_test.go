package adsync_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adsync"
)

func TestTheCallDue(t *testing.T) {
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	fresh, old, abandoned := now.Add(-time.Hour), now.Add(-adsync.Every), now.Add(-adsync.Within)
	cases := map[string]struct {
		audience adsync.Audience
		step     adsync.Step
	}{
		"a new audience is sent":                         {adsync.Audience{}, adsync.Replace},
		"a list being processed is read":                 {adsync.Audience{Named: true, Processing: true, SentAt: &fresh}, adsync.Read},
		"one processed too long is sent again":           {adsync.Audience{Named: true, Processing: true, SentAt: &old}, adsync.Replace},
		"one with a step to be made is waited for":       {adsync.Audience{Named: true, Processing: true, Underway: true, SentAt: &old}, adsync.Read},
		"and sent again in the end":                      {adsync.Audience{Named: true, Processing: true, Underway: true, SentAt: &abandoned}, adsync.Replace},
		"a turned-off list is deleted":                   {adsync.Audience{Removed: true, Named: true, Unanswered: true}, adsync.Delete},
		"an unnamed one is found first":                  {adsync.Audience{Removed: true, Unanswered: true}, adsync.Find},
		"a list of a lost audience is looked for":        {adsync.Audience{Missing: true, Unanswered: true, SentAt: &fresh}, adsync.Find},
		"and deleted once it is found":                   {adsync.Audience{Missing: true, Named: true}, adsync.Delete},
		"nothing at the platform is left to be asked of": {adsync.Audience{Removed: true}, adsync.Forget},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.step, c.audience.Next(now))
		})
	}
}
