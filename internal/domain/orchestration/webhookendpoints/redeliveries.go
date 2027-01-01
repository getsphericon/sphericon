package webhookendpoints

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
)

var (
	// ErrDeliveryNotFound: no such delivery is kept for the endpoint, as one aged out or erased with
	// its Contact is not (a 404).
	ErrDeliveryNotFound = validation.NotFound("webhooks: webhook delivery not found", i18n.ErrorsWebhookDeliveryNotFound)
	// ErrEndpointDisabled: a Redelivery to a disabled endpoint; it is enabled first, on purpose.
	ErrEndpointDisabled = validation.Conflict("webhooks: the webhook endpoint is disabled", i18n.ErrorsWebhookEndpointDisabled).Coded(validation.CodeWebhookEndpointDisabled)
)

// RedeliverArgs is the sending again of a kept delivery (ADR 0345). It is one attempt at the
// receiver: the job follows no retry schedule of the receiver's failures, and its owner decides when
// to try again. Held back by the gate, it is put off with the attempt unspent (ADR 0418). It does
// retry an error of ours (the database, an unusable secret) that stopped it before an attempt was
// made, a few times. The args hold no body, which is read from the kept delivery.
type RedeliverArgs struct {
	jobkind.Workspace

	EndpointID int64  `json:"endpoint_id"`
	DeliveryID string `json:"delivery_id"`
	// RequestedAt is when it was asked for, on the Instance clock: the retry horizon of a held
	// Redelivery runs from then, however long ago the delivery was kept.
	RequestedAt time.Time `json:"requested_at"`
	// Generation is the endpoint's health generation when a Requeue queued the job again, 0 before, so
	// that the same Requeue does not take it twice.
	Generation int64 `json:"generation,omitempty"`
}

// Kind identifies the job in River.
func (RedeliverArgs) Kind() string { return "redeliver_webhook" }

// redeliverMaxAttempts bounds the retries of an error of ours, which a receiver's answer never
// causes.
const redeliverMaxAttempts = 5

// InsertOpts queues the job with the deliveries, before which it runs: it has river's first priority.
func (RedeliverArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: jobkind.QueueWebhooks, MaxAttempts: redeliverMaxAttempts}
}

// RequestRedelivery queues the sending again of the kept delivery of the id to the endpoint of id.
// An unknown endpoint is ErrNotFound, a disabled one ErrEndpointDisabled, and a delivery not kept
// (past Retention, or erased with its Contact) ErrDeliveryNotFound. Any kept delivery can
// be sent again, whether it was delivered or given up.
func (m *Module) RequestRedelivery(ctx context.Context, s *scoped.Scoped, id int64, deliveryID string) error {
	e, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	if e.DisabledAt != nil {
		return ErrEndpointDisabled
	}
	if _, err := m.keptDelivery(ctx, s, id, deliveryID); err != nil {
		return db.NotFoundAs(err, ErrDeliveryNotFound)
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, RedeliverArgs{WorkspaceID: s.WorkspaceID(), EndpointID: id, DeliveryID: deliveryID, RequestedAt: m.now()}, nil)
	})
}

func (m *Module) keptDelivery(ctx context.Context, s *scoped.Scoped, id int64, deliveryID string) (*ent.WebhookDelivery, error) {
	return s.WebhookDelivery().Query().Where(
		webhookdelivery.WebhookEndpointID(id), webhookdelivery.DeliveryID(deliveryID),
		webhookdelivery.CreatedAtGTE(m.now().Add(-Retention)),
	).Only(ctx)
}

// callAhead makes the call of a Redelivery through the gate, ahead of the deliveries that a pause holds
// (httpcall.Endpoint). The delivery may be of any age.
func (m *Module) callAhead(ctx context.Context, to httpcall.Receiver, endpoint httpcall.Endpoint, _ *ent.WebhookDelivery, send func(context.Context) error) error {
	endpoint.Ahead = true
	return m.receivers.CallFor(ctx, to, endpoint, send)
}

// Redeliver makes the one attempt of a queued Redelivery: the kept body with the delivery's
// `webhook-id`, signed now, recorded as an attempt of origin redelivery. The attempt follows no
// retry schedule and leaves the endpoint's failure run as it is: whatever the receiver answers is
// the attempt, and the job is done. A refusal that asks for a pause stores it. While the gate holds the
// call back the job waits, and records nothing; one still held for a pause at the retry horizon,
// counted from in.Attempt.CreatedAt, is given up with the refusal as its attempt. An error of ours
// before the attempt (not a delivery outcome, such as an unusable secret) is returned, so the job is
// retried. An endpoint disabled since the request leaves the delivery to its next enable
// (parkRedelivery). One deleted, or a delivery gone, since the request sends nothing.
func (m *Module) Redeliver(ctx context.Context, s *scoped.Scoped, id int64, in DeliverInput) jobrun.Outcome {
	for {
		sent, err := m.sendKept(ctx, s, id, in.DeliveryID, m.callAhead)
		if err != nil {
			return jobrun.Outcome{Err: err}
		}
		switch sent.reached {
		case called:
			return m.endRedelivery(ctx, s, sent, in.Attempt)
		case gone, unselected:
			return jobrun.Outcome{}
		case disabled:
			parked, err := m.parkRedelivery(ctx, s, id, in.DeliveryID)
			if err != nil || parked {
				return jobrun.Outcome{Err: err}
			}
			// The endpoint was enabled since it was read, so the Redelivery is sent.
		}
	}
}

// endRedelivery records the attempt of a Redelivery that was made or given up, and says what its job does
// next.
func (m *Module) endRedelivery(ctx context.Context, s *scoped.Scoped, sent sentDelivery, attempt jobrun.Attempt) jobrun.Outcome {
	var done jobrun.Outcome
	if held, ok := errors.AsType[*httpcall.HeldError](sent.err); ok {
		decision := httpcall.Subscription.Decide(sent.err, attempt, m.now())
		done = decision.JobOutcome(sent.err)
		if decision.Outcome != httpcall.GiveUp {
			return done
		}
		sent.result = refusalOf(held)
	}
	if sent.err != nil && sent.result.Kind == "" {
		return jobrun.Outcome{Err: sent.err}
	}
	if err := m.recordRedelivery(ctx, s, sent); err != nil {
		return jobrun.Outcome{Err: err}
	}
	return done
}

// recordRedelivery records the attempt of a Redelivery, with the pause its refusal asks for.
func (m *Module) recordRedelivery(ctx context.Context, s *scoped.Scoped, sent sentDelivery) error {
	save := func(ts *scoped.Scoped) error {
		return m.saveAttempts(ctx, ts, sent.attempt(webhookattemptorigin.Redelivery))
	}
	now := m.now()
	until := pauseAsked(sent.err, now)
	failure, ok := errors.AsType[*webhook.DeliveryError](sent.err)
	if until.IsZero() || !ok {
		return m.bus.WithinScopedTx(ctx, s, save)
	}
	// RateLimit writes the pause alone, whatever the status of the refusal.
	return m.applyHealth(ctx, s, sent.endpoint, HealthChange{Trigger: RateLimit, Failure: failure, At: now, PausedUntil: until}, save)
}
