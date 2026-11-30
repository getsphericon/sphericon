package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteSegmentsList(ctx context.Context, params siteapi.SiteSegmentsListParams) (*siteapi.SiteSegmentsListOK, error) {
	ws := workspaceScope(ctx)

	filter := segments.ListFilter{Archived: params.Archived.Or(false), Search: params.Search.Or("")}
	page, err := h.segments.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), filter)
	if err != nil {
		return nil, err
	}

	return mapper.SegmentsListPage(page)
}

func (h *Handlers) SiteSegmentsCreate(ctx context.Context, req *siteapi.CreateSegmentInput, _ siteapi.SiteSegmentsCreateParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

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

func (h *Handlers) SiteSegmentsGet(ctx context.Context, params siteapi.SiteSegmentsGetParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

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

func (h *Handlers) SiteSegmentsUpdate(ctx context.Context, req *siteapi.UpdateSegmentInput, params siteapi.SiteSegmentsUpdateParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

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

// SiteSegmentsArchive archives a segment (ADR 0049): it leaves the list and new work, and a
// sent Broadcast's report still names it. A draft Broadcast refuses it with 409.
func (h *Handlers) SiteSegmentsArchive(ctx context.Context, params siteapi.SiteSegmentsArchiveParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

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

// SiteSegmentsUnarchive restores an archived segment to the list.
func (h *Handlers) SiteSegmentsUnarchive(ctx context.Context, params siteapi.SiteSegmentsUnarchiveParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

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

// SiteSegmentsPreview reports how many contacts match a rule definition, how many it leaves out
// because their engagement is unknown (ADR 0123), and, for a Broadcast form that names its
// Channel, how many of the matching ones the Broadcast there would take: the audience of its plan,
// not the Segment's whole match.
func (h *Handlers) SiteSegmentsPreview(ctx context.Context, req *siteapi.SitePreviewSegmentInput, _ siteapi.SiteSegmentsPreviewParams) (*siteapi.SitePreviewSegmentResult, error) {
	in, err := inputs.SegmentPreview(req)
	if err != nil {
		return nil, err
	}
	preview, err := h.segmentPreview.Run(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	res := &siteapi.SitePreviewSegmentResult{Count: narrow.Int32(preview.Count), UnknownEngagement: narrow.Int32(preview.UnknownEngagement)}
	if preview.Recipients != nil {
		res.Recipients = siteapi.NewOptInt32(narrow.Int32(*preview.Recipients))
	}
	if preview.EventsKeptDays != nil {
		res.EventsKeptDays = siteapi.NewOptInt32(narrow.Int32(*preview.EventsKeptDays))
	}
	return res, nil
}

// SiteSegmentContactsList lists the Contacts a Segment matches right now: its rule alone,
// like the Segment's count; Send-eligibility is subtracted only at send (ADR 0001). It is read by a
// cursor on the Contact id (ADR 0138).
func (h *Handlers) SiteSegmentContactsList(ctx context.Context, params siteapi.SiteSegmentContactsListParams) (*siteapi.SiteSegmentContactList, error) {
	page, err := h.segments.ContactsPage(ctx, workspaceScope(ctx), inputs.SegmentContactsPage(params))
	if err != nil {
		return nil, err
	}
	out := &siteapi.SiteSegmentContactList{Items: mapper.ContactsToResources(page.Contacts)}
	out.NextCursor = convert.NilNonZero[siteapi.NilString](page.Next)
	return out, nil
}
