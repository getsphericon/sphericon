package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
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

// SiteEventSourcesCreate creates the Event source of a platform and answers its Key once.
func (h *Handlers) SiteEventSourcesCreate(ctx context.Context, req *siteapi.SiteCreateEventSourceInput, _ siteapi.SiteEventSourcesCreateParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.eventSources.Create(ctx, workspaceScope(ctx), eventsources.Platform(req.Platform))
	if err != nil {
		return nil, err
	}
	return h.eventSourceKey(issued), nil
}

// SiteEventSourcesRegenerate replaces an Event source's Key and answers the new one once.
func (h *Handlers) SiteEventSourcesRegenerate(ctx context.Context, params siteapi.SiteEventSourcesRegenerateParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.eventSources.Regenerate(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return h.eventSourceKey(issued), nil
}

// SiteEventSourcesArchive archives an Event source (ADR 0100).
func (h *Handlers) SiteEventSourcesArchive(ctx context.Context, params siteapi.SiteEventSourcesArchiveParams) (*siteapi.SiteEventSourceResource, error) {
	row, err := h.eventSources.Archive(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.EventSourceToResource(row)
	return &res, nil
}

// SiteEventSourcesUpdate declares whether an Event source receives only from server-side sources.
func (h *Handlers) SiteEventSourcesUpdate(ctx context.Context, req *siteapi.SiteUpdateEventSourceInput, params siteapi.SiteEventSourcesUpdateParams) (*siteapi.SiteEventSourceResource, error) {
	row, err := h.eventSources.SetServerOnly(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), req.ServerOnly)
	if err != nil {
		return nil, err
	}
	res := mapper.EventSourceToResource(row)
	return &res, nil
}
