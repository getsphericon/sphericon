package outboundmessages

import (
	"math/rand/v2"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
)

// Retry is the retry policy for this Result (sendpolicy.Deferral.Retry), asked at now. backlog is
// how many sends of the same source are awake and ahead of this one (0 for a source with no queue).
// The jitter of a Deferral is drawn here, the one place it is used. A Hold waits
// sendpolicy.HoldBackoff; every other Outcome is final.
func (r Result) Retry(backlog int, now time.Time) sendpolicy.Retry {
	switch r.Outcome {
	case Held:
		return sendpolicy.HoldRetry()
	case Deferral:
		return r.deferral().Retry(backlog, now, rand.Float64())
	default:
		return sendpolicy.Retry{}
	}
}

// Backlog is the largest backlog Retry tells apart (sendpolicy.Deferral.Backlog): zero when the
// backlog does not matter (a Hold, or a Deferral that names when it ends or waits for nothing).
func (r Result) Backlog() int {
	if r.Outcome != Deferral {
		return 0
	}
	return r.deferral().Backlog()
}

// deferral is what the retry policy reads of a Deferral Result.
func (r Result) deferral() sendpolicy.Deferral {
	return sendpolicy.Deferral{Cause: r.Cause, Wait: r.Wait, Until: r.Until}
}
