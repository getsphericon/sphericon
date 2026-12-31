package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteContactMergesPreview(ctx context.Context, req *siteapi.SiteContactMergeChoice, params siteapi.SiteContactMergesPreviewParams) (*siteapi.SiteContactMergePreview, error) {
	out, err := h.ContactMerge.Preview(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), inputs.ContactMergeChoice(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactMergePreview(out)), nil
}

func (h *Handlers) SiteContactMergesCreate(ctx context.Context, req *siteapi.SiteContactMergeInput, params siteapi.SiteContactMergesCreateParams) error {
	in := inputs.ContactMergeConfirmation(req)
	in.UserID = auth.GetSiteAuth(ctx).User.ID
	return h.ContactMerge.Merge(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), in)
}
