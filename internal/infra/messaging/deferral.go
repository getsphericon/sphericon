package messaging

import (
	"errors"
	"time"
)

// Provider replies that say the provider is busy, not that the message is bad
// (ADR 0023). An adapter wraps one of these around the provider's own error; the
// Outbound send turns it into a Deferral instead of a retryable failure.
var (
	// ErrExecutorBusy means no local execution slot was available and no
	// request reached the provider.
	ErrExecutorBusy = errors.New("provider executor at capacity")
	// ErrBusy: the provider says we are sending too fast (SES Throttling, an SMTP
	// "too many messages" / "rate limit" 4xx reply). Back off briefly.
	ErrBusy = errors.New("provider is busy: sending too fast")
	// ErrQuotaExceeded: the provider's daily (24 hour) sending quota is spent. Capacity
	// returns gradually, so the backoff is long.
	ErrQuotaExceeded = errors.New("provider daily sending quota exceeded")
)

// WaitError is ErrBusy or ErrQuotaExceeded of a provider that said how long to wait.
type WaitError struct {
	Wait time.Duration
	err  error
}

func (e *WaitError) Error() string { return e.err.Error() }
func (e *WaitError) Unwrap() error { return e.err }
