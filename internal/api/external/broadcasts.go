package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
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
	return new(mapper.BroadcastSummarized(&summary)), nil
}

func (h *Handlers) BroadcastsList(ctx context.Context, params externalapi.BroadcastsListParams) (*externalapi.BroadcastPage, error) {
	page, err := h.BroadcastViews.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastPage(page.Map(mapper.BroadcastToSummary)), nil
}

// EmailBroadcastsCreate makes a draft email Broadcast.
func (h *Handlers) EmailBroadcastsCreate(ctx context.Context, req *externalapi.CreateEmailBroadcastInput, _ externalapi.EmailBroadcastsCreateParams) (*externalapi.EmailBroadcastResourceHeaders, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.EmailBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastCreated(b)), nil
}

// EmailBroadcastsGet reads an email Broadcast with its content. A Broadcast of another Channel is
// not found through it (ADR 0210).
func (h *Handlers) EmailBroadcastsGet(ctx context.Context, params externalapi.EmailBroadcastsGetParams) (*externalapi.EmailBroadcastsGetOKHeaders, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Email, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastETagged(b)), nil
}

// EmailBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) EmailBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateEmailBroadcastInput, params externalapi.EmailBroadcastsUpdateParams) (*externalapi.EmailBroadcastsGetOKHeaders, error) {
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
func (h *Handlers) EmailBroadcastsTestSend(ctx context.Context, req *externalapi.TestSendEmailBroadcastInput, params externalapi.EmailBroadcastsTestSendParams) (*externalapi.TestSendEmailBroadcastResult, error) {
	to := inputs.EmailTestAddress(req)
	to.OnlyTo = auth.SendLockedTo(auth.GetTokenAuth(ctx))
	res, err := h.Broadcasts.SendEmailTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), to)
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailTestSendResultToResource(res)), nil
}

// SMSBroadcastsCreate makes a draft SMS Broadcast.
func (h *Handlers) SMSBroadcastsCreate(ctx context.Context, req *externalapi.CreateSMSBroadcastInput, _ externalapi.SMSBroadcastsCreateParams) (*externalapi.SMSBroadcastResourceHeaders, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.SmsBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastCreated(b)), nil
}

// SMSBroadcastsGet reads an SMS Broadcast with its content.
func (h *Handlers) SMSBroadcastsGet(ctx context.Context, params externalapi.SMSBroadcastsGetParams) (*externalapi.SMSBroadcastsGetOKHeaders, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.SMS, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastETagged(b)), nil
}

// SMSBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) SMSBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateSMSBroadcastInput, params externalapi.SMSBroadcastsUpdateParams) (*externalapi.SMSBroadcastsGetOKHeaders, error) {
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
func (h *Handlers) SMSBroadcastsTestSend(ctx context.Context, req *externalapi.TestSendSMSBroadcastInput, params externalapi.SMSBroadcastsTestSendParams) error {
	to := inputs.SMSTestAddress(req)
	to.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
	return h.Broadcasts.SendSMSTest(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BroadcastID), to)
}

// WhatsappBroadcastsCreate makes a draft WhatsApp Broadcast. Its Test send is the Integration's.
func (h *Handlers) WhatsappBroadcastsCreate(ctx context.Context, req *externalapi.CreateWhatsAppBroadcastInput, _ externalapi.WhatsappBroadcastsCreateParams) (*externalapi.WhatsAppBroadcastResourceHeaders, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.WhatsAppBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastCreated(b)), nil
}

// WhatsappBroadcastsGet reads a WhatsApp Broadcast with its content.
func (h *Handlers) WhatsappBroadcastsGet(ctx context.Context, params externalapi.WhatsappBroadcastsGetParams) (*externalapi.WhatsappBroadcastsGetOKHeaders, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.WhatsApp, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastETagged(b)), nil
}

// WhatsappBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) WhatsappBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateWhatsAppBroadcastInput, params externalapi.WhatsappBroadcastsUpdateParams) (*externalapi.WhatsappBroadcastsGetOKHeaders, error) {
	in, err := inputs.WhatsAppBroadcastUpdate(*req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	b, err := h.Broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), onChannel(channels.WhatsApp, params.BroadcastID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastETagged(b)), nil
}

// TelegramBroadcastsCreate makes a draft Telegram Broadcast.
func (h *Handlers) TelegramBroadcastsCreate(ctx context.Context, req *externalapi.CreateTelegramBroadcastInput, _ externalapi.TelegramBroadcastsCreateParams) (*externalapi.TelegramBroadcastResourceHeaders, error) {
	b, err := h.Broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.TelegramBroadcastCreate(*req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastCreated(b)), nil
}

// TelegramBroadcastsGet reads a Telegram Broadcast with its content.
func (h *Handlers) TelegramBroadcastsGet(ctx context.Context, params externalapi.TelegramBroadcastsGetParams) (*externalapi.TelegramBroadcastsGetOKHeaders, error) {
	b, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(channels.Telegram, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastETagged(b)), nil
}

// TelegramBroadcastsUpdate applies a merge patch to the draft the request's If-Match names (ADR 0222).
func (h *Handlers) TelegramBroadcastsUpdate(ctx context.Context, req *externalapi.UpdateTelegramBroadcastInput, params externalapi.TelegramBroadcastsUpdateParams) (*externalapi.TelegramBroadcastsGetOKHeaders, error) {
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

// A Channel's address runs the lifecycle of its Broadcasts (ADR 0344): each action finds the
// Broadcast on that Channel first, so one of another Channel is a 404 as one that does not exist
// (ADR 0210), then runs the lifecycle operation.

func (h *Handlers) archiveOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.ArchiveOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id)))
}

func (h *Handlers) unarchiveOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.UnarchiveOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id)))
}

func (h *Handlers) scheduleOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, req *externalapi.ScheduleBroadcastInput, ifMatch string) (*externalapi.BroadcastSummaryHeaders, error) {
	in, err := inputs.BroadcastSchedule(req, ifMatch)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.ScheduleAtOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id), in))
}

func (h *Handlers) unscheduleOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.UnscheduleOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id)))
}

func (h *Handlers) cancelOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.CancelOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id)))
}

func (h *Handlers) EmailBroadcastsArchive(ctx context.Context, params externalapi.EmailBroadcastsArchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.archiveOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsUnarchive(ctx context.Context, params externalapi.EmailBroadcastsUnarchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unarchiveOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.EmailBroadcastsScheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.scheduleOn(ctx, channels.Email, params.BroadcastID, req, params.IfMatch)
}

func (h *Handlers) EmailBroadcastsUnschedule(ctx context.Context, params externalapi.EmailBroadcastsUnscheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unscheduleOn(ctx, channels.Email, params.BroadcastID)
}

// EmailBroadcastsCancel ends a sending Broadcast (ADR 0150).
func (h *Handlers) EmailBroadcastsCancel(ctx context.Context, params externalapi.EmailBroadcastsCancelParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.cancelOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsArchive(ctx context.Context, params externalapi.SMSBroadcastsArchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.archiveOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsUnarchive(ctx context.Context, params externalapi.SMSBroadcastsUnarchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unarchiveOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.SMSBroadcastsScheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.scheduleOn(ctx, channels.SMS, params.BroadcastID, req, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsUnschedule(ctx context.Context, params externalapi.SMSBroadcastsUnscheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unscheduleOn(ctx, channels.SMS, params.BroadcastID)
}

// SMSBroadcastsCancel ends a sending Broadcast (ADR 0150).
func (h *Handlers) SMSBroadcastsCancel(ctx context.Context, params externalapi.SMSBroadcastsCancelParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.cancelOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsArchive(ctx context.Context, params externalapi.TelegramBroadcastsArchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.archiveOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsUnarchive(ctx context.Context, params externalapi.TelegramBroadcastsUnarchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unarchiveOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.TelegramBroadcastsScheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.scheduleOn(ctx, channels.Telegram, params.BroadcastID, req, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsUnschedule(ctx context.Context, params externalapi.TelegramBroadcastsUnscheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unscheduleOn(ctx, channels.Telegram, params.BroadcastID)
}

// TelegramBroadcastsCancel ends a sending Broadcast (ADR 0150).
func (h *Handlers) TelegramBroadcastsCancel(ctx context.Context, params externalapi.TelegramBroadcastsCancelParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.cancelOn(ctx, channels.Telegram, params.BroadcastID)
}

// onChannel names a Broadcast as a Channel's own address does (ADR 0210): one of another Channel is
// not found through it.
func onChannel(ch channels.Channel, id externalapi.EntityID) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: ch, ID: resources.EntityKey(id)}
}

func (h *Handlers) WhatsappBroadcastsArchive(ctx context.Context, params externalapi.WhatsappBroadcastsArchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.archiveOn(ctx, channels.WhatsApp, params.BroadcastID)
}

func (h *Handlers) WhatsappBroadcastsUnarchive(ctx context.Context, params externalapi.WhatsappBroadcastsUnarchiveParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unarchiveOn(ctx, channels.WhatsApp, params.BroadcastID)
}

func (h *Handlers) WhatsappBroadcastsSchedule(ctx context.Context, req *externalapi.ScheduleBroadcastInput, params externalapi.WhatsappBroadcastsScheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.scheduleOn(ctx, channels.WhatsApp, params.BroadcastID, req, params.IfMatch)
}

func (h *Handlers) WhatsappBroadcastsUnschedule(ctx context.Context, params externalapi.WhatsappBroadcastsUnscheduleParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.unscheduleOn(ctx, channels.WhatsApp, params.BroadcastID)
}

// WhatsappBroadcastsCancel ends a sending Broadcast (ADR 0150).
func (h *Handlers) WhatsappBroadcastsCancel(ctx context.Context, params externalapi.WhatsappBroadcastsCancelParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.cancelOn(ctx, channels.WhatsApp, params.BroadcastID)
}

func (h *Handlers) pickWinnerOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, req *externalapi.PickBroadcastWinnerInput) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.PickWinnerOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id), resources.EntityKey(req.VariantID)))
}

// EmailBroadcastsPickWinner picks the Winner of a Split test by hand (ADR 0152).
func (h *Handlers) EmailBroadcastsPickWinner(ctx context.Context, req *externalapi.PickBroadcastWinnerInput, params externalapi.EmailBroadcastsPickWinnerParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.pickWinnerOn(ctx, channels.Email, params.BroadcastID, req)
}

// SMSBroadcastsPickWinner picks the Winner of a Split test by hand (ADR 0152).
func (h *Handlers) SMSBroadcastsPickWinner(ctx context.Context, req *externalapi.PickBroadcastWinnerInput, params externalapi.SMSBroadcastsPickWinnerParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.pickWinnerOn(ctx, channels.SMS, params.BroadcastID, req)
}

// TelegramBroadcastsPickWinner picks the Winner of a Split test by hand (ADR 0152).
func (h *Handlers) TelegramBroadcastsPickWinner(ctx context.Context, req *externalapi.PickBroadcastWinnerInput, params externalapi.TelegramBroadcastsPickWinnerParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.pickWinnerOn(ctx, channels.Telegram, params.BroadcastID, req)
}

// WhatsappBroadcastsPickWinner picks the Winner of a Split test by hand (ADR 0152).
func (h *Handlers) WhatsappBroadcastsPickWinner(ctx context.Context, req *externalapi.PickBroadcastWinnerInput, params externalapi.WhatsappBroadcastsPickWinnerParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.pickWinnerOn(ctx, channels.WhatsApp, params.BroadcastID, req)
}
