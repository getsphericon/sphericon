package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteEventSourcesAddInput(ctx context.Context, req *siteapi.SiteCreateEventSourceInput, params siteapi.SiteEventSourcesAddInputParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	change := inputs.CreateEventSourceInput(req)
	change.Platform = params.Platform
	issued, err := h.EventSources.AddInput(ctx, workspaceScope(ctx), change)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}

// SiteEventSourcesUpdate replaces an input's name and whether it receives only from server-side sources.
func (h *Handlers) SiteEventSourcesUpdate(ctx context.Context, req *siteapi.SiteUpdateEventSourceInput, params siteapi.SiteEventSourcesUpdateParams) (*siteapi.SiteEventSourceTrustResponse, error) {
	change := inputs.EventSourceUpdate(req)
	change.InputID = resources.EntityKey(params.InputId)
	row, err := h.EventSources.Update(ctx, workspaceScope(ctx), change)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceTrustToResource(row)), nil
}
