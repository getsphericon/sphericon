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
		{"per second", providerlimit.Limits{PerSecond: new(14)}, time.Second / 14},
		{"a rate of none is no pace", providerlimit.Limits{PerSecond: new(0)}, 0},
		{"per day only", providerlimit.Limits{PerDay: new(86400)}, 0},
		{"the maximum per 24 hours is no pace", providerlimit.Limits{PerSecond: new(14), PerDay: new(864)}, time.Second / 14},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, c.l.Interval()) })
	}
}
