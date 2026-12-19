package sendpolicy

import (
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Standing is where a Destination stands against the cap that holds it, as the cap decision reads
// it: Period is the cap's period, Release when a place frees (zero when none does).
type Standing struct {
	Period  time.Duration
	Release time.Time
}

// CapOutcome is what the Frequency cap makes of a send none of whose targets has a place: Skipped
// with Skip, or deferred until a place frees (Until).
type CapOutcome struct {
	Skip  skipreason.Reason
	Until time.Time
}

// OverCap decides a send of kind none of whose targets has a place under its Frequency cap (ADR
// 0137, ADR 0178), at now: the one place the cap's Outcome is chosen. standings are those of its
// targets, all over their caps; waitedSince is when the send's wait began (zero: now). Its switch
// has no default, so a new kind of Outbound message fails the exhaustive linter until it says what
// the cap does to it.
func OverCap(kind messagekind.Kind, standings []Standing, waitedSince, now time.Time) (CapOutcome, error) {
	switch kind {
	case messagekind.Broadcast:
		// A Broadcast Recipient over the cap is Skipped, so a Broadcast is not delivered days late.
		return CapOutcome{Skip: skipreason.FrequencyCap}, nil
	case messagekind.Automation:
		// An Automation send waits at its step until a place frees, so the sequence keeps its
		// order; for one period at most from when its wait there began, then it is Skipped and the
		// Enrollment moves on.
		if until := PlaceFrees(standings, waitedSince, now); until.After(now) {
			return CapOutcome{Until: until}, nil
		}
		return CapOutcome{Skip: skipreason.FrequencyCap}, nil
	case messagekind.Transactional, messagekind.Confirmation, messagekind.Preference:
		// Neither counts, so neither is ever over a cap (Kind.Counts).
		return CapOutcome{}, fmt.Errorf("sendpolicy: a message of kind %q is never over a Frequency cap", kind)
	}
	return CapOutcome{}, fmt.Errorf("sendpolicy: no Frequency cap Outcome for kind %q", kind)
}

// PlaceFrees is when a send whose wait began at since (zero: it begins at now) has a place at one
// of the standings, each over its cap: the earliest of their release moments, each no later than
// one period of its cap after the wait began. A moment not after now is the bound reached.
func PlaceFrees(standings []Standing, since, now time.Time) time.Time {
	if since.IsZero() {
		since = now
	}
	var until time.Time
	for _, st := range standings {
		at := since.Add(st.Period)
		// A cap no place frees under (no release moment) waits to its bound.
		if !st.Release.IsZero() && st.Release.Before(at) {
			at = st.Release
		}
		if until.IsZero() || at.Before(until) {
			until = at
		}
	}
	return until
}
