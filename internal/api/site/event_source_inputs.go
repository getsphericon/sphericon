package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
)

func (h *Handlers) SiteEventSourcesAddInput(ctx context.Context, req *siteapi.SiteEventSourceInputName, params siteapi.SiteEventSourcesAddInputParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.AddInput(ctx, workspaceScope(ctx), params.Platform, string(req.Name))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}

func (h *Handlers) SiteEventSourcesRenameInput(ctx context.Context, req *siteapi.SiteEventSourceInputName, params siteapi.SiteEventSourcesRenameInputParams) (*siteapi.SiteEventSourceResource, error) {
	row, err := h.EventSources.RenameInput(ctx, workspaceScope(ctx), eventsources.InputRef{
		Platform: params.Platform, InputID: resources.EntityKey(params.InputId),
	}, string(req.Name))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceToResource(row)), nil
}
