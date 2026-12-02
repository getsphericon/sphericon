package webhookendpoints

import (
	"context"
	"net/http"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// HealthState is derived from the endpoint's disable moment and its failure run (HealthOf).
// No second status column duplicates those facts.
type HealthState string

const (
	Healthy  HealthState = "healthy"
	Failing  HealthState = "failing"
	Disabled HealthState = "disabled"
)

// HealthTrigger is a delivery outcome or the owner's explicit control of the endpoint.
type HealthTrigger string

const (
	Succeed   HealthTrigger = "succeed"
	Fail      HealthTrigger = "fail"
	RateLimit HealthTrigger = "rate_limit"
	Enable    HealthTrigger = "enable"
	Disable   HealthTrigger = "disable"
)

// HealthChange describes one operation. Fail carries its delivery error; At dates its run. Reason is
// what the change records when it moves the endpoint to Disabled, decided once and read by the
// machine and its write alike: the owner's on Disable, the one a retiring failure gives (Judge), and
// empty for a change that does not disable the endpoint.
type HealthChange struct {
	Trigger HealthTrigger
	Failure *webhook.DeliveryError
	At      time.Time
	Reason  webhookendpoint.DisabledReason
}

// Judge is c against before, the endpoint as read in the transaction that applies c: a Fail carries
// the reason it retires the endpoint for, if it does (disableReason). Every read of the endpoint is
// judged again, since the run it extends may have moved.
func (c HealthChange) Judge(before *ent.WebhookEndpoint) HealthChange {
	if c.Trigger == Fail {
		c.Reason = disableReason(before, c.Failure, c.At)
	}
	return c
}

// HealthWrites are the compare-and-swap writes of the endpoint's health (ADR 0109), one for each
// trigger that moves it: the machine hands the fired trigger's write the state the move leaves and
// the one it enters, the same for an internal transition. Their Read is not called, since the machine
// reads the state of before. A caller sets the writes of the triggers it fires; RateLimit moves
// nothing and has none.
type HealthWrites struct {
	Succeed, Fail, Enable, Disable lifecycle.Storage[HealthState]
}

func healthState(e *ent.WebhookEndpoint) HealthState {
	if e.DisabledAt != nil {
		return Disabled
	}
	if h := HealthOf(e); h.ConsecutiveFailures != nil && *h.ConsecutiveFailures > 0 {
		return Failing
	}
	return Healthy
}

// HealthMachine configures one change, judged (Judge) against an endpoint freshly loaded with its
// health (withHealth). Fire change.Trigger once, within the transaction that owns writes. Internal
// transitions explicitly invoke the write: stateless does not invoke its external storage mutator for
// them.
func HealthMachine(before *ent.WebhookEndpoint, change HealthChange, writes HealthWrites) *stateless.StateMachine {
	current := healthState(before)
	var write lifecycle.Storage[HealthState] // the fired trigger's, chosen with its moves below
	persist := func(ctx context.Context, to HealthState) (bool, error) {
		swapped, err := write.Write(ctx, current, to)
		if err == nil && swapped {
			current = to
		}
		return swapped, err
	}
	m := lifecycle.New(lifecycle.Storage[HealthState]{
		Read: func(context.Context) (HealthState, error) { return current, nil },
		Write: func(ctx context.Context, _, to HealthState) (bool, error) {
			return persist(ctx, to)
		},
	})
	internal := func(ctx context.Context, _ ...any) error {
		swapped, err := persist(ctx, current)
		if err != nil {
			return err
		}
		if !swapped {
			return lifecycle.ErrInvalidTransition
		}
		return nil
	}
	when := func(allowed bool) stateless.GuardFunc {
		return func(context.Context, ...any) bool { return allowed }
	}
	healthy, failing, disabled := m.Configure(Healthy), m.Configure(Failing), m.Configure(Disabled)
	switch change.Trigger {
	case Succeed:
		write = writes.Succeed
		healthy.InternalTransition(Succeed, internal)
		failing.Permit(Succeed, Healthy)
		disabled.Ignore(Succeed)
	case Fail:
		write = writes.Fail
		retires := change.Reason != ""
		valid := when(change.Failure != nil)
		healthy.Permit(Fail, Disabled, valid, when(retires))
		healthy.Permit(Fail, Failing, valid, when(!retires))
		failing.Permit(Fail, Disabled, valid, when(retires))
		failing.InternalTransition(Fail, internal, valid, when(!retires))
		disabled.Ignore(Fail)
	case RateLimit:
		healthy.Ignore(RateLimit)
		failing.Ignore(RateLimit)
		disabled.Ignore(RateLimit)
	case Enable:
		write = writes.Enable
		healthy.InternalTransition(Enable, internal)
		failing.Permit(Enable, Healthy)
		disabled.Permit(Enable, Healthy)
	case Disable:
		write = writes.Disable
		healthy.Permit(Disable, Disabled)
		failing.Permit(Disable, Disabled)
		// A repeated owner disable may edit the URL/filter, but preserves its moment and cause.
		disabled.InternalTransition(Disable, internal)
	}
	return m
}

// disableReason decides from the current run plus this next failure, never from the snapshot
// that preceded the HTTP request. A 410 retires immediately; otherwise both bounds must hold.
// It is empty when the failure does not retire the endpoint.
func disableReason(e *ent.WebhookEndpoint, failure *webhook.DeliveryError, now time.Time) webhookendpoint.DisabledReason {
	if failure == nil {
		return ""
	}
	if failure.Kind == webhook.KindHTTPStatus && failure.Status == http.StatusGone {
		return webhookendpoint.DisabledReasonGone
	}
	h := HealthOf(e)
	failures := 1
	if h.ConsecutiveFailures != nil {
		failures += *h.ConsecutiveFailures
	}
	if failures >= DisableFailures && h.FailingSince != nil && now.Sub(*h.FailingSince) >= DisableWindow {
		return webhookendpoint.DisabledReasonPersistentFailure
	}
	return ""
}
