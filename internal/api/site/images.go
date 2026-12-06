package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteImagesUpload stores an uploaded picture as a new Image of the Workspace's image library (ADR
// 0078), the caller its uploader. The body's own cap (SPHERICON_IMAGE_MAX_BYTES) is the server's.
func (h *Handlers) SiteImagesUpload(ctx context.Context, req siteapi.SiteImagesUploadReq, _ siteapi.SiteImagesUploadParams) (*siteapi.SiteImage, error) {
	in := inputs.ImageUpload(req)
	in.MembershipID = callerMembership(ctx).ID
	img, err := h.imageUpload.Upload(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	res := mapper.ImageToResource(img)
	return &res, nil
}
