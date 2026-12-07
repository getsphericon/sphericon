package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteEngagementTrackingCreate records a member's refusal or grant of tracking for one of the
// Contact's Destinations, as manual. A refusal applies from anyone; nothing here lifts one
// (ADR 0121).
func (h *Handlers) SiteEngagementTrackingCreate(ctx context.Context, req *siteapi.SiteRecordEngagementTrackingInput, params siteapi.SiteEngagementTrackingCreateParams) (*siteapi.EngagementTrackingObservationResult, error) {
	recorded, err := h.tracking.RecordByMember(ctx, workspaceScope(ctx), int64(params.ContactId), inputs.EngagementTrackingByMember(req))
	if err != nil {
		return nil, err
	}
	res := mapper.EngagementTrackingRecordedToResource(recorded)
	return &res, nil
}
