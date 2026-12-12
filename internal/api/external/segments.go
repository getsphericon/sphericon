package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SegmentsList(ctx context.Context, params externalapi.SegmentsListParams) (*externalapi.SegmentListHeaders, error) {
	page, err := h.Segments.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.SegmentsListFilter(params))
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentList(page)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentListHeaders{Response: *res}, nil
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
	return answered(mapper.SegmentCreated(s))
}

func (h *Handlers) SegmentsGet(ctx context.Context, params externalapi.SegmentsGetParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.Segments.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.SegmentETagged(s))
}

func (h *Handlers) SegmentsUpdate(ctx context.Context, req *externalapi.UpdateSegmentInput, params externalapi.SegmentsUpdateParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	in, err := inputs.SegmentUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	s, err := h.SegmentSaving.Update(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.SegmentETagged(s))
}

// SegmentsArchive archives a segment (ADR 0049); a draft Broadcast refuses it with 409.
func (h *Handlers) SegmentsArchive(ctx context.Context, params externalapi.SegmentsArchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.Segments.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.SegmentETagged(s))
}

// SegmentsUnarchive restores an archived segment to the list.
func (h *Handlers) SegmentsUnarchive(ctx context.Context, params externalapi.SegmentsUnarchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.Segments.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.SegmentETagged(s))
}

// SegmentsPreview counts the contacts matching an unsaved rule definition, the ones it leaves out
// because their engagement is unknown (ADR 0123), and, for a Broadcast's Channel, the recipients a
// Broadcast there would take now (ADR 0149).
func (h *Handlers) SegmentsPreview(ctx context.Context, req *externalapi.PreviewSegmentInput) (*externalapi.PreviewSegmentResultHeaders, error) {
	in, err := inputs.SegmentPreview(req)
	if err != nil {
		return nil, err
	}
	preview, err := h.SegmentPreview.Run(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return &externalapi.PreviewSegmentResultHeaders{Response: mapper.SegmentPreviewToResource(preview)}, nil
}
