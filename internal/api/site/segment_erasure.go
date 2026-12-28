package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
)

func (h *Handlers) SiteSegmentErasurePreviewsGet(ctx context.Context, params siteapi.SiteSegmentErasurePreviewsGetParams) (*siteapi.SiteSegmentErasure, error) {
	view, err := h.BulkErasure.SegmentStatus(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(view)), nil
}

func (h *Handlers) SiteSegmentErasuresCreate(ctx context.Context, req *siteapi.SiteStartSegmentErasureInput, params siteapi.SiteSegmentErasuresCreateParams) (*siteapi.SiteSegmentErasure, error) {
	member := callerMembership(ctx)
	start, err := h.BulkErasure.Start(ctx, workspaceScope(ctx), bulkerasure.Confirmation{
		Of: bulkerasure.OfSegment{SegmentID: resources.EntityKey(params.SegmentID)}, Count: int(req.ConfirmedCount),
		Actor: bulkerasure.Actor{MemberID: member.ID, UserID: member.UserID},
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(bulkerasure.SegmentStatus{Count: &start.Count, Active: start.Erasure != nil, Job: start.Erasure})), nil
}
