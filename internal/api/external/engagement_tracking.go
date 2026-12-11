package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EngagementTrackingCreate records an Engagement tracking consent the customer collected, as
// imported (ADR 0120). A refusal applies from anyone; nothing here lifts one (ADR 0121).
func (h *Handlers) EngagementTrackingCreate(ctx context.Context, req *externalapi.RecordEngagementTrackingInput, _ externalapi.EngagementTrackingCreateParams) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	in := inputs.EngagementTracking(req)
	in.Provenance = engagementtracking.Imported
	recorded, err := h.tracking.Record(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res := mapper.EngagementTrackingRecordedToResource(recorded)
	return &externalapi.RecordedEngagementTrackingConsentHeaders{Location: apilinks.EngagementTrackingGet(idOf(res.ID)).String(), Response: res}, nil
}

// EngagementTrackingList lists the Engagement tracking consents that are recorded, a page at a time.
func (h *Handlers) EngagementTrackingList(ctx context.Context, params externalapi.EngagementTrackingListParams) (*externalapi.EngagementTrackingConsentListHeaders, error) {
	page, err := h.tracking.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.EngagementTrackingConsentListHeaders{Response: *mapper.EngagementTrackingConsentList(page)}, nil
}

// EngagementTrackingGet reads a recorded Engagement tracking consent by its id.
func (h *Handlers) EngagementTrackingGet(ctx context.Context, params externalapi.EngagementTrackingGetParams) (*externalapi.EngagementTrackingConsentResourceHeaders, error) {
	row, err := h.tracking.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.EngagementTrackingConsentRowToResource(row)
	return &externalapi.EngagementTrackingConsentResourceHeaders{Response: res}, nil
}
