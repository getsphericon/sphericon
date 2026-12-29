package webhookendpoints

import (
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// Failure is the current run of failed deliveries of an endpoint (ADR 0168).
type Failure struct {
	ConsecutiveFailures int
	Since               time.Time
	LastFailureAt       time.Time
	Kind                webhookerror.Kind
	// Status is the HTTP status of the last failure, nil when the receiver sent none.
	Status *int
}

// FailureOf is the failure of e, false while it has none. It reads e through its health edge, as
// HealthOf does.
func FailureOf(e *ent.WebhookEndpoint) (Failure, bool) {
	h := HealthOf(e)
	if h.ConsecutiveFailures == nil || h.FailingSince == nil || h.LastFailureAt == nil || h.LastErrorKind == nil {
		return Failure{}, false
	}
	return Failure{
		ConsecutiveFailures: *h.ConsecutiveFailures,
		Since:               *h.FailingSince,
		LastFailureAt:       *h.LastFailureAt,
		Kind:                *h.LastErrorKind,
		Status:              h.LastErrorStatus,
	}, true
}
