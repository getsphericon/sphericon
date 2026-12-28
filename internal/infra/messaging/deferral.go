package messaging

import (
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// ErrNotHandedOver marks a send of which certainly nothing reached the provider: it spent nothing there.
var ErrNotHandedOver = errors.New("nothing was handed to the provider")

// Provider replies that say the provider is busy, not that the message is bad
// (ADR 0023). An adapter wraps one of these around the provider's own error; the
// Outbound send turns it into a Deferral instead of a retryable failure.
var (
	// ErrExecutorBusy means no local execution slot was available and no
	// request reached the provider.
	ErrExecutorBusy = fmt.Errorf("%w: provider executor at capacity", ErrNotHandedOver)
	// ErrNotAnswering: the provider does not answer (ADR 0351). Its calls are paused, its executor
	// cannot be reached, or the executor could not reach it.
	ErrNotAnswering = errors.New("provider does not answer")
	// ErrBusy: the provider says we are sending too fast (SES Throttling, an SMTP
	// "too many messages" / "rate limit" 4xx reply). Back off briefly.
	ErrBusy = errors.New("provider is busy: sending too fast")
	// ErrQuotaExceeded: the provider's daily (24 hour) sending quota is spent. Capacity
	// returns gradually, so the backoff is long.
	ErrQuotaExceeded = errors.New("provider daily sending quota exceeded")
)

// WaitError is ErrBusy, ErrQuotaExceeded or ErrNotAnswering with how long to wait: what the provider
// asked for, or what is left of a pause of its calls.
type WaitError struct {
	Wait time.Duration
	err  error
}

func (e *WaitError) Error() string { return e.err.Error() }
func (e *WaitError) Unwrap() error { return e.err }

// CallError is what the error of a send's call means: the send never left, or, for any other error,
// the provider may have taken it (ErrAmbiguous). The words of err stay out of it.
func CallError(err error) error {
	switch {
	case errors.Is(err, providerexecutor.ErrSaturated):
		return ErrExecutorBusy
	case errors.Is(err, providerexecutor.ErrNotOffered):
		return fmt.Errorf("%w: %w", ErrNotHandedOver, ErrNoProvider)
	case !providerexecutor.NotHandedOver(err):
		return ErrAmbiguous
	}
	silent := fmt.Errorf("%w: %w", ErrNotHandedOver, ErrNotAnswering)
	if wait, paused := providerexecutor.Postponed(err); paused {
		return &WaitError{Wait: wait, err: silent}
	}
	return silent
}
