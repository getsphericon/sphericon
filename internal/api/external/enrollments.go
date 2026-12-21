package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) EnrollmentsList(ctx context.Context, params externalapi.EnrollmentsListParams) (externalapi.EnrollmentsListRes, error) {
	page, err := h.Automations.Enrollments(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.EnrollmentsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.EnrollmentPage(page), nil
}

func (h *Handlers) EnrollmentsGet(ctx context.Context, params externalapi.EnrollmentsGetParams) (externalapi.EnrollmentsGetRes, error) {
	r, err := h.Automations.Enrollment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.EnrollmentID))
	if err != nil {
		return nil, err
	}
	res := mapper.EnrollmentToResource(r)
	return &res, nil
}

func (h *Handlers) SkippedEntriesList(ctx context.Context, params externalapi.SkippedEntriesListParams) (externalapi.SkippedEntriesListRes, error) {
	page, err := h.Automations.SkippedEntries(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.SkippedEntriesFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SkippedEntryPage(page), nil
}

func (h *Handlers) AutomationPathPreviewsPreview(ctx context.Context, req *externalapi.PathPreviewInput, params externalapi.AutomationPathPreviewsPreviewParams) (externalapi.AutomationPathPreviewsPreviewRes, error) {
	result, err := h.Automations.PathPreview(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationID), resources.PreviewAutomation(inputs, req))
	if err != nil {
		return nil, err
	}
	return new(mapper.PathPreviewToResource(result)), nil
}

func (h *Handlers) EnrollmentsTimeline(ctx context.Context, params externalapi.EnrollmentsTimelineParams) (externalapi.EnrollmentsTimelineRes, error) {
	r, err := h.Automations.Enrollment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.EnrollmentID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EnrollmentTimelineToResource(r)), nil
}
