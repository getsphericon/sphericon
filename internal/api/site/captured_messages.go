package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteCapturedMessagesList returns the Captured messages of the workspace's Test inbox, newest
// first. Every member may read.
func (h *Handlers) SiteCapturedMessagesList(ctx context.Context, params siteapi.SiteCapturedMessagesListParams) (*siteapi.SiteCapturedMessagesListOK, error) {
	s := workspaceScope(ctx)

	page, err := h.CapturedMessages.List(ctx, s, pagination.ParamsOf(params.Page, params.PageSize), params.Search.Or(""))
	if err != nil {
		return nil, err
	}

	return mapper.CapturedMessagesListPage(page), nil
}

// SiteCapturedMessagesGet returns one Captured message in full. Every member may read.
func (h *Handlers) SiteCapturedMessagesGet(ctx context.Context, params siteapi.SiteCapturedMessagesGetParams) (*siteapi.SiteCapturedMessageResource, error) {
	s := workspaceScope(ctx)
	row, err := h.CapturedMessages.Get(ctx, s, resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.CapturedMessageToResource(row)
	return &res, nil
}

// SiteCapturedMessagesDelete deletes one Captured message. Every member may delete.
func (h *Handlers) SiteCapturedMessagesDelete(ctx context.Context, params siteapi.SiteCapturedMessagesDeleteParams) error {
	s := workspaceScope(ctx)
	err := h.CapturedMessages.Delete(ctx, s, resources.EntityKey(params.ID))
	if err != nil {
		return err
	}
	return nil
}

// SiteCapturedMessagesDeleteAll deletes every Captured message of the workspace. Every member
// may delete.
func (h *Handlers) SiteCapturedMessagesDeleteAll(ctx context.Context, _ siteapi.SiteCapturedMessagesDeleteAllParams) error {
	s := workspaceScope(ctx)
	return h.CapturedMessages.DeleteAll(ctx, s)
}
