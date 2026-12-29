package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteOrganizationTokensList returns the Organization's tokens (ADR 0412); a revoked one stays
// listed, marked by its revoked_at.
func (h *Handlers) SiteOrganizationTokensList(ctx context.Context, _ siteapi.SiteOrganizationTokensListParams) ([]siteapi.SiteOrganizationTokenResource, error) {
	tokens, err := h.OrganizationTokens.List(ctx, organizationCaller(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationTokensToResources(tokens), nil
}

// SiteOrganizationTokensCreate mints an Organization token. The secret is returned once.
func (h *Handlers) SiteOrganizationTokensCreate(ctx context.Context, req *siteapi.SiteCreateOrganizationTokenInput, _ siteapi.SiteOrganizationTokensCreateParams) (*siteapi.SiteCreateOrganizationTokenResponse, error) {
	minted, err := h.OrganizationTokens.Mint(ctx, organizationCaller(ctx), inputs.OrganizationTokenCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationTokenMintedToResource(minted)), nil
}

// SiteOrganizationTokensRevoke revokes a token of the Organization.
func (h *Handlers) SiteOrganizationTokensRevoke(ctx context.Context, params siteapi.SiteOrganizationTokensRevokeParams) error {
	return h.OrganizationAccess.RevokeToken(ctx, organizationCaller(ctx), resources.EntityKey(params.TokenID))
}

// SiteOrganizationAgentConnectionsList returns the agents connected to the Organization (ADR 0412).
func (h *Handlers) SiteOrganizationAgentConnectionsList(ctx context.Context, _ siteapi.SiteOrganizationAgentConnectionsListParams) ([]siteapi.SiteOrganizationAgentConnectionResource, error) {
	connections, err := h.OrganizationTokens.AgentConnections(ctx, organizationCaller(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationAgentConnectionsToResources(connections), nil
}

// SiteOrganizationAgentConnectionsRevoke disconnects an agent from the Organization.
func (h *Handlers) SiteOrganizationAgentConnectionsRevoke(ctx context.Context, params siteapi.SiteOrganizationAgentConnectionsRevokeParams) error {
	return h.OrganizationAccess.RevokeAgentConnection(ctx, organizationCaller(ctx), resources.EntityKey(params.AgentConnectionID))
}
