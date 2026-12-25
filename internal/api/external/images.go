package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// ImagesList answers a page of the Workspace's image library (ADR 0078), newest first.
func (h *Handlers) ImagesList(ctx context.Context, params externalapi.ImagesListParams) (*externalapi.ImagePage, error) {
	page, err := h.Images.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.ImagePage(page), nil
}

// ImagesGet reads one Image of the Workspace.
func (h *Handlers) ImagesGet(ctx context.Context, params externalapi.ImagesGetParams) (*externalapi.ImageResource, error) {
	img, err := h.Images.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ImageID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ImageToResource(img)), nil
}

// ImagesCreate stores an uploaded picture as a new Image of the Workspace, with no uploader: an API
// token is no Member. The body's own cap (SPHERICON_IMAGE_MAX_BYTES) is the server's.
func (h *Handlers) ImagesCreate(ctx context.Context, req externalapi.ImagesCreateReq, _ externalapi.ImagesCreateParams) (*externalapi.ImageResourceHeaders, error) {
	img, err := h.ImageUpload.Upload(ctx, auth.TokenScoped(ctx), inputs.ImageUpload(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ImageCreated(img)), nil
}
