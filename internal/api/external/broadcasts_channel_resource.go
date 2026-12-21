package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The report, review and Segment of a Broadcast are read and written at its Channel's own address
// (ADR 0344). Each finds the Broadcast on that Channel first (onItsChannel), so one of another
// Channel is a 404 as one that does not exist (ADR 0210), then does what the flat operation does.

func (h *Handlers) reviewOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	r, err := h.Broadcasts.Review(ctx, auth.TokenScoped(ctx), key)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReviewToResource(r)
	return &res, nil
}

func (h *Handlers) reportOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastReport, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	r, err := h.BroadcastViews.Report(ctx, auth.TokenScoped(ctx), key)
	if err != nil {
		return nil, err
	}
	res := mapper.BroadcastReportToResource(r)
	return &res, nil
}

func (h *Handlers) getSegmentOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.Get(ctx, auth.TokenScoped(ctx), key))
}

func (h *Handlers) setSegmentOn(ctx context.Context, ch channels.Channel, req *externalapi.SetBroadcastSegmentInput, id externalapi.EntityID, ifMatch string) (*externalapi.BroadcastSummaryHeaders, error) {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return nil, err
	}
	in, err := inputs.BroadcastSetSegment(req, ifMatch)
	if err != nil {
		return nil, err
	}
	return summarized(h.BroadcastViews.SetSegment(ctx, auth.TokenScoped(ctx), key, in))
}

func (h *Handlers) clearSegmentOn(ctx context.Context, ch channels.Channel, id externalapi.EntityID, ifMatch string) error {
	key, err := h.onItsChannel(ctx, ch, id)
	if err != nil {
		return err
	}
	revision, err := response.RevisionOf(ifMatch)
	if err != nil {
		return err
	}
	_, err = h.Broadcasts.ClearSegment(ctx, auth.TokenScoped(ctx), key, revision)
	return err
}

func (h *Handlers) EmailBroadcastsReview(ctx context.Context, params externalapi.EmailBroadcastsReviewParams) (externalapi.EmailBroadcastsReviewRes, error) {
	return h.reviewOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsReport(ctx context.Context, params externalapi.EmailBroadcastsReportParams) (externalapi.EmailBroadcastsReportRes, error) {
	return h.reportOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsGetSegment(ctx context.Context, params externalapi.EmailBroadcastsGetSegmentParams) (externalapi.EmailBroadcastsGetSegmentRes, error) {
	return h.getSegmentOn(ctx, channels.Email, params.BroadcastID)
}

func (h *Handlers) EmailBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.EmailBroadcastsSetSegmentParams) (externalapi.EmailBroadcastsSetSegmentRes, error) {
	return h.setSegmentOn(ctx, channels.Email, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) EmailBroadcastsDeleteSegment(ctx context.Context, params externalapi.EmailBroadcastsDeleteSegmentParams) (externalapi.EmailBroadcastsDeleteSegmentRes, error) {
	if err := h.clearSegmentOn(ctx, channels.Email, params.BroadcastID, params.IfMatch); err != nil {
		return nil, err
	}
	return &externalapi.EmailBroadcastsDeleteSegmentNoContent{}, nil
}

func (h *Handlers) SMSBroadcastsReview(ctx context.Context, params externalapi.SMSBroadcastsReviewParams) (externalapi.SMSBroadcastsReviewRes, error) {
	return h.reviewOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsReport(ctx context.Context, params externalapi.SMSBroadcastsReportParams) (externalapi.SMSBroadcastsReportRes, error) {
	return h.reportOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsGetSegment(ctx context.Context, params externalapi.SMSBroadcastsGetSegmentParams) (externalapi.SMSBroadcastsGetSegmentRes, error) {
	return h.getSegmentOn(ctx, channels.SMS, params.BroadcastID)
}

func (h *Handlers) SMSBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.SMSBroadcastsSetSegmentParams) (externalapi.SMSBroadcastsSetSegmentRes, error) {
	return h.setSegmentOn(ctx, channels.SMS, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) SMSBroadcastsDeleteSegment(ctx context.Context, params externalapi.SMSBroadcastsDeleteSegmentParams) (externalapi.SMSBroadcastsDeleteSegmentRes, error) {
	if err := h.clearSegmentOn(ctx, channels.SMS, params.BroadcastID, params.IfMatch); err != nil {
		return nil, err
	}
	return &externalapi.SMSBroadcastsDeleteSegmentNoContent{}, nil
}

func (h *Handlers) TelegramBroadcastsReview(ctx context.Context, params externalapi.TelegramBroadcastsReviewParams) (externalapi.TelegramBroadcastsReviewRes, error) {
	return h.reviewOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsReport(ctx context.Context, params externalapi.TelegramBroadcastsReportParams) (externalapi.TelegramBroadcastsReportRes, error) {
	return h.reportOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsGetSegment(ctx context.Context, params externalapi.TelegramBroadcastsGetSegmentParams) (externalapi.TelegramBroadcastsGetSegmentRes, error) {
	return h.getSegmentOn(ctx, channels.Telegram, params.BroadcastID)
}

func (h *Handlers) TelegramBroadcastsSetSegment(ctx context.Context, req *externalapi.SetBroadcastSegmentInput, params externalapi.TelegramBroadcastsSetSegmentParams) (externalapi.TelegramBroadcastsSetSegmentRes, error) {
	return h.setSegmentOn(ctx, channels.Telegram, req, params.BroadcastID, params.IfMatch)
}

func (h *Handlers) TelegramBroadcastsDeleteSegment(ctx context.Context, params externalapi.TelegramBroadcastsDeleteSegmentParams) (externalapi.TelegramBroadcastsDeleteSegmentRes, error) {
	if err := h.clearSegmentOn(ctx, channels.Telegram, params.BroadcastID, params.IfMatch); err != nil {
		return nil, err
	}
	return &externalapi.TelegramBroadcastsDeleteSegmentNoContent{}, nil
}
