package external

import (
	"context"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The report, review and Segment of a Broadcast are read and written at its Channel's own address
// (ADR 0344). Each finds the Broadcast on that Channel first (the domain's `...On` operations), so one of another
// Channel is a 404 as one that does not exist (ADR 0210), then does what the flat operation does.

// reviewOn reads the review, its warnings of the maximums per 24 hours judged at the planned start
// `at` names (ADR 0272).
func (h *Handlers) reviewOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, at externalapi.OptTimestamp) (*externalapi.BroadcastReview, error) {
	var planned broadcasts.Schedule
	if v, ok := at.Get(); ok {
		planned = broadcasts.Moment{At: time.Time(v)}
	}
	r, err := h.Broadcasts.ReviewOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id), broadcasts.ReviewInput{Planned: planned})
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastReviewToResource(r)), nil
}

func (h *Handlers) reportOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastReport, error) {
	r, err := h.BroadcastViews.ReportOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastReportToResource(r)), nil
}

func (h *Handlers) getSegmentOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	return summarized(h.BroadcastViews.SummaryOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id)))
}

func (h *Handlers) setSegmentOn(ctx context.Context, ch channels.Channel, req *externalapi.SetBroadcastSegmentInput, id externalapi.EntityID, ifMatch string) (*externalapi.BroadcastSummaryHeaders, error) {
	in, err := inputs.BroadcastSetSegment(req, ifMatch)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.SetSegmentOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id), in))
}

func (h *Handlers) clearSegmentOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, ifMatch string) error {
	revision, err := response.RevisionOf(ifMatch)
	if err != nil {
		return err
	}
	_, err = h.Broadcasts.ClearSegmentOn(ctx, auth.TokenScoped(ctx), onChannel(ch, id), revision)
	return err
}

func (h *Handlers) EmailBroadcastsReview(ctx context.Context, params externalapi.EmailBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.reviewOn(ctx, channels.Email, params.BroadcastID, params.At)
}

func (h *Handlers) EmailBroadcastsReport(ctx context.Context, params externalapi.EmailBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.reportOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsGetSegment(ctx context.Context, params externalapi.EmailBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.getSegmentOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.EmailBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.setSegmentOn(ctx, channels.Email, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) EmailBroadcastsDeleteSegment(ctx context.Context, params externalapi.EmailBroadcastsDeleteSegmentParams) error {
	return h.clearSegmentOn(ctx, channels.Email, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsReview(ctx context.Context, params externalapi.SMSBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.reviewOn(ctx, channels.SMS, params.BroadcastID, params.At)
}

func (h *Handlers) SMSBroadcastsReport(ctx context.Context, params externalapi.SMSBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.reportOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsGetSegment(ctx context.Context, params externalapi.SMSBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.getSegmentOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.SMSBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.setSegmentOn(ctx, channels.SMS, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsDeleteSegment(ctx context.Context, params externalapi.SMSBroadcastsDeleteSegmentParams) error {
	return h.clearSegmentOn(ctx, channels.SMS, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsReview(ctx context.Context, params externalapi.TelegramBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.reviewOn(ctx, channels.Telegram, params.BroadcastID, params.At)
}

func (h *Handlers) TelegramBroadcastsReport(ctx context.Context, params externalapi.TelegramBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.reportOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsGetSegment(ctx context.Context, params externalapi.TelegramBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.getSegmentOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.TelegramBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.setSegmentOn(ctx, channels.Telegram, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsDeleteSegment(ctx context.Context, params externalapi.TelegramBroadcastsDeleteSegmentParams) error {
	return h.clearSegmentOn(ctx, channels.Telegram, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) WhatsappBroadcastsReview(ctx context.Context, params externalapi.WhatsappBroadcastsReviewParams) (*externalapi.BroadcastReview, error) {
	return h.reviewOn(ctx, channels.WhatsApp, params.BroadcastID, params.At)
}

func (h *Handlers) WhatsappBroadcastsReport(ctx context.Context, params externalapi.WhatsappBroadcastsReportParams) (*externalapi.BroadcastReport, error) {
	return h.reportOn(ctx, channels.WhatsApp, params.BroadcastID)
}

func (h *Handlers) WhatsappBroadcastsGetSegment(ctx context.Context, params externalapi.WhatsappBroadcastsGetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.getSegmentOn(ctx, channels.WhatsApp, params.BroadcastID)
}

func (h *Handlers) WhatsappBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.WhatsappBroadcastsSetSegmentParams) (*externalapi.BroadcastSummaryHeaders, error) {
	return h.setSegmentOn(ctx, channels.WhatsApp, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) WhatsappBroadcastsDeleteSegment(ctx context.Context, params externalapi.WhatsappBroadcastsDeleteSegmentParams) error {
	return h.clearSegmentOn(ctx, channels.WhatsApp, params.BroadcastID, params.IfMatch)
}
