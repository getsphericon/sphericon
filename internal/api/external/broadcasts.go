package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// A Broadcast over /api (ADR 0016, ADR 0222): one address, /broadcasts/{id}, whatever its Channel.
// Its create, read and update take and answer a body that is a oneOf by `channel`; the list and its
// summary, archiving, its Segment, Schedule, Cancel, the review and the report are the same for
// every Channel.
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

// summarized answers a write with the summary of the Broadcast it left, and its Revision as the ETag
// a later write names (ADR 0222).
func summarized(v broadcasts.View, err error) (*externalapi.BroadcastSummaryHeaders, error) {
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastSummarized(broadcastSummary(v))
	return &res, nil
}

func (h *Handlers) BroadcastsList(ctx context.Context, params externalapi.BroadcastsListParams) (*externalapi.BroadcastListHeaders, error) {
	page, err := h.broadcastViews.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return &externalapi.BroadcastListHeaders{Response: *mapper.BroadcastList(page.Map(broadcastSummary))}, nil
}

// BroadcastsCreate makes a draft Broadcast on the Channel its body names.
func (h *Handlers) BroadcastsCreate(ctx context.Context, req *externalapi.CreateBroadcastInput, _ externalapi.BroadcastsCreateParams) (*externalapi.BroadcastResourceHeaders, error) {
	in, _ := resources.BroadcastCreate(inputs, req)
	b, err := h.broadcasts.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	created := mapper.BroadcastCreated(b)
	return &created, nil
}

// BroadcastsGet reads a Broadcast of any Channel, its content in its Channel's shape.
func (h *Handlers) BroadcastsGet(ctx context.Context, params externalapi.BroadcastsGetParams) (*externalapi.BroadcastsGetOKHeaders, error) {
	b, err := h.broadcasts.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	read := mapper.BroadcastETagged(b)
	return &read, nil
}

// BroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) BroadcastsUpdate(ctx context.Context, req *externalapi.UpdateBroadcastInput, params externalapi.BroadcastsUpdateParams) (*externalapi.BroadcastsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in, channel := resources.BroadcastUpdate(inputs, req)
	in.Revision = &revision
	b, err := h.broadcasts.UpdateAs(ctx, auth.TokenScoped(ctx), broadcasts.OnChannel{Channel: channel, ID: resources.EntityKey(params.ID)}, in)
	if err != nil {
		return nil, err
	}
	read := mapper.BroadcastETagged(b)
	return &read, nil
}

// BroadcastsTestSend renders a Broadcast with sample merge data and sends it to one address or
// number: no recipient rows, no tracking, never the audience. A token is no User, so an email Test
// send never goes from the System sender. An Agent connection without mcp:send sends it only to its
// User's address and texts none (ADR 0132): the test is for the author to see the message, not a way
// past the send lock. Email answers the address the preview went out from and whether a Test inbox
// captured it; SMS answers nothing. A Broadcast of another Channel than the body names is not found.
func (h *Handlers) BroadcastsTestSend(ctx context.Context, req *externalapi.TestSendBroadcastInput, params externalapi.BroadcastsTestSendParams) (externalapi.BroadcastsTestSendRes, error) {
	switch sum := req.OneOf; sum.Type {
	case externalapi.TestSendSmsBroadcastInputTestSendBroadcastInputSum:
		to := inputs.SMSTestAddress(&sum.TestSendSmsBroadcastInput)
		to.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
		if err := h.broadcasts.SendSMSTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), to); err != nil {
			return nil, err
		}
		return &externalapi.BroadcastsTestSendNoContent{}, nil
	case externalapi.TestSendEmailBroadcastInputTestSendBroadcastInputSum:
		// An email Test send is what follows the switch: it answers a result, where the SMS one answers
		// nothing.
	}
	to := inputs.EmailTestAddress(&req.OneOf.TestSendEmailBroadcastInput)
	to.OnlyTo = auth.SendLockedTo(auth.GetTokenAuth(ctx))
	res, err := h.broadcasts.SendEmailTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), to)
	if err != nil {
		return nil, err
	}
	return &externalapi.TestSendEmailBroadcastResultHeaders{Response: mapper.EmailTestSendResultToResource(res)}, nil
}

// BroadcastsArchive archives a draft, sent or failed broadcast (ADR 0100).
func (h *Handlers) BroadcastsArchive(ctx context.Context, params externalapi.BroadcastsArchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.broadcastViews.Archive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)))
}

// BroadcastsUnarchive brings an archived broadcast back to the list.
func (h *Handlers) BroadcastsUnarchive(ctx context.Context, params externalapi.BroadcastsUnarchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.broadcastViews.Unarchive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)))
}

// BroadcastsSetSegment points a draft at a Segment, on the Revision the request's If-Match names.
func (h *Handlers) BroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.BroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in := inputs.BroadcastSetSegment(req)
	in.Revision = revision
	return summarized(h.broadcastViews.SetSegment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in))
}

// BroadcastsSchedule and BroadcastsUnschedule are send-class (ADR 0016, "Send is a
// second lock"): they need broadcasts:send, which authoring scopes never imply. Over
// MCP they additionally need mcp:send (the send effect).
func (h *Handlers) BroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.BroadcastsScheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in := inputs.BroadcastSchedule(req)
	in.Revision = revision
	return summarized(h.broadcastViews.ScheduleAt(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in))
}

func (h *Handlers) BroadcastsUnschedule(ctx context.Context, params externalapi.BroadcastsUnscheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.broadcastViews.Unschedule(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)))
}

// BroadcastsCancel ends a sending broadcast (ADR 0150) and answers it with the recipients it left
// unsent. It only narrows reach, so it is authoring (broadcasts:write), not send-class: a token, or
// an Agent connection without mcp:send, that cannot send can still stop a send.
func (h *Handlers) BroadcastsCancel(ctx context.Context, params externalapi.BroadcastsCancelParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.broadcastViews.Cancel(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)))
}

// BroadcastsReview reads what scheduling or sending the Broadcast would approve (ADR 0132): its
// authors since it was last scheduled or sent, its Segment's last author and the hosts its message
// reaches. An authoring read, never send-class.
func (h *Handlers) BroadcastsReview(ctx context.Context, params externalapi.BroadcastsReviewParams) (*externalapi.BroadcastReviewHeaders, error) {
	r, err := h.broadcasts.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReviewToResource(r)
	return &externalapi.BroadcastReviewHeaders{Response: res}, nil
}

func (h *Handlers) BroadcastsReport(ctx context.Context, params externalapi.BroadcastsReportParams) (*externalapi.BroadcastReportHeaders, error) {
	id := resources.EntityKey(params.ID)
	r, err := h.broadcasts.Report(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReportToResource(r)
	return &externalapi.BroadcastReportHeaders{Response: res}, nil
}
