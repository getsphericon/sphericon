// Package ratebucket is the rule of a rate per second (ADR 0023, ADR 0312): a token bucket that holds a
// second's worth of messages and regains them evenly over a second.
package ratebucket

import (
	"math"
	"time"
)

// epsilon absorbs floating point drift in the "enough for one token" comparison.
const epsilon = 1e-9

// Bucket is a rate per second and what its bucket held at its last write.
type Bucket struct {
	PerSecond int
	// Tokens is how many messages it held as of WrittenAt, below zero for a bucket in debt; nil is full.
	Tokens    *float64
	WrittenAt time.Time
}

// At is the tokens the bucket holds at now: refilled at the rate for the time since its last write,
// and never more than its capacity.
func (b Bucket) At(now time.Time) float64 {
	capacity := float64(b.PerSecond)
	if b.Tokens == nil {
		return capacity
	}
	elapsed := math.Max(0, now.Sub(b.WrittenAt).Seconds())
	return math.Min(capacity, *b.Tokens+elapsed*capacity)
}

// UntilOne is how long after now the bucket holds a token, rounded up to a millisecond so that a retry
// at exactly that moment succeeds; zero when it holds one.
func (b Bucket) UntilOne(now time.Time) time.Duration {
	short := math.Max(0, 1-epsilon-b.At(now)) / float64(b.PerSecond)
	return time.Duration(math.Ceil(short*1000)) * time.Millisecond
}
