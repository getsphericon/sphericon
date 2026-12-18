package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// Event source changes require event_sources:manage (ADR 0300).

// SiteEventSourcesList lists the Workspace's Event source inputs.
func (h *Handlers) SiteEventSourcesList(ctx context.Context, _ siteapi.SiteEventSourcesListParams) ([]siteapi.SiteEventSourceResource, error) {
	rows, err := h.EventSources.List(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.EventSourcesToResources(rows), nil
}

// SiteEventSourcesIssueKey issues the platform's Key, making its Event source on the first connect, and
// answers the Key once.
func (h *Handlers) SiteEventSourcesIssueKey(ctx context.Context, params siteapi.SiteEventSourcesIssueKeyParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.IssueKey(ctx, workspaceScope(ctx), params.Platform)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}

// SiteEventSourcesRevokeKey revokes the platform's Key; its Event source stays.
func (h *Handlers) SiteEventSourcesRevokeKey(ctx context.Context, params siteapi.SiteEventSourcesRevokeKeyParams) error {
	return h.EventSources.RevokeKey(ctx, workspaceScope(ctx), params.Platform, resources.EntityKey(params.InputId))
}

// SiteEventSourcesUpdate declares whether an Event source receives only from server-side sources.
func (h *Handlers) SiteEventSourcesUpdate(ctx context.Context, req *siteapi.SiteUpdateEventSourceInput, params siteapi.SiteEventSourcesUpdateParams) (*siteapi.SiteEventSourceTrustResponse, error) {
	change := inputs.EventSourceTrust(req)
	change.Platform = params.Platform
	change.InputID = resources.EntityKey(params.InputId)
	row, err := h.EventSources.SetServerOnly(ctx, workspaceScope(ctx), change)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceTrustToResource(row)), nil
}

func (h *Handlers) SiteEventSourcesReissueKey(ctx context.Context, params siteapi.SiteEventSourcesReissueKeyParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.ReissueKey(ctx, workspaceScope(ctx), params.Platform, resources.EntityKey(params.InputId))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}
