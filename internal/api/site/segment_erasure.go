package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) SiteSegmentErasurePreviewsGet(ctx context.Context, params siteapi.SiteSegmentErasurePreviewsGetParams) (*siteapi.SiteSegmentErasure, error) {
	view, err := h.Erasure.SegmentErasureStatus(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(view)), nil
}

func (h *Handlers) SiteSegmentErasuresCreate(ctx context.Context, req *siteapi.SiteStartSegmentErasureInput, params siteapi.SiteSegmentErasuresCreateParams) (*siteapi.SiteSegmentErasure, error) {
	member := callerMembership(ctx)
	view, err := h.Erasure.StartSegmentErasure(ctx, workspaceScope(ctx), contacterasure.SegmentErasureConfirmation{
		SegmentID: resources.EntityKey(params.SegmentID), Count: int(req.ConfirmedCount),
		Actor: segments.ErasureActor{MemberID: member.ID, UserID: member.UserID},
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureToResource(view)), nil
}

func (h *Handlers) SiteSegmentErasureJobsGet(ctx context.Context, params siteapi.SiteSegmentErasureJobsGetParams) (*siteapi.SiteSegmentErasureJob, error) {
	job, err := h.Erasure.SegmentErasure(ctx, workspaceScope(ctx), resources.EntityKey(params.ErasureID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureJobToResource(job)), nil
}

func (h *Handlers) SiteSegmentErasureJobsStop(ctx context.Context, params siteapi.SiteSegmentErasureJobsStopParams) (*siteapi.SiteSegmentErasureJob, error) {
	job, err := h.Erasure.StopSegmentErasure(ctx, workspaceScope(ctx), resources.EntityKey(params.ErasureID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentErasureJobToResource(job)), nil
}
