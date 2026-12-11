package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAgentConnectionsList returns the Workspace's active Agent connections the caller may see: their own,
// or every member's with members:manage (the Policy of apitokens.Module.AgentConnections).
func (h *Handlers) SiteAgentConnectionsList(ctx context.Context, _ siteapi.SiteAgentConnectionsListParams) ([]siteapi.SiteAgentConnectionResource, error) {
	agentConnections, err := h.apiTokens.AgentConnections(ctx, workspaceScope(ctx), callerMembership(ctx))
	if err != nil {
		return nil, err
	}
	items := mapper.AgentConnectionsToResources(agentConnections)
	return items, nil
}

// SiteAgentConnectionsDelete revokes an Agent connection: the caller's own, or anyone's with members:manage.
func (h *Handlers) SiteAgentConnectionsDelete(ctx context.Context, params siteapi.SiteAgentConnectionsDeleteParams) error {
	return h.apiTokens.RevokeAgentConnection(ctx, workspaceScope(ctx), callerMembership(ctx), resources.EntityKey(params.ID))
}
