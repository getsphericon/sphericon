package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EngagementTrackingGrantsCreate records a grant of Engagement tracking the customer collected, as
// imported (ADR 0120). A grant is refused over a standing refusal; nothing here lifts one (ADR 0121).
func (h *Handlers) EngagementTrackingGrantsCreate(ctx context.Context, req *externalapi.RecordEngagementTrackingInput, _ externalapi.EngagementTrackingGrantsCreateParams) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	return h.recordTracking(ctx, req, engagementtracking.Granted)
}

// EngagementTrackingRefusalsCreate records a refusal of Engagement tracking the customer collected,
// as imported (ADR 0120). A refusal applies from anyone (ADR 0121).
func (h *Handlers) EngagementTrackingRefusalsCreate(ctx context.Context, req *externalapi.RecordEngagementTrackingInput, _ externalapi.EngagementTrackingRefusalsCreateParams) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	return h.recordTracking(ctx, req, engagementtracking.Denied)
}

func (h *Handlers) recordTracking(ctx context.Context, req *externalapi.RecordEngagementTrackingInput, state engagementtracking.State) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	in := inputs.EngagementTracking(req)
	in.State = state
	in.Provenance = engagementtracking.Imported
	recorded, err := h.Tracking.Record(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	created := mapper.EngagementTrackingCreated(recorded)
	return &created, nil
}

// EngagementTrackingList lists the Engagement tracking consents that are recorded, a page at a time.
func (h *Handlers) EngagementTrackingList(ctx context.Context, params externalapi.EngagementTrackingListParams) (*externalapi.EngagementTrackingConsentList, error) {
	page, err := h.Tracking.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.EngagementTrackingConsentList(page), nil
}

// EngagementTrackingGet reads a recorded Engagement tracking consent by its id.
func (h *Handlers) EngagementTrackingGet(ctx context.Context, params externalapi.EngagementTrackingGetParams) (*externalapi.EngagementTrackingConsentResource, error) {
	row, err := h.Tracking.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.EngagementTrackingConsentID))
	if err != nil {
		return nil, err
	}
	res := mapper.EngagementTrackingConsentRowToResource(row)
	return &res, nil
}
