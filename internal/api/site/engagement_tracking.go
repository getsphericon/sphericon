package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteEngagementTrackingCreate records a member's refusal or grant of tracking for one of the
// Contact's Destinations, as manual. A refusal applies from anyone; nothing here lifts one
// (ADR 0121).
func (h *Handlers) SiteEngagementTrackingCreate(ctx context.Context, req *siteapi.SiteRecordEngagementTrackingInput, params siteapi.SiteEngagementTrackingCreateParams) (*siteapi.EngagementTrackingObservationResult, error) {
	recorded, err := h.Tracking.RecordByMember(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId), inputs.EngagementTrackingByMember(req))
	if err != nil {
		return nil, err
	}
	res := mapper.EngagementTrackingRecordedToResource(recorded)
	return &res, nil
}
