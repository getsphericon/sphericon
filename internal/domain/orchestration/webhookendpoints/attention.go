package webhookendpoints

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
)

// Disabled reads the Workspace's Webhook endpoints that are turned off, by a person or by their
// deliveries: what of them Needs attention (ADR 0102).
func (m *Module) Disabled(ctx context.Context, s *ent.Scoped) ([]*ent.WebhookEndpoint, error) {
	return s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtNotNil()).All(ctx)
}
