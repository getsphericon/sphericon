package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
)

// The Event source operations are thin adapters over internal/domain/contacts/eventsources
// (ADR 0236). Permission event_sources:manage on each.

func (h *Handlers) eventSourceKey(issued eventsources.Issued) *siteapi.SiteEventSourceKeyResponse {
	return &siteapi.SiteEventSourceKeyResponse{Key: issued.Key, Resource: mapper.EventSourceToResource(issued.Source)}
}

// SiteEventSourcesList lists the Workspace's Event sources.
func (h *Handlers) SiteEventSourcesList(ctx context.Context, _ siteapi.SiteEventSourcesListParams) ([]siteapi.SiteEventSourceResource, error) {
	rows, err := h.eventSources.List(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.EventSourcesToResources(rows), nil
}

// SiteEventSourcesIssueKey issues the platform's Key, making its Event source on the first connect, and
// answers the Key once.
func (h *Handlers) SiteEventSourcesIssueKey(ctx context.Context, params siteapi.SiteEventSourcesIssueKeyParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.eventSources.IssueKey(ctx, workspaceScope(ctx), eventsources.Platform(params.Platform))
	if err != nil {
		return nil, err
	}
	return h.eventSourceKey(issued), nil
}

// SiteEventSourcesRevokeKey revokes the platform's Key; its Event source stays.
func (h *Handlers) SiteEventSourcesRevokeKey(ctx context.Context, params siteapi.SiteEventSourcesRevokeKeyParams) error {
	return h.eventSources.RevokeKey(ctx, workspaceScope(ctx), eventsources.Platform(params.Platform))
}

// SiteEventSourcesUpdate declares whether an Event source receives only from server-side sources.
func (h *Handlers) SiteEventSourcesUpdate(ctx context.Context, req *siteapi.SiteUpdateEventSourceInput, params siteapi.SiteEventSourcesUpdateParams) (*siteapi.SiteEventSourceResource, error) {
	row, err := h.eventSources.SetServerOnly(ctx, workspaceScope(ctx), eventsources.Platform(params.Platform), req.ServerOnly)
	if err != nil {
		return nil, err
	}
	res := mapper.EventSourceToResource(row)
	return &res, nil
}
