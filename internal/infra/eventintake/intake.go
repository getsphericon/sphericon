// Package eventintake counts the Events and Identify calls an intake takes in or refuses (ADR 0260)
// and makes the refusals of a customer's Event. It sits beside the bus, which names no catalogue
// (ADR 0263).
package eventintake

import (
	"context"
	"errors"
	"net/http"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// IntakeReason is the reason an intake counts a refusal of err under (ADR 0260): the system's
// reserved actions, the platform's own refusals of an Event (events.ErrRejected), any other refusal of
// the call or its fields, an Event over its size among them, and, for an error that is no refusal, the
// Instance's own failure.
func IntakeReason(err error) intakemetrics.Reason {
	_, tooLarge := errors.AsType[*http.MaxBytesError](err)
	switch {
	case errors.Is(err, events.ErrReservedAction):
		return intakemetrics.ReasonReservedAction
	case errors.Is(err, events.ErrRejected):
		return intakemetrics.ReasonRejected
	case tooLarge, validation.IsRefusal(err):
		return intakemetrics.ReasonInvalid
	}
	return intakemetrics.ReasonFailed
}

// Intake runs call, which reads n Events or Identify calls through entry, and counts them (ADR
// 0260): n received, and, when call fails, the ones it did not take in refused for the reason of
// its error. call gets the context that carries the entry, which the code that stores an Event
// counts it under, once its transaction committed. A call that took in some of its Events before
// it failed wraps its error in a PartialError, and only the rest is refused.
func Intake(ctx context.Context, entry intakemetrics.Entry, n int, call func(ctx context.Context) error) error {
	ctx = intakemetrics.WithEntry(ctx, entry)
	intakemetrics.Received(ctx, n)
	err := call(ctx)
	if err == nil {
		return nil
	}
	refused := n
	if p, ok := errors.AsType[*PartialError](err); ok {
		refused, err = n-p.Done, p.Err
	}
	intakemetrics.Refused(ctx, refused, IntakeReason(err))
	return err
}

// PartialError is the error of an intake that took in Done of its Events before it failed with Err.
// Intake counts the rest as refused and returns Err.
type PartialError struct {
	Done int
	Err  error
}

func (p *PartialError) Error() string { return p.Err.Error() }

func (p *PartialError) Unwrap() error { return p.Err }

// RefuseEach counts one Event or Identify call of the entry ctx carries as refused for the reason
// of err, for a call that refuses its Events one by one (a batch's item).
func RefuseEach(ctx context.Context, err error) {
	intakemetrics.Refused(ctx, 1, IntakeReason(err))
}

// Unread counts n Events or Identify calls of a request refused before any module read them (its
// body cannot be read, is over a cap or is no valid shape): received, and refused as invalid.
func Unread(ctx context.Context, entry intakemetrics.Entry, n int) {
	ctx = intakemetrics.WithEntry(ctx, entry)
	intakemetrics.Received(ctx, n)
	intakemetrics.Refused(ctx, n, intakemetrics.ReasonInvalid)
}
