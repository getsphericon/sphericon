package webhookendpoints

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// An endpoint disables on 410, or when a failure run reaches both bounds (ADR 0039).
const (
	DisableFailures = 20
	DisableWindow   = 2 * time.Hour
)

// DeliverInput is one attempt at a queued delivery: which delivery to send, whose event and body
// the module reads from the kept delivery (ADR 0345), and the queue's attempt data.
type DeliverInput struct {
	DeliveryID string
	Attempt    jobrun.Attempt
}

// Deliver makes one attempt at a queued delivery to the endpoint of the id, read in s (one deleted
// since the delivery was queued drops it), through the module's HTTP client: it sends the signed body, records the outcome on the endpoint's health
// (RecordDelivery, which may disable it and tell its owners) and decides what the job does next by
// the Subscription policy. A disabled endpoint receives nothing. A receiver that never lets up
// cancels the delivery; the last attempt's failure is left to end the job as exhausted.
func (m *Module) Deliver(ctx context.Context, s *ent.Scoped, id int64, in DeliverInput) jobrun.Outcome {
	sent, ok, err := m.sendKept(ctx, s, id, in.DeliveryID, m.receivers.Call)
	if err != nil || !ok {
		return jobrun.Outcome{Err: err}
	}
	// An interrupted send says nothing of the endpoint.
	if interrupted, cause := jobrun.Interrupted(ctx, sent.err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	// A delivery held back was not sent: there is no attempt to record. One given up while it is held is
	// recorded with the refusal it was held for, or nothing would tell the owner that it was lost.
	if held, ok := errors.AsType[*httpcall.HeldError](sent.err); ok {
		decision := httpcall.Subscription.Decide(sent.err, in.Attempt, m.now())
		if decision.Outcome != httpcall.GiveUp {
			return decision.JobOutcome(sent.err)
		}
		sent.result = TestResult{Kind: held.Refusal.Kind, Status: held.Refusal.Status}
	}
	if err := m.recordDelivery(ctx, s, sent.endpoint, sent.err, func(ts *ent.Scoped) error {
		return m.saveAttempt(ctx, ts, saved{endpoint: id, deliveryID: sent.delivery.DeliveryID, eventType: sent.delivery.EventType, origin: webhookattemptorigin.Schedule, result: sent.result})
	}); err != nil {
		return jobrun.Outcome{Err: err}
	}
	if sent.err == nil {
		return jobrun.Outcome{}
	}
	return httpcall.Subscription.Decide(sent.err, in.Attempt, m.now()).JobOutcome(sent.err)
}

// sentDelivery is a kept delivery after its send: the endpoint as loaded before it, the delivery,
// what the receiver answered, and the error of a send that did not get a 2xx.
type sentDelivery struct {
	endpoint *ent.WebhookEndpoint
	delivery *ent.WebhookDelivery
	result   TestResult
	err      error
}

// caller makes the call send to a receiver: httpcall.Receivers.Call, which may hold it back, or
// callAtOnce.
type caller func(ctx context.Context, to httpcall.Receiver, send func(context.Context) error) error

// callAtOnce makes the call whatever the receiver asked of the queued deliveries.
func callAtOnce(ctx context.Context, _ httpcall.Receiver, send func(context.Context) error) error {
	return send(ctx)
}

// sendKept sends the kept delivery of the id by call to the endpoint of id, read in s, and reports false
// when nothing goes out: the endpoint was deleted or disabled since the delivery was queued, the
// delivery is gone (erased with its Contact or aged out), or it is a Suppression change or an Audit
// entry the endpoint's filter no longer selects (an endpoint can change its filter and its URL after
// fan-out, and Authority judges only the filter it is left with, so the explicit subscription is
// checked again before a kept one goes to the endpoint's current URL).
func (m *Module) sendKept(ctx context.Context, s *ent.Scoped, id int64, deliveryID string, call caller) (sentDelivery, bool, error) {
	e, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return sentDelivery{}, false, nil
	}
	if err != nil {
		return sentDelivery{}, false, err
	}
	kept, err := m.keptDelivery(ctx, s, id, deliveryID)
	if ent.IsNotFound(err) {
		return sentDelivery{}, false, nil
	}
	if err != nil {
		return sentDelivery{}, false, err
	}
	if needsAuthority(kept.EventType) && !receives(e.EventTypes, events.WebhookDelivery{Name: kept.EventType, Explicit: true}) {
		return sentDelivery{}, false, nil
	}
	// The endpoint was disabled since the delivery was queued.
	if e.DisabledAt != nil {
		return sentDelivery{}, false, nil
	}
	secret, previous, err := m.secretsOf(e)
	if err != nil {
		return sentDelivery{}, false, err
	}
	var res TestResult
	sendErr := call(ctx, httpcall.Receiver{WorkspaceID: s.WorkspaceID(), URL: e.URL}, func(ctx context.Context) error {
		var err error
		res, err = m.send(ctx, e, secret, previous, kept.DeliveryID, kept.Body)
		return err
	})
	return sentDelivery{endpoint: e, delivery: kept, result: res, err: sendErr}, true, nil
}

// RecordDelivery applies an outcome to the current failure run, in commit order, at the Instance
// clock's now. e is the
// snapshot loaded before the HTTP request: only its id and reset generation are authoritative
// here. Results from before a manual enable, or for a disabled/deleted endpoint, are stale. The
// failure run is written beside the endpoint (ADR 0168), so a delivery leaves the endpoint's row,
// and its revision, as they were; automatic disabling writes the row. Health writes, automatic
// disabling, its audit and notification event commit together.
func (m *Module) RecordDelivery(ctx context.Context, s *ent.Scoped, e *ent.WebhookEndpoint, sendErr error) error {
	return m.recordDelivery(ctx, s, e, sendErr, nil)
}

// A retiring run must take the Workspace lock before its first write, so it restarts in a locked transaction.
var errDisableNeedsLock = errors.New("webhook disable needs the workspace lock")

func (m *Module) recordDelivery(ctx context.Context, s *ent.Scoped, e *ent.WebhookEndpoint, sendErr error, saveAttempt func(*ent.Scoped) error) error {
	outcome := HealthChange{Trigger: Succeed, At: m.now()}
	if sendErr != nil {
		failure, ok := errors.AsType[*webhook.DeliveryError](sendErr)
		if !ok {
			return nil // not a delivery outcome (for example, an unusable secret)
		}
		outcome.Failure = failure
		outcome.Trigger = Fail
		if webhook.RateLimited(sendErr) != nil {
			outcome.Trigger = RateLimit
		}
	}
	record := func(ts *ent.Scoped, locked bool) error {
		before, err := withHealth(ctx, ts, e.ID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		change := outcome.Judge(before)
		stale := generation(before) != generation(e) || before.DisabledAt != nil
		if !locked && !stale && change.Reason != "" {
			return errDisableNeedsLock
		}
		if saveAttempt != nil {
			if err := saveAttempt(ts); err != nil {
				return err
			}
		}
		if stale {
			return nil
		}
		machine := HealthMachine(before, change, m.deliveryWrites(ts, before, change))
		return machine.FireCtx(ctx, change.Trigger)
	}
	s = events.Unaudited(s)
	return retryHealth(ctx, func() error {
		err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
			return record(ts, false)
		})
		if !errors.Is(err, errDisableNeedsLock) {
			return err
		}
		return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
			return record(l.Scope(), true)
		})
	})
}

// deliveryWrites are the health writes of a delivery outcome, joining RecordDelivery's transaction:
// each is the conditional write of the run, held only while the endpoint is as the delivery read it.
func (m *Module) deliveryWrites(ts *ent.Scoped, before *ent.WebhookEndpoint, change HealthChange) HealthWrites {
	run := func() *ent.WebhookEndpointHealthScopedUpdate {
		return ts.WebhookEndpointHealth().Update().Where(deliveredRunOf(before)...)
	}
	return HealthWrites{
		Succeed: lifecycle.Storage[HealthState]{Write: func(ctx context.Context, from, to HealthState) (bool, error) {
			if from == to {
				// A healthy endpoint stays healthy, with nothing to record: the run is checked, not
				// written, as a write that changes nothing would only move the moment of the last write.
				err := keepRun(ctx, ts, before)
				return err == nil, err
			}
			u := run()
			clearFailures(u)
			err := swapRun(ctx, u)
			return err == nil, err
		}},
		// A failure extends the run; one that moves the endpoint to Disabled then retires it,
		// conditional on the endpoint as loaded, with its audited write and the publication of its
		// notification event.
		Fail: lifecycle.Storage[HealthState]{Write: func(ctx context.Context, _, to HealthState) (bool, error) {
			u := run().AddConsecutiveFailures(1).SetLastErrorKind(change.Failure.Kind).SetLastFailureAt(change.At)
			if HealthOf(before).FailingSince == nil {
				u.SetFailingSince(change.At)
			}
			if change.Failure.Kind == webhookerror.HTTPStatus {
				u.SetLastErrorStatus(change.Failure.Status)
			} else {
				u.ClearLastErrorStatus()
			}
			if err := swapRun(ctx, u); err != nil {
				return false, err
			}
			if to != Disabled {
				return true, nil
			}
			sys := m.bus.Act(ts, events.Actor{Kind: events.ActorSystem})
			// Audit only the disable, not the preceding data-plane failure counters.
			err := sys.WebhookEndpoint().UpdateOneID(before.ID).
				Where(atHealth(before)...).
				SetDisabledAt(change.At).SetDisabledReason(change.Reason).Exec(ctx)
			if ent.IsNotFound(err) {
				return false, errHealthConflict
			}
			if err != nil {
				return false, err
			}
			err = m.bus.PublishIn(ctx, ts, &orchestrationevents.WebhookEndpointDisabled{
				WorkspaceID: before.WorkspaceID, EndpointID: before.ID,
				Origin: originOf(before.URL), Reason: publishedReasons[change.Reason],
				Failures: DisableFailures, Window: DisableWindow,
			})
			return err == nil, err
		}},
	}
}

// publishedReasons is the reason a disabled endpoint's event names for each the delivery sets.
var publishedReasons = map[webhookdisabled.Reason]orchestrationevents.WebhookDisabledReason{
	webhookdisabled.ReasonGone:              orchestrationevents.WebhookDisabledGone,
	webhookdisabled.ReasonPersistentFailure: orchestrationevents.WebhookDisabledPersistentFailure,
}

// originOf keeps scheme and host of an endpoint URL for a mail: path and query may carry a secret.
func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
}
