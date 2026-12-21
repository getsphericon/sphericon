package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The report, review and Segment of a Broadcast are read and written at its Channel's own address
// (ADR 0344). Each handler first finds the Broadcast on that Channel, so one of another Channel is a
// 404 as one that does not exist (ADR 0210), then does what the flat operation does.

// onChannelExists is ErrNotFound for a Broadcast that is not on the Channel.
func (h *Handlers) onChannelExists(ctx context.Context, ch channels.Channel, id externalapi.EntityID) error {
	_, err := h.Broadcasts.GetOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id))
	return err
}

// channelReview is BroadcastsReview on a Channel's Broadcast.
func (h *Handlers) channelReview(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
	if err := h.onChannelExists(ctx, ch, id); err != nil {
		return nil, err
	}
	return h.BroadcastsReview(ctx, externalapi.BroadcastsReviewParams{BroadcastID: id})
}

// channelReport is BroadcastsReport on a Channel's Broadcast.
func (h *Handlers) channelReport(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastReport, error) {
	if err := h.onChannelExists(ctx, ch, id); err != nil {
		return nil, err
	}
	return h.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastID: id})
}

// channelGetSegment is BroadcastsGetSegment on a Channel's Broadcast.
func (h *Handlers) channelGetSegment(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	if err := h.onChannelExists(ctx, ch, id); err != nil {
		return nil, err
	}
	return h.BroadcastsGetSegment(ctx, externalapi.BroadcastsGetSegmentParams{BroadcastID: id})
}

// channelSetSegment is BroadcastsSetSegment on a Channel's Broadcast.
func (h *Handlers) channelSetSegment(ctx context.Context, ch channels.Channel, req *externalapi.SetBroadcastSegmentInput, id externalapi.EntityID, ifMatch string) (*externalapi.BroadcastSummaryHeaders, error) {
	if err := h.onChannelExists(ctx, ch, id); err != nil {
		return nil, err
	}
	return h.BroadcastsSetSegment(ctx, req, externalapi.BroadcastsSetSegmentParams{BroadcastID: id, IfMatch: ifMatch})
}

// channelDeleteSegment is BroadcastsDeleteSegment on a Channel's Broadcast.
func (h *Handlers) channelDeleteSegment(ctx context.Context, ch channels.Channel, id externalapi.EntityID, ifMatch string) error {
	if err := h.onChannelExists(ctx, ch, id); err != nil {
		return err
	}
	return h.BroadcastsDeleteSegment(ctx, externalapi.BroadcastsDeleteSegmentParams{BroadcastID: id, IfMatch: ifMatch})
}

func (h *Handlers) EmailBroadcastsReview(ctx context.Context, params externalapi.EmailBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.channelReview(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsReport(ctx context.Context, params externalapi.EmailBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.channelReport(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsGetSegment(ctx context.Context, params externalapi.EmailBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelGetSegment(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.EmailBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelSetSegment(ctx, channels.Email, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) EmailBroadcastsDeleteSegment(ctx context.Context, params externalapi.EmailBroadcastsDeleteSegmentParams) error {
	return h.channelDeleteSegment(ctx, channels.Email, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsReview(ctx context.Context, params externalapi.SMSBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.channelReview(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsReport(ctx context.Context, params externalapi.SMSBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.channelReport(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsGetSegment(ctx context.Context, params externalapi.SMSBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelGetSegment(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.SMSBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelSetSegment(ctx, channels.SMS, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsDeleteSegment(ctx context.Context, params externalapi.SMSBroadcastsDeleteSegmentParams) error {
	return h.channelDeleteSegment(ctx, channels.SMS, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsReview(ctx context.Context, params externalapi.TelegramBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.channelReview(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsReport(ctx context.Context, params externalapi.TelegramBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.channelReport(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsGetSegment(ctx context.Context, params externalapi.TelegramBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelGetSegment(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.TelegramBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.channelSetSegment(ctx, channels.Telegram, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsDeleteSegment(ctx context.Context, params externalapi.TelegramBroadcastsDeleteSegmentParams) error {
	return h.channelDeleteSegment(ctx, channels.Telegram, params.BroadcastID, params.IfMatch)
}
