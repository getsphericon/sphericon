package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) EnrollmentsList(ctx context.Context, params externalapi.EnrollmentsListParams) (*externalapi.EnrollmentList, error) {
	page, err := h.Automations.EnrollmentsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.EnrollmentsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.EnrollmentList(page), nil
}

func (h *Handlers) EnrollmentsGet(ctx context.Context, params externalapi.EnrollmentsGetParams) (*externalapi.EnrollmentResource, error) {
	r, err := h.Automations.Enrollment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationId), resources.EntityKey(params.EnrollmentId))
	if err != nil {
		return nil, err
	}
	res := mapper.EnrollmentToResource(r)
	return &res, nil
}

func (h *Handlers) SkippedEntriesList(ctx context.Context, params externalapi.SkippedEntriesListParams) (*externalapi.SkippedEntryList, error) {
	page, err := h.Automations.SkippedEntriesPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.SkippedEntriesFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SkippedEntryList(page), nil
}

func (h *Handlers) AutomationPathPreviewsPreview(ctx context.Context, req *externalapi.PathPreviewInput, params externalapi.AutomationPathPreviewsPreviewParams) (*externalapi.PathPreviewResult, error) {
	result, err := h.Automations.PathPreview(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationId), resources.PreviewAutomation(inputs, req))
	if err != nil {
		return nil, err
	}
	return new(mapper.PathPreviewToResource(result)), nil
}

func (h *Handlers) EnrollmentsTimeline(ctx context.Context, params externalapi.EnrollmentsTimelineParams) (*externalapi.EnrollmentTimeline, error) {
	r, err := h.Automations.Enrollment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationId), resources.EntityKey(params.EnrollmentId))
	if err != nil {
		return nil, err
	}
	return new(mapper.EnrollmentTimelineToResource(r)), nil
}
