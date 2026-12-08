package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// What every Channel shares of a Broadcast over /api (ADR 0016, ADR 0210): the list and its summary,
// archiving, its Segment, Schedule, Cancel, the review and the report; each Channel's create, read,
// update and Test send are its own (broadcasts_<channel>.go).
// Nothing here sends to the audience; scheduling and sending are separate,
// send-class operations. The state rules live in internal/domain/orchestration/broadcasts; these
// handlers check the scope, call it and map its errors.

// broadcastSummary maps a Broadcast's view onto its summary (ADR 0210) and attaches what the
// converter cannot see: its figures, and the Recipients counted at Schedule (ADR 0149) or left
// unsent by Cancel (ADR 0150).
func broadcastSummary(v broadcasts.View) externalapi.BroadcastSummary {
	res := mapper.BroadcastToSummary(v.Broadcast)
	res.Stats = mapper.BroadcastFiguresToResource(v.Stats.Figures())
	res.Recipients = externalapi.NewOptInt32FromPtr(convert.Int32Ptr(v.Recipients))
	res.Unsent = externalapi.NewOptInt32FromPtr(convert.Int32Ptr(v.Unsent))
	return res
}

// summarized answers a write with the summary of the Broadcast it left.
func summarized(v broadcasts.View, err error) (*externalapi.BroadcastSummary, error) {
	if err != nil {
		return nil, err
	}
	res := broadcastSummary(v)
	return &res, nil
}

func (h *Handlers) BroadcastsList(ctx context.Context, params externalapi.BroadcastsListParams) (*externalapi.BroadcastsListOK, error) {
	page, err := h.broadcastViews.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastsListPage(page.Map(broadcastSummary)), nil
}

// BroadcastsGet reads a Broadcast of any Channel as its summary.
func (h *Handlers) BroadcastsGet(ctx context.Context, params externalapi.BroadcastsGetParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.Get(ctx, auth.TokenScoped(ctx), int64(params.ID)))
}

// BroadcastsArchive archives a draft, sent or failed broadcast (ADR 0100).
func (h *Handlers) BroadcastsArchive(ctx context.Context, params externalapi.BroadcastsArchiveParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.Archive(ctx, auth.TokenScoped(ctx), int64(params.ID)))
}

// BroadcastsUnarchive brings an archived broadcast back to the list.
func (h *Handlers) BroadcastsUnarchive(ctx context.Context, params externalapi.BroadcastsUnarchiveParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.Unarchive(ctx, auth.TokenScoped(ctx), int64(params.ID)))
}

func (h *Handlers) BroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.BroadcastsSetSegmentParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.SetSegment(ctx, auth.TokenScoped(ctx), int64(params.ID), inputs.BroadcastSetSegment(req)))
}

// BroadcastsSchedule and BroadcastsUnschedule are send-class (ADR 0016, "Send is a
// second lock"): they need broadcasts:send, which authoring scopes never imply. Over
// MCP they additionally need mcp:send (the send effect).
func (h *Handlers) BroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.BroadcastsScheduleParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.ScheduleAt(ctx, auth.TokenScoped(ctx), int64(params.ID), inputs.BroadcastSchedule(req)))
}

func (h *Handlers) BroadcastsUnschedule(ctx context.Context, params externalapi.BroadcastsUnscheduleParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.Unschedule(ctx, auth.TokenScoped(ctx), int64(params.ID)))
}

// BroadcastsCancel ends a sending broadcast (ADR 0150) and answers it with the recipients it left
// unsent. It only narrows reach, so it is authoring (broadcasts:write), not send-class: a token, or
// an Agent connection without mcp:send, that cannot send can still stop a send.
func (h *Handlers) BroadcastsCancel(ctx context.Context, params externalapi.BroadcastsCancelParams) (*externalapi.BroadcastSummary, error) {
	return summarized(h.broadcastViews.Cancel(ctx, auth.TokenScoped(ctx), int64(params.ID)))
}

// BroadcastsReview reads what scheduling or sending the Broadcast would approve (ADR 0132): its
// authors since it was last scheduled or sent, its Segment's last author and the hosts its message
// reaches. An authoring read, never send-class.
func (h *Handlers) BroadcastsReview(ctx context.Context, params externalapi.BroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	r, err := h.broadcasts.Review(ctx, auth.TokenScoped(ctx), int64(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReviewToResource(r)
	return &res, nil
}

func (h *Handlers) BroadcastsReport(ctx context.Context, params externalapi.BroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	id := int64(params.ID)
	r, err := h.broadcasts.Report(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReportToResource(r)
	return &res, nil
}
