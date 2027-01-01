package webhookendpoints

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
)

// AttentionDue lists the Workspaces whose endpoints ask for a Needs attention transition.
func (m *Module) AttentionDue(ctx context.Context, client *scoped.Unscoped) ([]int64, error) {
	var ids []int64
	err := client.WebhookEndpoint.Query().Where(AttentionSubscriber()).Unique(true).Select(webhookendpoint.FieldWorkspaceID).Scan(ctx, &ids)
	return ids, err
}
