package providerlimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
)

func TestIntervalIsOneOverTheRatePerSecond(t *testing.T) {
	cases := []struct {
		name string
		l    providerlimit.Limits
		want time.Duration
	}{
		{"unlimited", providerlimit.Limits{}, 0},
		{"a per-second limit of zero spaces nothing", providerlimit.Limits{IntegrationPerSecond: new(0)}, 0},
		{"per second", providerlimit.Limits{PerSecond: new(14)}, time.Second / 14},
		{"a rate of none is no pace", providerlimit.Limits{PerSecond: new(0)}, 0},
		{"per day only", providerlimit.Limits{PerDay: new(86400)}, 0},
		{"the maximum per 24 hours is no pace", providerlimit.Limits{PerSecond: new(14), PerDay: new(864)}, time.Second / 14},
		{"the Integration's own limit is the lower", providerlimit.Limits{PerSecond: new(100), IntegrationPerSecond: new(10)}, 100 * time.Millisecond},
		{"the Connection's limit is the lower", providerlimit.Limits{PerSecond: new(10), IntegrationPerSecond: new(100)}, 100 * time.Millisecond},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, c.l.Interval()) })
	}
}

// An Integration is paced by its own limit, apart from its Connection's other Integrations, only
// where that limit is the lower one.
func TestOwnRate(t *testing.T) {
	for _, c := range []struct {
		name   string
		limits providerlimit.Limits
		own    bool
	}{
		{"no limit at all", providerlimit.Limits{}, false},
		{"the Connection's limit alone", providerlimit.Limits{PerSecond: new(10)}, false},
		{"the Integration's limit alone", providerlimit.Limits{IntegrationPerSecond: new(80)}, true},
		{"the Connection's limit is higher", providerlimit.Limits{PerSecond: new(100), IntegrationPerSecond: new(80)}, true},
		{"the two are alike", providerlimit.Limits{PerSecond: new(80), IntegrationPerSecond: new(80)}, false},
		{"the Connection's limit is lower", providerlimit.Limits{PerSecond: new(10), IntegrationPerSecond: new(80)}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.own, c.limits.OwnRate())
		})
	}
}
