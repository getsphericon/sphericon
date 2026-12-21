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

// SiteEventSourcesListKeys lists the input's valid Keys.
func (h *Handlers) SiteEventSourcesListKeys(ctx context.Context, params siteapi.SiteEventSourcesListKeysParams) ([]siteapi.SiteEventSourceKeyResource, error) {
	rows, err := h.EventSources.Keys(ctx, workspaceScope(ctx), resources.EntityKey(params.InputID))
	if err != nil {
		return nil, err
	}
	return mapper.EventSourceKeysToResources(rows), nil
}

// SiteEventSourcesRevokeKeys revokes all the input's Keys; the input stays.
func (h *Handlers) SiteEventSourcesRevokeKeys(ctx context.Context, params siteapi.SiteEventSourcesRevokeKeysParams) error {
	return h.EventSources.RevokeKey(ctx, workspaceScope(ctx), resources.EntityKey(params.InputID))
}

// SiteEventSourcesRetireKey retires one Key of the input.
func (h *Handlers) SiteEventSourcesRetireKey(ctx context.Context, params siteapi.SiteEventSourcesRetireKeyParams) error {
	return h.EventSources.RetireKey(ctx, workspaceScope(ctx), resources.EntityKey(params.InputID), resources.EntityKey(params.KeyID))
}

func (h *Handlers) SiteEventSourcesCreateKey(ctx context.Context, params siteapi.SiteEventSourcesCreateKeyParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.ReissueKey(ctx, workspaceScope(ctx), resources.EntityKey(params.InputID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}
