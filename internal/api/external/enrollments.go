package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) EnrollmentsList(ctx context.Context, params externalapi.EnrollmentsListParams) (*externalapi.EnrollmentListHeaders, error) {
	page, err := h.automations.EnrollmentsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.EnrollmentsFilter(params))
	if err != nil {
		return nil, err
	}
	return &externalapi.EnrollmentListHeaders{Response: *mapper.EnrollmentList(page)}, nil
}

func (h *Handlers) EnrollmentsGet(ctx context.Context, params externalapi.EnrollmentsGetParams) (*externalapi.EnrollmentResourceHeaders, error) {
	r, err := h.automations.Enrollment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationId), resources.EntityKey(params.EnrollmentId))
	if err != nil {
		return nil, err
	}
	res := mapper.EnrollmentToResource(r)
	return &externalapi.EnrollmentResourceHeaders{Response: res}, nil
}

func (h *Handlers) SkippedEntriesList(ctx context.Context, params externalapi.SkippedEntriesListParams) (*externalapi.SkippedEntryListHeaders, error) {
	page, err := h.automations.SkippedEntriesPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.SkippedEntriesFilter(params))
	if err != nil {
		return nil, err
	}
	return &externalapi.SkippedEntryListHeaders{Response: *mapper.SkippedEntryList(page)}, nil
}
