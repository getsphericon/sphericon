package ratebucket_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ratebucket"
)

var written = time.Date(2030, time.March, 4, 12, 0, 0, 0, time.UTC)

func TestABucketRefillsAtItsRateUpToATenthOfASecondsWorth(t *testing.T) {
	for name, c := range map[string]struct {
		tokens *float64
		after  time.Duration
		want   float64
		until  time.Duration
	}{
		"not spent from yet":             {nil, 0, 4, 0},
		"just written":                   {new(2.0), 0, 2, 0},
		"a twentieth of a second later":  {new(1.0), 50 * time.Millisecond, 3, 0},
		"full, and no more":              {new(3.0), time.Second, 4, 0},
		"empty":                          {new(0.0), 0, 0, 25 * time.Millisecond},
		"a part of a token":              {new(0.5), 0, 0.5, 13 * time.Millisecond},
		"in debt":                        {new(-30.0), 500 * time.Millisecond, -10, 275 * time.Millisecond},
		"rounded up to a millisecond":    {new(0.999), 0, 0.999, time.Millisecond},
		"a token short of drift alone":   {new(1 - 1e-12), 0, 1, 0},
		"a clock behind the last writer": {new(0.0), -time.Second, 0, 25 * time.Millisecond},
	} {
		bucket := ratebucket.Bucket{PerSecond: 40, Tokens: c.tokens, WrittenAt: written}

		assert.InDelta(t, c.want, bucket.At(written.Add(c.after)), 1e-9, name)
		assert.Equal(t, c.until, bucket.UntilOne(written.Add(c.after)), name)
	}
}

func TestABucketOfASlowRateHoldsOneMessage(t *testing.T) {
	bucket := ratebucket.Bucket{PerSecond: 4}

	assert.InDelta(t, 1, bucket.At(written), 1e-9)
}

// A message short of a token by no more than MaxSlotWait takes its slot; the wait is that of the
// slowest of the rates it is held to.
func TestAMessageTakesASlotOfTheSlowestRate(t *testing.T) {
	fast := ratebucket.Bucket{PerSecond: 100, Tokens: new(-9.0), WrittenAt: written}
	slow := ratebucket.Bucket{PerSecond: 2, Tokens: new(-2.0), WrittenAt: written}

	wait, ok := ratebucket.Slot(written, fast, slow)

	assert.True(t, ok)
	assert.Equal(t, 1500*time.Millisecond, wait)

	slow.Tokens = new(-2.5)
	wait, ok = ratebucket.Slot(written, fast, slow)

	assert.False(t, ok, "further ahead than a message waits")
	assert.Equal(t, 1750*time.Millisecond, wait)
}

func TestNoRateIsNoWait(t *testing.T) {
	wait, ok := ratebucket.Slot(written)

	assert.True(t, ok)
	assert.Zero(t, wait)
}

// A slot given back is free for the next message, and never fills the bucket past its capacity.
func TestASlotGivenBackIsFreeAgain(t *testing.T) {
	bucket := ratebucket.Bucket{PerSecond: 40, Tokens: new(-2.0), WrittenAt: written}

	assert.InDelta(t, -1, bucket.GivenBack(written), 1e-9)

	bucket.Tokens = new(3.5)
	assert.InDelta(t, 4, bucket.GivenBack(written), 1e-9)
}
