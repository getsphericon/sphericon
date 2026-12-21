package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteBroadcastLinksList(ctx context.Context, params siteapi.SiteBroadcastLinksListParams) (*siteapi.SiteBroadcastLinkClicksList, error) {
	ws := workspaceScope(ctx)
	links, err := h.BroadcastViews.LinkClicksOf(ctx, ws, resources.EntityKey(params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastLinkClicksListPage(pagination.Whole(links)), nil
}
