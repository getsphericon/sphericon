package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteEnrollmentsList(ctx context.Context, params siteapi.SiteEnrollmentsListParams) (*siteapi.SiteEnrollmentsListOK, error) {
	ws := workspaceScope(ctx)
	page, err := h.Automations.Enrollments(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.EnrollmentsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.EnrollmentsListPage(page), nil
}

func (h *Handlers) SiteEnrollmentsGet(ctx context.Context, params siteapi.SiteEnrollmentsGetParams) (*siteapi.EnrollmentResource, error) {
	ws := workspaceScope(ctx)
	r, err := h.Automations.Enrollment(ctx, ws, resources.EntityKey(params.AutomationId), resources.EntityKey(params.EnrollmentId))
	if err != nil {
		return nil, err
	}
	return new(mapper.EnrollmentToResource(r)), nil
}

func (h *Handlers) SiteSkippedEntriesList(ctx context.Context, params siteapi.SiteSkippedEntriesListParams) (*siteapi.SiteSkippedEntriesListOK, error) {
	ws := workspaceScope(ctx)
	page, err := h.Automations.SkippedEntries(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.SkippedEntriesFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SkippedEntriesListPage(page), nil
}

func (h *Handlers) SiteAutomationPathPreviewsPreview(ctx context.Context, req *siteapi.PathPreviewInput, params siteapi.SiteAutomationPathPreviewsPreviewParams) (*siteapi.PathPreviewResult, error) {
	result, err := h.Automations.PathPreview(ctx, workspaceScope(ctx), resources.EntityKey(params.AutomationId), resources.PreviewAutomation(inputs, req))
	if err != nil {
		return nil, err
	}
	return new(mapper.PathPreviewToResource(result)), nil
}
