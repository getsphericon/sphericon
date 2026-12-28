package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SegmentsList(ctx context.Context, params externalapi.SegmentsListParams) (*externalapi.SegmentPage, error) {
	page, err := h.Segments.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.SegmentsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SegmentPage(page), nil
}

func (h *Handlers) SegmentsCreate(ctx context.Context, req *externalapi.CreateSegmentInput, _ externalapi.SegmentsCreateParams) (*externalapi.SegmentResourceHeaders, error) {
	ws := auth.TokenScoped(ctx)
	in, err := inputs.SegmentCreate(req)
	if err != nil {
		return nil, err
	}
	s, err := h.SegmentSaving.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentCreated(s))
}

func (h *Handlers) SegmentsGet(ctx context.Context, params externalapi.SegmentsGetParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentETagged(s))
}

func (h *Handlers) SegmentsUpdate(ctx context.Context, req *externalapi.UpdateSegmentInput, params externalapi.SegmentsUpdateParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.SegmentID)
	in, err := inputs.SegmentUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	s, err := h.SegmentSaving.Update(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentETagged(s))
}

// SegmentsArchive archives a segment (ADR 0100); a draft Broadcast that names it is refused at Schedule.
func (h *Handlers) SegmentsArchive(ctx context.Context, params externalapi.SegmentsArchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentETagged(s))
}

// SegmentsUnarchive restores an archived segment to the list.
func (h *Handlers) SegmentsUnarchive(ctx context.Context, params externalapi.SegmentsUnarchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentETagged(s))
}

// SegmentsPreview counts the contacts matching an unsaved rule definition, the ones it leaves out
// because their engagement is unknown (ADR 0123), and, for a Broadcast's Channel, the recipients a
// Broadcast there would take now (ADR 0149).
func (h *Handlers) SegmentsPreview(ctx context.Context, req *externalapi.PreviewSegmentInput) (*externalapi.PreviewSegmentResult, error) {
	in, err := inputs.SegmentPreview(req)
	if err != nil {
		return nil, err
	}
	preview, err := h.SegmentPreview.Run(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentPreviewToResource(preview)), nil
}

// SegmentVersionsList lists a Segment's versions, newest first, by page number (ADR 0316, ADR 0342).
func (h *Handlers) SegmentVersionsList(ctx context.Context, params externalapi.SegmentVersionsListParams) (*externalapi.SegmentVersionPage, error) {
	page, err := h.Segments.Versions(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.SegmentID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SegmentVersionPage(page)
}

// SegmentVersionsGet reads one version of a Segment by its number.
func (h *Handlers) SegmentVersionsGet(ctx context.Context, params externalapi.SegmentVersionsGetParams) (*externalapi.SegmentVersionResource, error) {
	v, err := h.Segments.Version(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.SegmentID), int64(params.SegmentVersionNumber))
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.SegmentVersionToResource(v))
}

// SegmentUsesList lists where a Segment is used: its armed uses with the version each pinned (ADR 0316).
func (h *Handlers) SegmentUsesList(ctx context.Context, params externalapi.SegmentUsesListParams) (*externalapi.SegmentUseList, error) {
	uses, err := h.SegmentUses.Run(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.SegmentID))
	if err != nil {
		return nil, err
	}
	return mapper.SegmentUseListPage(pagination.Whole(uses)), nil
}
