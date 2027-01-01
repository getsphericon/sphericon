package webhookendpoints

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptoutcome"
)

// AttemptsInput says which attempts of an endpoint to list.
type AttemptsInput struct {
	// Outcome keeps the attempts of that outcome; nil lists them all.
	Outcome *webhookattemptoutcome.Outcome
	Page    pagination.Params
}

// Attempts lists the attempts made to one endpoint within their retention, newest first by id, of
// the outcome when one is given (ADR 0345). An unknown endpoint is ErrNotFound.
func (m *Module) Attempts(ctx context.Context, s *scoped.Scoped, id int64, in AttemptsInput) (pagination.Page[*ent.WebhookAttempt], error) {
	known, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Exist(ctx)
	if err != nil {
		return pagination.Page[*ent.WebhookAttempt]{}, err
	}
	if !known {
		return pagination.Page[*ent.WebhookAttempt]{}, ErrNotFound
	}
	q := s.WebhookAttempt().Query().Where(webhookattempt.WebhookEndpointID(id), m.keptAttempt())
	if in.Outcome != nil {
		q.Where(outcomeOf(*in.Outcome))
	}
	return pagination.List(ctx, in.Page, q.Order(ent.Desc(webhookattempt.FieldID)))
}

// Attempt reads one attempt within its retention. One older, or unknown, is ErrAttemptNotFound.
func (m *Module) Attempt(ctx context.Context, s *scoped.Scoped, id int64) (*ent.WebhookAttempt, error) {
	a, err := s.WebhookAttempt().Query().Where(webhookattempt.ID(id), m.keptAttempt()).Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrAttemptNotFound)
	}
	return a, nil
}

// keptAttempt is the attempts still within their retention; the prune job deletes the rest.
func (m *Module) keptAttempt() predicate.WebhookAttempt {
	return webhookattempt.CreatedAtGTE(m.now().Add(-Retention))
}

// outcomeOf is the attempts of an outcome: a failed one has its failure kind, as
// webhookattemptoutcome.Of reads it.
func outcomeOf(o webhookattemptoutcome.Outcome) predicate.WebhookAttempt {
	switch o {
	case webhookattemptoutcome.Failed:
		return webhookattempt.ErrorKindNotNil()
	case webhookattemptoutcome.Delivered:
		return webhookattempt.ErrorKindIsNil()
	}
	panic("webhooks: unknown attempt outcome " + string(o))
}

// PruneAttempts deletes the Webhook attempts of every Workspace kept past Retention, a batch at a
// time, and returns how many it deleted: a diagnostic record, which states no fact.
func (m *Module) PruneAttempts(ctx context.Context, unscoped *scoped.Unscoped, batchSize int) (int, error) {
	batch := db.BatchBy(batchSize, webhookattempt.FieldCreatedAt, webhookattempt.CreatedAtLT(m.now().Add(-Retention)))
	deleted, err := drain.Batches(batchSize, func() (int, error) {
		return unscoped.WebhookAttempt.Delete().Where(batch).Exec(ctx)
	})
	if err != nil {
		return deleted, fmt.Errorf("delete webhook attempts batch: %w", err)
	}
	return deleted, nil
}
