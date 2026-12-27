package ratebucket_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ratebucket"
)

func TestABucketRefillsAtItsRateUpToASecondsWorth(t *testing.T) {
	written := time.Date(2030, time.March, 4, 12, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		tokens *float64
		after  time.Duration
		want   float64
		until  time.Duration
	}{
		"not spent from yet":             {nil, 0, 4, 0},
		"just written":                   {new(2.0), 0, 2, 0},
		"half a second later":            {new(1.0), 500 * time.Millisecond, 3, 0},
		"full, and no more":              {new(3.0), time.Second, 4, 0},
		"empty":                          {new(0.0), 0, 0, 250 * time.Millisecond},
		"a part of a token":              {new(0.5), 0, 0.5, 125 * time.Millisecond},
		"in debt":                        {new(-3.0), 500 * time.Millisecond, -1, 500 * time.Millisecond},
		"rounded up to a millisecond":    {new(0.999), 0, 0.999, time.Millisecond},
		"a token short of drift alone":   {new(1 - 1e-12), 0, 1, 0},
		"a clock behind the last writer": {new(0.0), -time.Second, 0, 250 * time.Millisecond},
	} {
		bucket := ratebucket.Bucket{PerSecond: 4, Tokens: c.tokens, WrittenAt: written}

		assert.InDelta(t, c.want, bucket.At(written.Add(c.after)), 1e-9, name)
		assert.Equal(t, c.until, bucket.UntilOne(written.Add(c.after)), name)
	}
}
