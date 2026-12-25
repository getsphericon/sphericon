package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteImagesCreate stores an uploaded picture as a new Image of the Workspace's image library (ADR
// 0078), the caller its uploader. The body's own cap (SPHERICON_IMAGE_MAX_BYTES) is the server's.
func (h *Handlers) SiteImagesCreate(ctx context.Context, req siteapi.SiteImagesCreateReq, _ siteapi.SiteImagesCreateParams) (*siteapi.SiteImage, error) {
	in := inputs.ImageUpload(req)
	in.MembershipID = new(callerMembership(ctx).ID)
	img, err := h.ImageUpload.Upload(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.ImageToResource(img)), nil
}

// SiteImagesList answers a page of the Workspace's image library, newest first.
func (h *Handlers) SiteImagesList(ctx context.Context, params siteapi.SiteImagesListParams) (*siteapi.SiteImagesListOK, error) {
	page, err := h.Images.List(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.ImagesListPage(page), nil
}
