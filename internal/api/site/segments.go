package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteSegmentsList(ctx context.Context, params siteapi.SiteSegmentsListParams) (*siteapi.SiteSegmentsListOK, error) {
	ws := workspaceScope(ctx)

	page, err := h.Segments.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.SegmentsListFilter(params))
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
	s, err := h.SegmentSaving.Create(ctx, ws, in)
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

	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentToResource(s)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (h *Handlers) SiteSegmentsUpdate(ctx context.Context, req *siteapi.SiteUpdateSegmentInput, params siteapi.SiteSegmentsUpdateParams) (*siteapi.SiteSegmentResource, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.SegmentID)
	in, err := inputs.SegmentUpdate(req)
	if err != nil {
		return nil, err
	}
	s, err := h.SegmentSaving.Update(ctx, ws, id, in)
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

	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Archive(ctx, ws, id)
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

	id := resources.EntityKey(params.SegmentID)
	s, err := h.Segments.Unarchive(ctx, ws, id)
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
	preview, err := h.SegmentPreview.Run(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SegmentPreviewToResource(preview)), nil
}

// SiteSegmentContactsList lists the Contacts a Segment matches right now: its rule alone,
// like the Segment's count; Send-eligibility is subtracted only at send (ADR 0001). It is read by
// page number, ascending by Contact id (ADR 0342).
func (h *Handlers) SiteSegmentContactsList(ctx context.Context, params siteapi.SiteSegmentContactsListParams) (*siteapi.SiteSegmentContactsListOK, error) {
	page, err := h.Segments.ContactsList(ctx, workspaceScope(ctx), segments.ContactsListInput{
		SegmentID: resources.EntityKey(params.SegmentID),
		Search:    params.Search.Or(""),
		Page:      pagination.ParamsOf(params.Page, params.PageSize),
	})
	if err != nil {
		return nil, err
	}
	return mapper.SegmentContactsListPage(page), nil
}

// SiteSegmentVersionsList lists a Segment's versions a page at a time, newest first (ADR 0316).
func (h *Handlers) SiteSegmentVersionsList(ctx context.Context, params siteapi.SiteSegmentVersionsListParams) (*siteapi.SiteSegmentVersionsListOK, error) {
	page, err := h.Segments.Versions(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SegmentVersionsListPage(page)
}

// SiteSegmentVersionsGet reads one version of a Segment by its number.
func (h *Handlers) SiteSegmentVersionsGet(ctx context.Context, params siteapi.SiteSegmentVersionsGetParams) (*siteapi.SegmentVersionResource, error) {
	v, err := h.Segments.Version(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID), int64(params.Number))
	if err != nil {
		return nil, err
	}
	res, err := mapper.SegmentVersionToResource(v)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SiteSegmentUsesList lists where a Segment is used: its armed uses with the version each pinned (ADR 0316).
func (h *Handlers) SiteSegmentUsesList(ctx context.Context, params siteapi.SiteSegmentUsesListParams) (*siteapi.SegmentUseList, error) {
	uses, err := h.SegmentUses.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID))
	if err != nil {
		return nil, err
	}
	return mapper.SegmentUseListPage(pagination.Whole(uses)), nil
}
