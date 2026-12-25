package eventintake

import (
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ErrRejected is the refusal of a customer's Event the platform refuses, worded for the caller. It
// is the bus's plain events.ErrRejected given its code and message (ADR 0263).
var errRejected = validation.Refuse("events: event rejected", i18n.ErrorsEventRejected)

// rejection is a refusal that also is the bus's error: errors.Is matches both, and errors.As finds
// the refusal.
type rejection struct {
	refusal error
	cause   error
}

func (r *rejection) Error() string { return r.refusal.Error() }

func (r *rejection) Unwrap() []error { return []error{r.refusal, r.cause} }

// Reject is the refusal of a customer's Event for reason; errors.Is matches events.ErrRejected.
func Reject(reason i18n.Text) error {
	return &rejection{refusal: errRejected.With(reason), cause: events.ErrRejected}
}

// CheckAction refuses an action that is empty or reserved for the system.
func CheckAction(action string) error {
	switch {
	case strings.TrimSpace(action) == "":
		return Reject(i18n.Msg(i18n.ErrorsEventActionRequired, nil))
	case systemevent.ReservedAction(action):
		return &rejection{
			refusal: errRejected.Args(nil).With(i18n.Msg(i18n.ErrorsEventActionReserved, map[string]any{"Action": action})),
			cause:   events.ErrReservedAction,
		}
	}
	return nil
}

// Refusal is err as the refusal a person is shown when it is the bus's own RejectedError, and err as it is
// otherwise: the bus names no catalogue, so the code that publishes an Event a customer sent puts the
// words on its refusal.
func Refusal(err error) error {
	if r, ok := errors.AsType[*events.RejectedError](err); ok {
		reason := i18n.Raw(r.Reason)
		if r.Reason == events.ReasonIdentityConflict {
			reason = i18n.Msg(i18n.ErrorsEventIdentityConflict, nil)
		}
		return Reject(reason)
	}
	return err
}

// CheckSourceMessageID requires a stable ID for replay protection without changing its value.
func CheckSourceMessageID(id string) error {
	if strings.TrimSpace(id) == "" {
		return Reject(i18n.Msg(i18n.ErrorsEventMessageIdRequired, nil))
	}
	return nil
}
