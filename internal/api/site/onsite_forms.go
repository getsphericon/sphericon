package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteOnsiteFormsCreate(ctx context.Context, req *siteapi.SiteOnsiteFormCreateInput, _ siteapi.SiteOnsiteFormsCreateParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Create(ctx, workspaceScope(ctx), inputs.OnsiteFormCreate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsUpdate(ctx context.Context, req *siteapi.SiteOnsiteFormInput, params siteapi.SiteOnsiteFormsUpdateParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.OnsiteFormDraft(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsPublish(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteOnsiteFormsPublishParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Publish(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsDeactivate(ctx context.Context, params siteapi.SiteOnsiteFormsDeactivateParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Deactivate(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsArchive(ctx context.Context, params siteapi.SiteOnsiteFormsArchiveParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Archive(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsUnarchive(ctx context.Context, params siteapi.SiteOnsiteFormsUnarchiveParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Unarchive(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}
