package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) EnrollmentsList(ctx context.Context, params externalapi.EnrollmentsListParams) (*externalapi.EnrollmentList, error) {
	page, err := h.automations.EnrollmentsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.EnrollmentsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.EnrollmentList(page), nil
}

func (h *Handlers) EnrollmentsGet(ctx context.Context, params externalapi.EnrollmentsGetParams) (*externalapi.EnrollmentResource, error) {
	r, err := h.automations.Enrollment(ctx, auth.TokenScoped(ctx), int64(params.AutomationId), int64(params.EnrollmentId))
	if err != nil {
		return nil, err
	}
	res := mapper.EnrollmentToResource(r)
	return &res, nil
}

func (h *Handlers) SkippedEntriesList(ctx context.Context, params externalapi.SkippedEntriesListParams) (*externalapi.SkippedEntryList, error) {
	page, err := h.automations.SkippedEntriesPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.SkippedEntriesFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SkippedEntryList(page), nil
}
