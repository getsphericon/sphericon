package providerlimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
)

func TestIntervalIsOneOverTheEffectiveRate(t *testing.T) {
	cases := []struct {
		name string
		l    providerlimit.Limits
		want time.Duration
	}{
		{"unlimited", providerlimit.Limits{}, 0},
		{"a per-second limit of zero spaces nothing", providerlimit.Limits{IntegrationPerSecond: new(0)}, 0},
		{"per second", providerlimit.Limits{PerSecond: new(14)}, time.Second / 14},
		{"per day only", providerlimit.Limits{PerDay: new(86400)}, time.Second},
		{"the daily ceiling is slower", providerlimit.Limits{PerSecond: new(14), PerDay: new(864)}, 100 * time.Second},
		{"the per-second ceiling is slower", providerlimit.Limits{PerSecond: new(1), PerDay: new(1_000_000)}, time.Second},
		{"the Integration's own limit is the lower", providerlimit.Limits{PerSecond: new(100), IntegrationPerSecond: new(10)}, 100 * time.Millisecond},
		{"the Connection's limit is the lower", providerlimit.Limits{PerSecond: new(10), IntegrationPerSecond: new(100)}, 100 * time.Millisecond},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, c.l.Interval()) })
	}
}
