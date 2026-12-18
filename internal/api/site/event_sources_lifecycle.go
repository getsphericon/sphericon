package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
)

func (h *Handlers) SiteEventSourcesEnable(ctx context.Context, params siteapi.SiteEventSourcesEnableParams) error {
	return h.EventSources.SetEnabled(ctx, workspaceScope(ctx), eventsources.InputRef{
		Platform: params.Platform, InputID: resources.EntityKey(params.InputId),
	}, true)
}

func (h *Handlers) SiteEventSourcesDisable(ctx context.Context, params siteapi.SiteEventSourcesDisableParams) error {
	return h.EventSources.SetEnabled(ctx, workspaceScope(ctx), eventsources.InputRef{
		Platform: params.Platform, InputID: resources.EntityKey(params.InputId),
	}, false)
}

func (h *Handlers) SiteEventSourcesArchive(ctx context.Context, params siteapi.SiteEventSourcesArchiveParams) error {
	return h.EventSources.Archive(ctx, workspaceScope(ctx), params.Platform, resources.EntityKey(params.InputId))
}

func (h *Handlers) SiteEventSourcesUnarchive(ctx context.Context, params siteapi.SiteEventSourcesUnarchiveParams) error {
	return h.EventSources.Unarchive(ctx, workspaceScope(ctx), params.Platform, resources.EntityKey(params.InputId))
}
