// Package ratebucket is the rule of a rate per second (ADR 0023, ADR 0312, ADR 0409): a token bucket
// that holds a tenth of a second's worth of messages, at least one, and regains them evenly. A message
// short of a token by a moment takes the slot it will be regained at and waits for it.
package ratebucket

import (
	"math"
	"time"
)

const (
	// MaxSlotWait is the furthest ahead a message takes its slot: it waits that long at most.
	MaxSlotWait = 1500 * time.Millisecond
	// burstPerSecond is the part of a second's messages a full bucket holds (a tenth), so that no
	// second lets out much more than the rate.
	burstPerSecond = 10
	// epsilon absorbs floating point drift in the "enough for one token" comparison.
	epsilon = 1e-9
)

// Bucket is a rate per second and what its bucket held at its last write.
type Bucket struct {
	PerSecond int
	// Tokens is how many messages it held as of WrittenAt, below zero for a bucket whose coming slots
	// are taken; nil is full.
	Tokens    *float64
	WrittenAt time.Time
}

func (b Bucket) capacity() float64 { return math.Max(1, float64(b.PerSecond)/burstPerSecond) }

// At is the tokens the bucket holds at now: refilled at the rate for the time since its last write,
// and never more than its capacity.
func (b Bucket) At(now time.Time) float64 {
	if b.Tokens == nil {
		return b.capacity()
	}
	elapsed := math.Max(0, now.Sub(b.WrittenAt).Seconds())
	return math.Min(b.capacity(), *b.Tokens+elapsed*float64(b.PerSecond))
}

// UntilOne is how long after now the bucket holds a token, rounded up to a millisecond so that a retry
// at exactly that moment succeeds; zero when it holds one.
func (b Bucket) UntilOne(now time.Time) time.Duration {
	short := math.Max(0, 1-epsilon-b.At(now)) / float64(b.PerSecond)
	return time.Duration(math.Ceil(short*1000)) * time.Millisecond
}

// GivenBack is what the bucket holds at now once the token of a message that did not go out is back.
func (b Bucket) GivenBack(now time.Time) float64 { return math.Min(b.capacity(), b.At(now)+1) }

// Slot is how long after now a message held to every one of buckets may go, and whether it takes that
// slot and waits for it: further ahead than MaxSlotWait it takes none.
func Slot(now time.Time, buckets ...Bucket) (wait time.Duration, ok bool) {
	for _, b := range buckets {
		wait = max(wait, b.UntilOne(now))
	}
	return wait, wait <= MaxSlotWait
}
