package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SegmentsList(ctx context.Context, params externalapi.SegmentsListParams) (*externalapi.SegmentListHeaders, error) {
	page, err := h.segments.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), segments.ListFilter{Archived: params.Archived.Or(false)})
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
	s, err := h.segmentSaving.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.SegmentsGet(idOf(res.ID)).String(), Response: res}, nil
}

func (h *Handlers) SegmentsGet(ctx context.Context, params externalapi.SegmentsGetParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.segments.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) SegmentsUpdate(ctx context.Context, req *externalapi.UpdateSegmentInput, params externalapi.SegmentsUpdateParams) (*externalapi.SegmentsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	in, err := inputs.SegmentUpdate(req)
	if err != nil {
		return nil, err
	}
	in.Revision = &revision
	s, err := h.segmentSaving.Update(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// SegmentsArchive archives a segment (ADR 0049); a draft Broadcast refuses it with 409.
func (h *Handlers) SegmentsArchive(ctx context.Context, params externalapi.SegmentsArchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.segments.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// SegmentsUnarchive restores an archived segment to the list.
func (h *Handlers) SegmentsUnarchive(ctx context.Context, params externalapi.SegmentsUnarchiveParams) (*externalapi.SegmentsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	s, err := h.segments.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &externalapi.SegmentsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// SegmentsPreview counts the contacts matching an unsaved rule definition, the ones it leaves out
// because their engagement is unknown (ADR 0123), and, for a Broadcast's Channel, the recipients a
// Broadcast there would take now (ADR 0149).
func (h *Handlers) SegmentsPreview(ctx context.Context, req *externalapi.PreviewSegmentInput) (*externalapi.PreviewSegmentResultHeaders, error) {
	in, err := inputs.SegmentPreview(req)
	if err != nil {
		return nil, err
	}
	preview, err := h.segmentPreview.Run(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res := &externalapi.PreviewSegmentResult{Count: narrow.Int32(preview.Count), UnknownEngagement: narrow.Int32(preview.UnknownEngagement)}
	res.Recipients = externalapi.NewOptInt32FromPtr(convert.Int32Ptr(preview.Recipients))
	return &externalapi.PreviewSegmentResultHeaders{Response: *res}, nil
}
