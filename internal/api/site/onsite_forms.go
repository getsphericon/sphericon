package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteOnsiteFormsList(ctx context.Context, params siteapi.SiteOnsiteFormsListParams) (*siteapi.SiteOnsiteFormsListOK, error) {
	in := inputs.OnsiteFormList(params)
	in.Page = pagination.ParamsOf(params.Page, params.PageSize)
	page, err := h.OnsiteForms.List(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return mapper.OnsiteFormsListPage(page), nil
}

func (h *Handlers) SiteOnsiteFormReportsGet(ctx context.Context, params siteapi.SiteOnsiteFormReportsGetParams) (*siteapi.OnsiteFormReport, error) {
	report, err := h.OnsiteForms.ReportOf(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OnsiteFormReport(report)), nil
}

func (h *Handlers) SiteOnsiteFormsGet(ctx context.Context, params siteapi.SiteOnsiteFormsGetParams) (*siteapi.SiteOnsiteFormDetail, error) {
	form, err := h.OnsiteForms.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	return mapper.OnsiteFormDetail(form), nil
}

func (h *Handlers) SiteOnsiteFormsCreate(ctx context.Context, req *siteapi.SiteOnsiteFormCreateInput, _ siteapi.SiteOnsiteFormsCreateParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Create(ctx, workspaceScope(ctx), inputs.OnsiteFormCreate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsUpdate(ctx context.Context, req *siteapi.SiteOnsiteFormInput, params siteapi.SiteOnsiteFormsUpdateParams) (*siteapi.SiteOnsiteFormDetail, error) {
	form, err := h.OnsiteForms.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID), inputs.OnsiteFormDraft(req))
	if err != nil {
		return nil, err
	}
	return mapper.OnsiteFormDetail(form), nil
}

func (h *Handlers) SiteOnsiteFormsPreview(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteOnsiteFormsPreviewParams) (*siteapi.SiteOnsiteFormPreview, error) {
	token, err := h.OnsiteForms.IssuePreview(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOnsiteFormPreview{Token: token}, nil
}

func (h *Handlers) SiteOnsiteFormsPublish(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteOnsiteFormsPublishParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Publish(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsReview(ctx context.Context, params siteapi.SiteOnsiteFormsReviewParams) (*siteapi.SiteOnsiteFormReview, error) {
	review, err := h.OnsiteForms.Review(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OnsiteFormReviewToResource(review)), nil
}

func (h *Handlers) SiteOnsiteFormsRevert(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteOnsiteFormsRevertParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Revert(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsDeactivate(ctx context.Context, params siteapi.SiteOnsiteFormsDeactivateParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Deactivate(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsArchive(ctx context.Context, params siteapi.SiteOnsiteFormsArchiveParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Archive(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}

func (h *Handlers) SiteOnsiteFormsUnarchive(ctx context.Context, params siteapi.SiteOnsiteFormsUnarchiveParams) (*siteapi.SiteOnsiteFormResource, error) {
	form, err := h.OnsiteForms.Unarchive(ctx, workspaceScope(ctx), resources.EntityKey(params.OnsiteFormID))
	if err != nil {
		return nil, err
	}
	resource := mapper.OnsiteFormToResource(form)
	return &resource, nil
}
