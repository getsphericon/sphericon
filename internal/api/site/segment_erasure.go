package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) SiteSegmentErasureOperationsGet(ctx context.Context, params siteapi.SiteSegmentErasureOperationsGetParams) (*siteapi.SiteSegmentErasure, error) {
	view, err := h.Erasure.SegmentErasureStatus(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentId))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(view)), nil
}

func (h *Handlers) SiteSegmentErasureOperationsStart(ctx context.Context, req *siteapi.SiteStartSegmentErasureInput, params siteapi.SiteSegmentErasureOperationsStartParams) (*siteapi.SiteSegmentErasure, error) {
	member := callerMembership(ctx)
	view, err := h.Erasure.StartSegmentErasure(ctx, workspaceScope(ctx), contacterasure.SegmentErasureConfirmation{
		SegmentID: resources.EntityKey(params.SegmentId), Count: int(req.ConfirmedCount),
		Actor: segments.ErasureActor{MemberID: member.ID, UserID: member.UserID},
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(view)), nil
}

func (h *Handlers) SiteSegmentErasureOperationsStop(ctx context.Context, params siteapi.SiteSegmentErasureOperationsStopParams) (*siteapi.SiteSegmentErasureJob, error) {
	job, err := h.Erasure.StopSegmentErasure(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentId), resources.EntityKey(params.ErasureId))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureJobToResource(job)), nil
}
