package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SegmentsList(ctx context.Context, params externalapi.SegmentsListParams) (*externalapi.SegmentsListOK, error) {
	page, err := h.segments.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), segments.ListFilter{Archived: params.Archived.Or(false)})
	if err != nil {
		return nil, err
	}
	return mapper.SegmentsListPage(page)
}

func (h *Handlers) SegmentsCreate(ctx context.Context, req *externalapi.CreateSegmentInput) (*externalapi.SegmentResource, error) {
	ws := auth.TokenScoped(ctx)
	in, err := inputs.SegmentCreate(req)
	if err != nil {
		return nil, err
	}
	s, err := h.segmentSaving.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (h *Handlers) SegmentsGet(ctx context.Context, params externalapi.SegmentsGetParams) (*externalapi.SegmentResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	s, err := h.segments.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (h *Handlers) SegmentsUpdate(ctx context.Context, req *externalapi.UpdateSegmentInput, params externalapi.SegmentsUpdateParams) (*externalapi.SegmentResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	in, err := inputs.SegmentUpdate(req)
	if err != nil {
		return nil, err
	}
	s, err := h.segmentSaving.Update(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SegmentsArchive archives a segment (ADR 0049); a draft Broadcast refuses it with 409.
func (h *Handlers) SegmentsArchive(ctx context.Context, params externalapi.SegmentsArchiveParams) (*externalapi.SegmentResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	s, err := h.segments.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SegmentsUnarchive restores an archived segment to the list.
func (h *Handlers) SegmentsUnarchive(ctx context.Context, params externalapi.SegmentsUnarchiveParams) (*externalapi.SegmentResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	s, err := h.segments.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SegmentsPreview counts the contacts matching an unsaved rule definition, the ones it leaves out
// because their engagement is unknown (ADR 0123), and, for a Broadcast's Channel, the recipients a
// Broadcast there would take now (ADR 0149).
func (h *Handlers) SegmentsPreview(ctx context.Context, req *externalapi.PreviewSegmentInput) (*externalapi.PreviewSegmentResult, error) {
	in, err := inputs.SegmentPreview(req)
	if err != nil {
		return nil, err
	}
	preview, err := h.segmentPreview.Run(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res := &externalapi.PreviewSegmentResult{Count: narrow.Int32(preview.Count), UnknownEngagement: narrow.Int32(preview.UnknownEngagement)}
	res.Recipients = convert.Opt[externalapi.OptInt32](convert.Int32Ptr(preview.Recipients))
	res.EventsKeptDays = convert.Opt[externalapi.OptInt32](convert.Int32Ptr(preview.EventsKeptDays))
	return res, nil
}
