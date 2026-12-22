package webhookendpoints

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AttemptOutcome is whether an attempt got the receiver's 2xx answer. An attempt that failed
// names its kind, so the outcome is read from it and stored nowhere.
type AttemptOutcome string

const (
	AttemptDelivered AttemptOutcome = "delivered"
	AttemptFailed    AttemptOutcome = "failed"
)

// Attempts lists the attempts made to one endpoint within their retention, newest first by id, of
// the outcome when one is given (ADR 0345). An unknown endpoint is ErrNotFound.
func (m *Module) Attempts(ctx context.Context, s *ent.Scoped, id int64, outcome *AttemptOutcome, p pagination.Params) (pagination.Page[*ent.WebhookAttempt], error) {
	known, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Exist(ctx)
	if err != nil {
		return pagination.Page[*ent.WebhookAttempt]{}, err
	}
	if !known {
		return pagination.Page[*ent.WebhookAttempt]{}, ErrNotFound
	}
	q := s.WebhookAttempt().Query().Where(webhookattempt.WebhookEndpointID(id), m.keptAttempt())
	if outcome != nil {
		q.Where(outcomeOf(*outcome))
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(webhookattempt.FieldID)))
}

// Attempt reads one attempt within its retention. One older, or unknown, is ErrAttemptNotFound.
func (m *Module) Attempt(ctx context.Context, s *ent.Scoped, id int64) (*ent.WebhookAttempt, error) {
	a, err := s.WebhookAttempt().Query().Where(webhookattempt.ID(id), m.keptAttempt()).Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrAttemptNotFound)
	}
	return a, nil
}

// keptAttempt is the attempts still within their retention; the prune job deletes the rest.
func (m *Module) keptAttempt() predicate.WebhookAttempt {
	return webhookattempt.CreatedAtGTE(m.now().Add(-events.WebhookAttemptRetention))
}

func outcomeOf(o AttemptOutcome) predicate.WebhookAttempt {
	if o == AttemptFailed {
		return webhookattempt.ErrorKindNotNil()
	}
	return webhookattempt.ErrorKindIsNil()
}
