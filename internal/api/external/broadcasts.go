package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A Broadcast over /api (ADR 0016, ADR 0222, ADR 0330): its create, read and update are the Channel's
// own, at /<channel>-broadcasts/{broadcastId}; the list and its summary, archiving, its Segment,
// Schedule, Cancel, the review and the report are the same for every Channel, at /broadcasts.
// Nothing here sends to the audience; scheduling and sending are separate,
// send-class operations. The state rules live in internal/domain/orchestration/broadcasts; these
// handlers check the scope, call it and map its errors.

// summarized answers a write with the summary of the Broadcast it left, and its Revision as the ETag
// a later write names (ADR 0222).
func summarized(v broadcasts.View, err error) (*externalapi.BroadcastSummaryHeaders, error) {
	if err != nil {
		return nil, err
	}
	summary := mapper.BroadcastToSummary(v)
	res := mapper.BroadcastSummarized(&summary)
	return &res, nil
}

func (h *Handlers) BroadcastsList(ctx context.Context, params externalapi.BroadcastsListParams) (externalapi.BroadcastsListRes, error) {
	page, err := h.BroadcastViews.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastPage(page.Map(mapper.BroadcastToSummary)), nil
}

// BroadcastsGet reads a Broadcast of any Channel as its summary, without its content: the Channel's
// own address, /<channel>-broadcasts/{broadcastId}, answers that.
func (h *Handlers) BroadcastsGet(ctx context.Context, params externalapi.BroadcastsGetParams) (externalapi.BroadcastsGetRes, error) {
	return summarized(h.BroadcastViews.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// EmailBroadcastsCreate makes a draft email Broadcast.
func (h *Handlers) EmailBroadcastsCreate(ctx context.Context, req *externalapi.CreateEmailBroadcastInput, _ externalapi.EmailBroadcastsCreateParams) (externalapi.EmailBroadcastsCreateRes, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.EmailBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastCreated(b)), nil
}

// EmailBroadcastsGet reads an email Broadcast with its content. A Broadcast of another Channel is
// not found through it (ADR 0210).
func (h *Handlers) EmailBroadcastsGet(ctx context.Context, params externalapi.EmailBroadcastsGetParams) (externalapi.EmailBroadcastsGetRes, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Email, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastETagged(b)), nil
}

// EmailBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) EmailBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateEmailBroadcastInput, params externalapi.EmailBroadcastsUpdateParams) (externalapi.EmailBroadcastsUpdateRes, error) {
	in, err := inputs.EmailBroadcastUpdate(*req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	b, err := h.Broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Email, params.BroadcastID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastETagged(b)), nil
}

// EmailBroadcastsTestSend renders an email Broadcast with sample merge data and sends it to one
// address: no recipient rows, never the audience, rendered as the marketing send with inert tokens.
// A token is no User, so a Test send never goes from the System sender. An Agent connection without
// mcp:send sends it only to its User's address (ADR 0132): the test is for the author to see the
// message, not a way past the send lock. It answers the address the preview went out from and
// whether a Test inbox captured it.
func (h *Handlers) EmailBroadcastsTestSend(ctx context.Context, req *externalapi.TestSendEmailBroadcastInput, params externalapi.EmailBroadcastsTestSendParams) (externalapi.EmailBroadcastsTestSendRes, error) {
	to := inputs.EmailTestAddress(req)
	to.OnlyTo = auth.SendLockedTo(auth.GetTokenAuth(ctx))
	res, err := h.Broadcasts.SendEmailTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), to)
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailTestSendResultToResource(res)), nil
}

// SMSBroadcastsCreate makes a draft SMS Broadcast.
func (h *Handlers) SMSBroadcastsCreate(ctx context.Context, req *externalapi.CreateSMSBroadcastInput, _ externalapi.SMSBroadcastsCreateParams) (externalapi.SMSBroadcastsCreateRes, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.SmsBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastCreated(b)), nil
}

// SMSBroadcastsGet reads an SMS Broadcast with its content.
func (h *Handlers) SMSBroadcastsGet(ctx context.Context, params externalapi.SMSBroadcastsGetParams) (externalapi.SMSBroadcastsGetRes, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.SMS, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastETagged(b)), nil
}

// SMSBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) SMSBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateSMSBroadcastInput, params externalapi.SMSBroadcastsUpdateParams) (externalapi.SMSBroadcastsUpdateRes, error) {
	in, err := inputs.SmsBroadcastUpdate(*req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	b, err := h.Broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), onChannel(channels.SMS, params.BroadcastID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastETagged(b)), nil
}

// SMSBroadcastsTestSend texts an SMS Broadcast's rendered text to one number and answers nothing. An
// Agent connection without mcp:send texts none (ADR 0132).
func (h *Handlers) SMSBroadcastsTestSend(ctx context.Context, req *externalapi.TestSendSMSBroadcastInput, params externalapi.SMSBroadcastsTestSendParams) (externalapi.SMSBroadcastsTestSendRes, error) {
	to := inputs.SMSTestAddress(req)
	to.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
	if err := h.Broadcasts.SendSMSTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), to); err != nil {
		return nil, err
	}
	return &externalapi.SMSBroadcastsTestSendNoContent{}, nil
}

// TelegramBroadcastsCreate makes a draft Telegram Broadcast.
func (h *Handlers) TelegramBroadcastsCreate(ctx context.Context, req *externalapi.CreateTelegramBroadcastInput, _ externalapi.TelegramBroadcastsCreateParams) (externalapi.TelegramBroadcastsCreateRes, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.TelegramBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastCreated(b)), nil
}

// TelegramBroadcastsGet reads a Telegram Broadcast with its content.
func (h *Handlers) TelegramBroadcastsGet(ctx context.Context, params externalapi.TelegramBroadcastsGetParams) (externalapi.TelegramBroadcastsGetRes, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Telegram, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastETagged(b)), nil
}

// TelegramBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) TelegramBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateTelegramBroadcastInput, params externalapi.TelegramBroadcastsUpdateParams) (externalapi.TelegramBroadcastsUpdateRes, error) {
	in, err := inputs.TelegramBroadcastUpdate(*req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	b, err := h.Broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Telegram, params.BroadcastID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastETagged(b)), nil
}

// BroadcastsArchive archives a draft, sent or failed broadcast (ADR 0100).
func (h *Handlers) BroadcastsArchive(ctx context.Context, params externalapi.BroadcastsArchiveParams) (externalapi.BroadcastsArchiveRes, error) {
	return summarized(h.BroadcastViews.Archive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// BroadcastsUnarchive brings an archived broadcast back to the list.
func (h *Handlers) BroadcastsUnarchive(ctx context.Context, params externalapi.BroadcastsUnarchiveParams) (externalapi.BroadcastsUnarchiveRes, error) {
	return summarized(h.BroadcastViews.Unarchive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// BroadcastsGetSegment reads the Segment a Broadcast goes to, as its summary.
func (h *Handlers) BroadcastsGetSegment(ctx context.Context, params externalapi.BroadcastsGetSegmentParams) (externalapi.BroadcastsGetSegmentRes, error) {
	return summarized(h.BroadcastViews.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// BroadcastsDeleteSegment clears the Segment of a draft, on the Revision the request's If-Match names.
func (h *Handlers) BroadcastsDeleteSegment(ctx context.Context, params externalapi.BroadcastsDeleteSegmentParams) (externalapi.BroadcastsDeleteSegmentRes, error) {
	revision, err := response.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	_, err = h.Broadcasts.ClearSegment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), revision)
	if err != nil {
		return nil, err
	}
	return &externalapi.BroadcastsDeleteSegmentNoContent{}, nil
}

// BroadcastsSetSegment points a draft at a Segment, on the Revision the request's If-Match names.
func (h *Handlers) BroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.BroadcastsSetSegmentParams) (externalapi.BroadcastsSetSegmentRes, error) {
	in, err := inputs.BroadcastSetSegment(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.SetSegment(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), in))
}

// BroadcastsSchedule and BroadcastsUnschedule are send-class (ADR 0016, "Send is a
// second lock"): they need broadcasts:send, which authoring scopes never imply. Over
// MCP they additionally need mcp:send (the send effect).
func (h *Handlers) BroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.BroadcastsScheduleParams) (externalapi.BroadcastsScheduleRes, error) {
	in, err := inputs.BroadcastSchedule(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.ScheduleAt(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), in))
}

func (h *Handlers) BroadcastsUnschedule(ctx context.Context, params externalapi.BroadcastsUnscheduleParams) (externalapi.BroadcastsUnscheduleRes, error) {
	return summarized(h.BroadcastViews.Unschedule(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// BroadcastsCancel ends a sending broadcast (ADR 0150) and answers it with the recipients it left
// unsent. It only narrows reach, so it is authoring (broadcasts:write), not send-class: a token, or
// an Agent connection without mcp:send, that cannot send can still stop a send.
func (h *Handlers) BroadcastsCancel(ctx context.Context, params externalapi.BroadcastsCancelParams) (externalapi.BroadcastsCancelRes, error) {
	return summarized(h.BroadcastViews.Cancel(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID)))
}

// A Channel's address runs the lifecycle of its Broadcasts (ADR 0344): each action finds the
// Broadcast on that Channel first, so one of another Channel is a 404 as one that does not exist
// (ADR 0210), then does what the flat operation does.

// onItsChannel is the id of the Broadcast the Channel's address names, ErrNotFound when it is on
// another Channel.
func (h *Handlers) onItsChannel(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (int64, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id))
	if err != nil {
		return 0, err
	}
	return b.ID, nil
}

func (h *Handlers) archiveOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.Archive(ctx, auth.TokenScoped(ctx), key))
}

func (h *Handlers) unarchiveOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.Unarchive(ctx, auth.TokenScoped(ctx), key))
}

func (h *Handlers) scheduleOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, req *externalapi.ScheduleBroadcastInput, ifMatch string) (*externalapi.BroadcastSummaryHeaders, error) {
	in, err := inputs.BroadcastSchedule(req, ifMatch)
	if err != nil {
		return nil, err
	}
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.ScheduleAt(ctx, auth.TokenScoped(ctx), key, in))
}

func (h *Handlers) unscheduleOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.Unschedule(ctx, auth.TokenScoped(ctx), key))
}

func (h *Handlers) cancelOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.Cancel(ctx, auth.TokenScoped(ctx), key))
}

func (h *Handlers) EmailBroadcastsArchive(ctx context.Context, params externalapi.EmailBroadcastsArchiveParams) (externalapi.EmailBroadcastsArchiveRes, error) {
	return h.archiveOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsUnarchive(ctx context.Context, params externalapi.EmailBroadcastsUnarchiveParams) (externalapi.EmailBroadcastsUnarchiveRes, error) {
	return h.unarchiveOn(ctx, channels.Email, params.BroadcastID)
}

// EmailBroadcastsSchedule is send-class, as BroadcastsSchedule is.
func (h *Handlers) EmailBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.EmailBroadcastsScheduleParams) (externalapi.EmailBroadcastsScheduleRes, error) {
	return h.scheduleOn(ctx, channels.Email, params.BroadcastID, req, params.IfMatch)
}

// EmailBroadcastsUnschedule is send-class, as BroadcastsUnschedule is.
func (h *Handlers) EmailBroadcastsUnschedule(ctx context.Context, params externalapi.EmailBroadcastsUnscheduleParams) (externalapi.EmailBroadcastsUnscheduleRes, error) {
	return h.unscheduleOn(ctx, channels.Email, params.BroadcastID)
}

// EmailBroadcastsCancel is authoring, as BroadcastsCancel is.
func (h *Handlers) EmailBroadcastsCancel(ctx context.Context, params externalapi.EmailBroadcastsCancelParams) (externalapi.EmailBroadcastsCancelRes, error) {
	return h.cancelOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsArchive(ctx context.Context, params externalapi.SMSBroadcastsArchiveParams) (externalapi.SMSBroadcastsArchiveRes, error) {
	return h.archiveOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsUnarchive(ctx context.Context, params externalapi.SMSBroadcastsUnarchiveParams) (externalapi.SMSBroadcastsUnarchiveRes, error) {
	return h.unarchiveOn(ctx, channels.SMS, params.BroadcastID)
}

// SMSBroadcastsSchedule is send-class, as BroadcastsSchedule is.
func (h *Handlers) SMSBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.SMSBroadcastsScheduleParams) (externalapi.SMSBroadcastsScheduleRes, error) {
	return h.scheduleOn(ctx, channels.SMS, params.BroadcastID, req, params.IfMatch)
}

// SMSBroadcastsUnschedule is send-class, as BroadcastsUnschedule is.
func (h *Handlers) SMSBroadcastsUnschedule(ctx context.Context, params externalapi.SMSBroadcastsUnscheduleParams) (externalapi.SMSBroadcastsUnscheduleRes, error) {
	return h.unscheduleOn(ctx, channels.SMS, params.BroadcastID)
}

// SMSBroadcastsCancel is authoring, as BroadcastsCancel is.
func (h *Handlers) SMSBroadcastsCancel(ctx context.Context, params externalapi.SMSBroadcastsCancelParams) (externalapi.SMSBroadcastsCancelRes, error) {
	return h.cancelOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsArchive(ctx context.Context, params externalapi.TelegramBroadcastsArchiveParams) (externalapi.TelegramBroadcastsArchiveRes, error) {
	return h.archiveOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsUnarchive(ctx context.Context, params externalapi.TelegramBroadcastsUnarchiveParams) (externalapi.TelegramBroadcastsUnarchiveRes, error) {
	return h.unarchiveOn(ctx, channels.Telegram, params.BroadcastID)
}

// TelegramBroadcastsSchedule is send-class, as BroadcastsSchedule is.
func (h *Handlers) TelegramBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.TelegramBroadcastsScheduleParams) (externalapi.TelegramBroadcastsScheduleRes, error) {
	return h.scheduleOn(ctx, channels.Telegram, params.BroadcastID, req, params.IfMatch)
}

// TelegramBroadcastsUnschedule is send-class, as BroadcastsUnschedule is.
func (h *Handlers) TelegramBroadcastsUnschedule(ctx context.Context, params externalapi.TelegramBroadcastsUnscheduleParams) (externalapi.TelegramBroadcastsUnscheduleRes, error) {
	return h.unscheduleOn(ctx, channels.Telegram, params.BroadcastID)
}

// TelegramBroadcastsCancel is authoring, as BroadcastsCancel is.
func (h *Handlers) TelegramBroadcastsCancel(ctx context.Context, params externalapi.TelegramBroadcastsCancelParams) (externalapi.TelegramBroadcastsCancelRes, error) {
	return h.cancelOn(ctx, channels.Telegram, params.BroadcastID)
}

// BroadcastsReview reads what scheduling or sending the Broadcast would approve (ADR 0132): its
// authors since it was last scheduled or sent, its Segment's last author and the hosts its message
// reaches. An authoring read, never send-class.
func (h *Handlers) BroadcastsReview(ctx context.Context, params externalapi.BroadcastsReviewParams) (externalapi.BroadcastsReviewRes, error) {
	r, err := h.Broadcasts.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID))
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReviewToResource(r)
	return &res, nil
}

func (h *Handlers) BroadcastsReport(ctx context.Context, params externalapi.BroadcastsReportParams) (externalapi.BroadcastsReportRes, error) {
	id := resources.EntityKey(params.BroadcastID)
	r, err := h.BroadcastViews.Report(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReportToResource(r)
	return &res, nil
}

// onChannel names a Broadcast as a Channel's own address does (ADR 0210): one of another Channel is
// not found through it.
func onChannel(ch channels.Channel, id externalapi.EntityID) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: ch, ID: resources.EntityKey(id)}
}
