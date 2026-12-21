package noticedelivery

import (
	"errors"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
)

// RetryUntil is when a send of n that failed for a while stops being tried: a verification Notice
// is not sent once the person may ask for another link (ADR 0229), counted from the event's
// recording. Zero for a Notice with no such end.
func (n Notice) RetryUntil(recordedAt time.Time) time.Time {
	if !n.Verification {
		return time.Time{}
	}
	return recordedAt.Add(throttle.VerificationInterval)
}

// Expired reports whether a Notice with the end retryUntil (Notice.RetryUntil, zero for none) is
// not to be sent at now: nothing sends it later.
func Expired(retryUntil, now time.Time) bool {
	return !retryUntil.IsZero() && !now.Before(retryUntil)
}

// Failure is what the send of a Notice that failed with err calls for: whether the send ends because a retry cannot
// succeed or could deliver a duplicate and whether the Instance's operator is alerted to the System
// sender's configuration. Verification says the Notice is a verification link, which ends on a
// configuration or a recipient refusal too.
type Failure struct {
	Cancel, AlertOperator bool
}

// Judge decides what a failed send calls for.
func Judge(err error, verification bool) Failure {
	configuration := errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrSenderConfiguration)
	return Failure{
		AlertOperator: verification && configuration,
		Cancel: errors.Is(err, messaging.ErrAmbiguous) || errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrMessageRefused) ||
			verification && (configuration || errors.Is(err, messaging.ErrRecipientRejected)),
	}
}
