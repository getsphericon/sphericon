package events

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// IntakeReason is the reason an intake counts a refusal of err under (ADR 0260): the system's
// reserved actions, the platform's own refusals of an Event (ErrRejected), any other refusal of
// the call or its fields, and, for an error that is no refusal, the Instance's own failure.
func IntakeReason(err error) intakemetrics.Reason {
	switch {
	case errors.Is(err, ErrReservedAction):
		return intakemetrics.ReasonReservedAction
	case errors.Is(err, ErrRejected):
		return intakemetrics.ReasonRejected
	case validation.IsRefusal(err):
		return intakemetrics.ReasonInvalid
	}
	return intakemetrics.ReasonFailed
}

// CountRefusal counts n Events or Identify calls refused with err, under the door ctx carries.
func CountRefusal(ctx context.Context, n int, err error) {
	intakemetrics.Refused(ctx, n, IntakeReason(err))
}
