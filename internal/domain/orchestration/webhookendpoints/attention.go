package webhookendpoints

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookwait"
)

// Disabled reads the Workspace's Webhook endpoints that are turned off, by a person or by their
// deliveries: what of them Needs attention (ADR 0102).
func (m *Module) Disabled(ctx context.Context, s *scoped.Scoped) ([]*ent.WebhookEndpoint, error) {
	return s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtNotNil()).All(ctx)
}

// Late is an enabled endpoint with a delivery that waits for its turn for longer than it should.
type Late struct {
	Endpoint *ent.WebhookEndpoint
	// Since is when the oldest of its waiting deliveries was kept.
	Since time.Time
}

// Late returns the enabled endpoints with a delivery that waits for its turn and was kept before
// keptBefore (ADR 0418). A parked one waits for no turn.
func (m *Module) Late(ctx context.Context, s *scoped.Scoped, keptBefore time.Time) ([]Late, error) {
	var oldest []struct {
		EndpointID int64     `json:"webhook_endpoint_id"`
		Since      time.Time `json:"since"`
	}
	err := s.WebhookDelivery().Query().
		Where(inWait(webhookwait.Waiting), webhookdelivery.CreatedAtLT(keptBefore)).
		GroupBy(webhookdelivery.FieldWebhookEndpointID).
		Aggregate(ent.As(ent.Min(webhookdelivery.FieldCreatedAt), "since")).
		Scan(ctx, &oldest)
	if err != nil || len(oldest) == 0 {
		return nil, err
	}
	since := make(map[int64]time.Time, len(oldest))
	for _, o := range oldest {
		since[o.EndpointID] = o.Since
	}
	enabled, err := s.WebhookEndpoint().Query().
		Where(webhookendpoint.IDIn(slices.Collect(maps.Keys(since))...), webhookendpoint.DisabledAtIsNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(enabled, func(e *ent.WebhookEndpoint, _ int) Late { return Late{Endpoint: e, Since: since[e.ID]} }), nil
}
