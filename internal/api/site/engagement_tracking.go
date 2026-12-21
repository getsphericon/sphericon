package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteEngagementTrackingGrantsCreate records a member's grant of tracking for one of the Contact's
// Destinations, as manual. A grant is refused over a standing refusal; nothing here lifts one
// (ADR 0121).
func (h *Handlers) SiteEngagementTrackingGrantsCreate(ctx context.Context, req *siteapi.SiteRecordEngagementTrackingInput, params siteapi.SiteEngagementTrackingGrantsCreateParams) (*siteapi.EngagementTrackingObservationResult, error) {
	return h.recordTrackingByMember(ctx, req, params.ContactID, engagementtracking.Granted)
}

// SiteEngagementTrackingRefusalsCreate records a member's refusal of tracking for one of the
// Contact's Destinations, as manual. A refusal applies from anyone (ADR 0121).
func (h *Handlers) SiteEngagementTrackingRefusalsCreate(ctx context.Context, req *siteapi.SiteRecordEngagementTrackingInput, params siteapi.SiteEngagementTrackingRefusalsCreateParams) (*siteapi.EngagementTrackingObservationResult, error) {
	return h.recordTrackingByMember(ctx, req, params.ContactID, engagementtracking.Denied)
}

func (h *Handlers) recordTrackingByMember(ctx context.Context, req *siteapi.SiteRecordEngagementTrackingInput, contactID siteapi.EntityID, state engagementtracking.State) (*siteapi.EngagementTrackingObservationResult, error) {
	in := inputs.EngagementTrackingByMember(req)
	in.State = state
	recorded, err := h.Tracking.RecordByMember(ctx, workspaceScope(ctx), resources.EntityKey(contactID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.EngagementTrackingRecordedToResource(recorded)), nil
}
