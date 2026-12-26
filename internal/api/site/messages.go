package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteMessagesList returns the Workspace's messages of every kind and Channel, newest first,
// narrowed by the request's filters.
func (h *Handlers) SiteMessagesList(ctx context.Context, params siteapi.SiteMessagesListParams) (*siteapi.SiteMessagesListOK, error) {
	page, err := h.Outbound.List(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.MessagesListFilter(params))
	if err != nil {
		return nil, err
	}

	return mapper.MessagesListPage(page), nil
}
