package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Broadcast authoring over /api (ADR 0016): drafts, Segment, test send and report.
// Nothing here sends to the audience; scheduling and sending are separate,
// send-class operations. The state rules live in internal/domain/orchestration/broadcasts; these
// handlers check the scope, call it and map its errors.

func (h *Handlers) BroadcastsList(ctx context.Context, params externalapi.BroadcastsListParams) (*externalapi.BroadcastsListOK, error) {
	ws := auth.TokenScoped(ctx)
	page, err := h.broadcasts.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastsListPage(page), nil
}

func (h *Handlers) BroadcastsCreate(ctx context.Context, req *externalapi.CreateBroadcastInput) (*externalapi.BroadcastResource, error) {
	ws := auth.TokenScoped(ctx)

	in, err := inputs.BroadcastCreate(req)
	if err != nil {
		return nil, err
	}
	b, err := h.broadcasts.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

func (h *Handlers) BroadcastsGet(ctx context.Context, params externalapi.BroadcastsGetParams) (*externalapi.BroadcastResource, error) {
	id := int64(params.ID)
	b, err := h.broadcasts.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

func (h *Handlers) BroadcastsUpdate(ctx context.Context, req *externalapi.UpdateBroadcastInput, params externalapi.BroadcastsUpdateParams) (*externalapi.BroadcastResource, error) {
	id := int64(params.ID)
	in, err := inputs.BroadcastUpdate(req)
	if err != nil {
		return nil, err
	}
	b, err := h.broadcasts.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

// BroadcastsArchive archives a draft, sent or failed broadcast (ADR 0100).
func (h *Handlers) BroadcastsArchive(ctx context.Context, params externalapi.BroadcastsArchiveParams) (*externalapi.BroadcastResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	b, err := h.broadcasts.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

// BroadcastsUnarchive brings an archived broadcast back to the list.
func (h *Handlers) BroadcastsUnarchive(ctx context.Context, params externalapi.BroadcastsUnarchiveParams) (*externalapi.BroadcastResource, error) {
	ws := auth.TokenScoped(ctx)
	id := int64(params.ID)
	b, err := h.broadcasts.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

func (h *Handlers) BroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.BroadcastsSetSegmentParams) (*externalapi.BroadcastResource, error) {
	id := int64(params.ID)
	b, err := h.broadcasts.SetSegment(ctx, auth.TokenScoped(ctx), id, inputs.BroadcastSetSegment(req))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

// BroadcastsSchedule and BroadcastsUnschedule are send-class (ADR 0016, "Send is a
// second lock"): they need broadcasts:send, which authoring scopes never imply. Over
// MCP they additionally need mcp:send (the x-mcp send flag).
func (h *Handlers) BroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.BroadcastsScheduleParams) (*externalapi.BroadcastResource, error) {
	id := int64(params.ID)
	scheduled, err := h.broadcasts.Schedule(ctx, auth.TokenScoped(ctx), id, inputs.BroadcastSchedule(req))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(scheduled.Broadcast)
	res.Recipients = externalapi.NewOptInt32(narrow.Int32(scheduled.Recipients))
	return &res, nil
}

func (h *Handlers) BroadcastsUnschedule(ctx context.Context, params externalapi.BroadcastsUnscheduleParams) (*externalapi.BroadcastResource, error) {
	id := int64(params.ID)
	b, err := h.broadcasts.Unschedule(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(b)
	return &res, nil
}

// BroadcastsCancel ends a sending broadcast (ADR 0150) and answers it with the recipients it left
// unsent. It only narrows reach, so it is authoring (broadcasts:write), not send-class: a token, or
// a Connection without mcp:send, that cannot send can still stop a send.
func (h *Handlers) BroadcastsCancel(ctx context.Context, params externalapi.BroadcastsCancelParams) (*externalapi.BroadcastResource, error) {
	cancelled, err := h.broadcasts.Cancel(ctx, auth.TokenScoped(ctx), int64(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastToResource(cancelled.Broadcast)
	res.Unsent = externalapi.NewOptInt32(narrow.Int32(cancelled.Unsent))
	return &res, nil
}

// BroadcastsTestSend renders the broadcast with sample merge data and sends it to
// one address: no recipient rows, no tracking, never the audience. A token is no User, so the
// Test send never goes from the System sender. A Connection without mcp:send sends it only to its
// User's address (ADR 0132): the test is for the author to see the mail, not a way past the send lock.
func (h *Handlers) BroadcastsTestSend(ctx context.Context, req *externalapi.TestSendBroadcastInput, params externalapi.BroadcastsTestSendParams) error {
	to := inputs.TestAddress(req)
	if a := auth.GetTokenAuth(ctx); auth.SendLocked(a) {
		to.OnlyTo = a.Membership.Edges.User.Email
	}
	_, err := h.broadcasts.SendTest(ctx, auth.TokenScoped(ctx), int64(params.ID), to)
	return err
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
