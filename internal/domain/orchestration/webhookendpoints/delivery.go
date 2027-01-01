package webhookendpoints

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// An endpoint disables on 410, or when a failure run reaches both bounds (ADR 0039).
const (
	DisableFailures = 20
	DisableWindow   = 2 * time.Hour
)

// DeliverArgs is the sending of a kept delivery to its endpoint. river retries on error, so a receiver
// may see duplicates: DeliveryID lets it drop them. It is unique on the endpoint, the delivery and the
// generation, so the deliveries a retried dispatch queues again are the ones already queued.
type DeliverArgs struct {
	jobkind.Workspace

	EndpointID int64 `json:"endpoint_id" river:"unique"`
	// DeliveryID names the kept Webhook delivery (ADR 0345): the event type and the signed body
	// are read from it, so the args hold no personal data.
	DeliveryID string `json:"delivery_id" river:"unique"`
	// Generation tells the job a Requeue queues from the ones before it (ADR 0418), which river still
	// counts when they are completed: it is the endpoint's health generation at that time, and 0 for the
	// job queued with the delivery, whatever the endpoint's is, so that a retried dispatch meets it.
	Generation int64 `json:"generation,omitempty" river:"unique"`
}

// Kind identifies the job in River.
func (DeliverArgs) Kind() string { return "deliver_webhook" }

// InsertOpts queues the job with the deliveries, for the retry schedule of a hook. It stands behind a
// Redelivery, which has river's first priority.
func (DeliverArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       jobkind.QueueWebhooks,
		MaxAttempts: webhook.HookMaxAttempts(),
		Priority:    deliveryPriority,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// deliveryPriority is river's second: what a person asked for runs first.
const deliveryPriority = 2

// DeliverInput is one attempt at a queued delivery: which delivery to send, whose event and body
// the module reads from the kept delivery (ADR 0345), and the queue's attempt data. When the job was
// queued is not read: the retry horizon runs from when the delivery was kept.
type DeliverInput struct {
	DeliveryID string
	Attempt    jobrun.Attempt
}

// Deliver makes one attempt at a queued delivery to the endpoint of the id, read in s (one deleted
// since the delivery was queued drops it), through the module's HTTP client: it sends the signed body, records the outcome on the endpoint's health
// (RecordDelivery, which may disable it and tell its owners) and decides what the job does next by
// the Subscription policy. A disabled endpoint receives nothing: the delivery is parked for it, and the
// job ends. A delivery is given up once the retry horizon has passed since it was kept; the last
// attempt's failure is left to end the job as exhausted.
func (m *Module) Deliver(ctx context.Context, s *scoped.Scoped, id int64, in DeliverInput) jobrun.Outcome {
	for {
		sent, err := m.sendKept(ctx, s, id, in.DeliveryID, m.callInTime)
		if err != nil {
			return jobrun.Outcome{Err: err}
		}
		switch sent.reached {
		case called:
			return m.endTurn(ctx, s, id, sent, in.Attempt)
		case gone:
			return jobrun.Outcome{}
		case unselected:
			return jobrun.Outcome{Err: m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
				return moveKept(ctx, ts, id, settle, in.DeliveryID)
			})}
		case disabled:
			parked, err := m.park(ctx, s, id, in.DeliveryID)
			if err != nil || parked {
				return jobrun.Outcome{Err: err}
			}
			// The endpoint was enabled since it was read, so the delivery has its turn.
		}
	}
}

// endTurn records how the turn of a delivery ended and says what its job does next.
func (m *Module) endTurn(ctx context.Context, s *scoped.Scoped, id int64, sent sentDelivery, attempt jobrun.Attempt) jobrun.Outcome {
	// An interrupted send says nothing of the endpoint.
	if interrupted, cause := jobrun.Interrupted(ctx, sent.err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	if errors.Is(sent.err, errExpired) {
		if err := m.expire(ctx, s, id, sent.delivery); err != nil {
			return jobrun.Outcome{Err: err}
		}
		return jobrun.Outcome{Cancel: sent.err}
	}
	if sent.err == nil {
		return jobrun.Outcome{Err: m.recordTurn(ctx, s, id, sent, settle)}
	}
	attempt.CreatedAt = sent.delivery.CreatedAt
	decision := httpcall.Subscription.Decide(sent.err, attempt, m.now())
	// A delivery held back was not sent: there is no attempt to record. One given up while it is held is
	// recorded with the refusal it was held for, or nothing would tell the owner that it was lost.
	if held, ok := errors.AsType[*httpcall.HeldError](sent.err); ok {
		if decision.Outcome != httpcall.GiveUp {
			return decision.JobOutcome(sent.err)
		}
		sent.result = refusalOf(held)
	}
	next := settle
	if decision.Outcome == httpcall.Wait {
		next = delay
	}
	if err := m.recordTurn(ctx, s, id, sent, next); err != nil {
		return jobrun.Outcome{Err: err}
	}
	return decision.JobOutcome(sent.err)
}

// recordTurn records the outcome of a turn on the endpoint's health, with its attempt and what the
// delivery waits for from now on.
func (m *Module) recordTurn(ctx context.Context, s *scoped.Scoped, id int64, sent sentDelivery, next waitTrigger) error {
	return m.recordDelivery(ctx, s, sent.endpoint, sent.err, func(ts *scoped.Scoped) error {
		if err := m.saveAttempts(ctx, ts, sent.attempt(webhookattemptorigin.Schedule)); err != nil {
			return err
		}
		return moveKept(ctx, ts, id, next, sent.delivery.DeliveryID)
	})
}

// reach is how far the send of a kept delivery got.
type reach string

const (
	// called: the delivery was handed to its caller, which sent it or held it back.
	called reach = "called"
	// gone: the endpoint was deleted, or the delivery is not kept any more (erased with its Contact or
	// aged out).
	gone reach = "gone"
	// disabled: the endpoint is disabled.
	disabled reach = "disabled"
	// unselected: the endpoint's filter no longer selects the event.
	unselected reach = "unselected"
)

// sentDelivery is a kept delivery after its send. The other fields are set only when it was called: the
// endpoint as loaded before it, the delivery, what the receiver answered, and the error of a send that
// did not get a 2xx.
type sentDelivery struct {
	reached  reach
	endpoint *ent.WebhookEndpoint
	delivery *ent.WebhookDelivery
	result   TestResult
	err      error
}

// attempt is the send as an attempt to record.
func (d sentDelivery) attempt(origin webhookattemptorigin.Origin) saved {
	return saved{endpoint: d.endpoint.ID, deliveryID: d.delivery.DeliveryID, eventType: d.delivery.EventType, origin: origin, result: d.result}
}

// refusalOf is the result of a call given up while a pause held it: the refusal it was held for.
func refusalOf(held *httpcall.HeldError) TestResult {
	return TestResult{Kind: held.Refusal.Kind, Status: held.Refusal.Status}
}

// caller makes the call send of a kept delivery to a receiver, or holds it back: callInTime, or
// callAhead for a Redelivery.
type caller func(ctx context.Context, to httpcall.Receiver, endpoint httpcall.Endpoint, kept *ent.WebhookDelivery, send func(context.Context) error) error

// errExpired is a delivery whose turn came past the retry horizon: no request was made.
var errExpired = errors.New("webhooks: the delivery waited for the whole retry horizon")

// callInTime makes the call when the gate lets it through (httpcall.Receivers) and the delivery is not
// past the retry horizon by then. The gate comes first, so that a delivery given up during a pause is
// given up for the refusal.
func (m *Module) callInTime(ctx context.Context, to httpcall.Receiver, endpoint httpcall.Endpoint, kept *ent.WebhookDelivery, send func(context.Context) error) error {
	return m.receivers.CallFor(ctx, to, endpoint, func(ctx context.Context) error {
		if m.pastHorizon(kept) {
			return errExpired
		}
		return send(ctx)
	})
}

// sendKept sends the kept delivery of the id by call to the endpoint of id, read in s, and says how far
// it got. A Suppression change or an Audit entry the endpoint's filter no longer selects does not go out:
// an endpoint can change its filter and its URL after fan-out, and Authority judges only the filter it is
// left with, so the explicit subscription is checked again before a kept one goes to the endpoint's
// current URL.
func (m *Module) sendKept(ctx context.Context, s *scoped.Scoped, id int64, deliveryID string, call caller) (sentDelivery, error) {
	e, sharing, err := withSharing(ctx, s, id)
	if err != nil {
		return sentDelivery{}, err
	}
	if e == nil {
		return sentDelivery{reached: gone}, nil
	}
	if !IsEnabled(e) {
		return sentDelivery{reached: disabled}, nil
	}
	kept, err := m.keptDelivery(ctx, s, id, deliveryID)
	if ent.IsNotFound(err) {
		return sentDelivery{reached: gone}, nil
	}
	if err != nil {
		return sentDelivery{}, err
	}
	if needsAuthority(kept.EventType) && !receives(e.EventTypes, events.WebhookDelivery{Name: kept.EventType, Explicit: true}) {
		return sentDelivery{reached: unselected}, nil
	}
	var res TestResult
	sendErr := call(ctx, httpcall.Receiver{WorkspaceID: s.WorkspaceID(), URL: e.URL}, gateEndpoint(e, sharing), kept, func(ctx context.Context) error {
		secret, previous, err := m.secretsOf(e)
		if err != nil {
			return err
		}
		res, err = m.send(ctx, e, secret, previous, kept.DeliveryID, kept.Body)
		return err
	})
	return sentDelivery{reached: called, endpoint: e, delivery: kept, result: res, err: sendErr}, nil
}

// RecordDelivery applies an outcome to the current failure run, in commit order, at the Instance
// clock's now. e is the
// snapshot loaded before the HTTP request: only its id and reset generation are authoritative
// here. Results from before a manual enable, or for a disabled/deleted endpoint, are stale. The
// failure run is written beside the endpoint (ADR 0168), so a delivery leaves the endpoint's row,
// and its revision, as they were; automatic disabling writes the row. Health writes, automatic
// disabling, its audit and notification event commit together.
func (m *Module) RecordDelivery(ctx context.Context, s *scoped.Scoped, e *ent.WebhookEndpoint, sendErr error) error {
	return m.recordDelivery(ctx, s, e, sendErr, nil)
}

// A retiring run must take the Workspace lock before its first write, so it restarts in a locked transaction.
var errDisableNeedsLock = errors.New("webhook disable needs the workspace lock")

func (m *Module) recordDelivery(ctx context.Context, s *scoped.Scoped, e *ent.WebhookEndpoint, sendErr error, saveAttempt func(*scoped.Scoped) error) error {
	outcome := HealthChange{Trigger: Succeed, At: m.now()}
	if sendErr != nil {
		failure, ok := errors.AsType[*webhook.DeliveryError](sendErr)
		if !ok {
			return nil // not a delivery outcome (for example, an unusable secret)
		}
		outcome.Failure = failure
		outcome.Trigger = Fail
		outcome.PausedUntil = pauseAsked(sendErr, outcome.At)
		// A delivery given up while it was held was refused by nobody just now: neither a failure of the
		// endpoint nor a new pause.
		if _, held := errors.AsType[*httpcall.HeldError](sendErr); held || webhook.RateLimited(sendErr) != nil {
			outcome.Trigger = RateLimit
		}
	}
	return m.applyHealth(ctx, s, e, outcome, saveAttempt)
}

// applyHealth writes what outcome changes on the health of the endpoint loaded as e, with the attempt
// saveAttempt records, in one transaction.
func (m *Module) applyHealth(ctx context.Context, s *scoped.Scoped, e *ent.WebhookEndpoint, outcome HealthChange, saveAttempt func(*scoped.Scoped) error) error {
	record := func(ts *scoped.Scoped, locked bool) error {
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
		err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			return record(ts, false)
		})
		if !errors.Is(err, errDisableNeedsLock) {
			return err
		}
		return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
			return record(l.Scope(), true)
		})
	})
}

// deliveryWrites are the health writes of a delivery outcome, joining RecordDelivery's transaction:
// each is the conditional write of the run, held only while the endpoint is as the delivery read it.
func (m *Module) deliveryWrites(ts *scoped.Scoped, before *ent.WebhookEndpoint, change HealthChange) HealthWrites {
	run := func() *scoped.WebhookEndpointHealthScopedUpdate {
		return ts.WebhookEndpointHealth().Update().Where(deliveredRunOf(before)...)
	}
	return HealthWrites{
		RateLimit: lifecycle.Storage[HealthState]{Write: func(ctx context.Context, _, _ HealthState) (bool, error) {
			u := run()
			if !storePause(u, before, change) {
				return true, nil
			}
			err := swapRun(ctx, u)
			return err == nil, err
		}},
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
			storePause(u, before, change) // a 503 that asked for a pause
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
