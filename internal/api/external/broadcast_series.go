package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A Broadcast series (ADR 0135) is a broadcast that comes again, so it takes the Broadcast scopes: reading
// and authoring (Revert, Deactivate and Archive included) broadcasts:read and broadcasts:write, and Publish,
// which starts the sending, the send-class broadcasts:send (ADR 0016), over MCP with mcp:send. Every
// operation but the list is at its Channel's own address (ADR 0344).

func (h *Handlers) BroadcastSeriesList(ctx context.Context, params externalapi.BroadcastSeriesListParams) (*externalapi.BroadcastSeriesPage, error) {
	page, err := h.Series.List(ctx, auth.TokenScoped(ctx), inputs.BroadcastSeriesList(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastSeriesPage(page), nil
}

// seriesAt names the series of a Channel's own address: one of another Channel is a 404 there (ADR 0210).
func seriesAt(ch channels.Channel, id externalapi.EntityID) series.Address {
	return series.Address{ID: resources.EntityKey(id), Channel: ch}
}

// seriesSummarized answers an action with the series it left.
func seriesSummarized(v series.View, err error) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastSeriesSummarized(v)), nil
}

func (h *Handlers) publishSeriesAt(ctx context.Context, at series.Address, ifMatch string) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	revision, err := response.RevisionOf(ifMatch)
	if err != nil {
		return nil, err
	}
	return seriesSummarized(h.Series.Publish(ctx, auth.TokenScoped(ctx), at, revision))
}

func (h *Handlers) revertSeriesAt(ctx context.Context, at series.Address, ifMatch string) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	revision, err := response.RevisionOf(ifMatch)
	if err != nil {
		return nil, err
	}
	return seriesSummarized(h.Series.Revert(ctx, auth.TokenScoped(ctx), at, &revision))
}

func (h *Handlers) reviewSeriesAt(ctx context.Context, at series.Address) (*externalapi.BroadcastSeriesReview, error) {
	r, err := h.Series.Review(ctx, auth.TokenScoped(ctx), at)
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastSeriesReviewToResource(r)), nil
}

func (h *Handlers) seriesOccurrencesAt(ctx context.Context, at series.Address, page pagination.Params) (*externalapi.BroadcastSeriesOccurrencePage, error) {
	listed, err := h.SeriesOccurrences.List(ctx, auth.TokenScoped(ctx), at, page)
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastSeriesOccurrencePage(listed), nil
}

func (h *Handlers) EmailBroadcastSeriesCreate(ctx context.Context, req *externalapi.CreateEmailBroadcastSeriesInput, _ externalapi.EmailBroadcastSeriesCreateParams) (*externalapi.EmailBroadcastSeriesResourceHeaders, error) {
	v, err := h.Series.Create(ctx, auth.TokenScoped(ctx), inputs.EmailBroadcastSeriesCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastSeriesCreated(v)), nil
}

func (h *Handlers) EmailBroadcastSeriesGet(ctx context.Context, params externalapi.EmailBroadcastSeriesGetParams) (*externalapi.EmailBroadcastSeriesGetOKHeaders, error) {
	v, err := h.Series.Get(ctx, auth.TokenScoped(ctx), seriesAt(channels.Email, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) EmailBroadcastSeriesUpdate(ctx context.Context, req *externalapi.UpdateEmailBroadcastSeriesInput, params externalapi.EmailBroadcastSeriesUpdateParams) (*externalapi.EmailBroadcastSeriesGetOKHeaders, error) {
	in, err := inputs.EmailBroadcastSeriesUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.Series.Update(ctx, auth.TokenScoped(ctx), seriesAt(channels.Email, params.BroadcastSeriesID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) EmailBroadcastSeriesPublish(ctx context.Context, params externalapi.EmailBroadcastSeriesPublishParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.publishSeriesAt(ctx, seriesAt(channels.Email, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) EmailBroadcastSeriesRevert(ctx context.Context, params externalapi.EmailBroadcastSeriesRevertParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.revertSeriesAt(ctx, seriesAt(channels.Email, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) EmailBroadcastSeriesDeactivate(ctx context.Context, params externalapi.EmailBroadcastSeriesDeactivateParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Deactivate(ctx, auth.TokenScoped(ctx), seriesAt(channels.Email, params.BroadcastSeriesID)))
}

func (h *Handlers) EmailBroadcastSeriesArchive(ctx context.Context, params externalapi.EmailBroadcastSeriesArchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Archive(ctx, auth.TokenScoped(ctx), seriesAt(channels.Email, params.BroadcastSeriesID)))
}

func (h *Handlers) EmailBroadcastSeriesUnarchive(ctx context.Context, params externalapi.EmailBroadcastSeriesUnarchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Unarchive(ctx, auth.TokenScoped(ctx), seriesAt(channels.Email, params.BroadcastSeriesID)))
}

func (h *Handlers) EmailBroadcastSeriesReview(ctx context.Context, params externalapi.EmailBroadcastSeriesReviewParams) (*externalapi.BroadcastSeriesReview, error) {
	return h.reviewSeriesAt(ctx, seriesAt(channels.Email, params.BroadcastSeriesID))
}

func (h *Handlers) EmailBroadcastSeriesListOccurrences(ctx context.Context, params externalapi.EmailBroadcastSeriesListOccurrencesParams) (*externalapi.BroadcastSeriesOccurrencePage, error) {
	return h.seriesOccurrencesAt(ctx, seriesAt(channels.Email, params.BroadcastSeriesID), pagination.ParamsOf(params.Page, params.PageSize))
}

func (h *Handlers) SMSBroadcastSeriesCreate(ctx context.Context, req *externalapi.CreateSMSBroadcastSeriesInput, _ externalapi.SMSBroadcastSeriesCreateParams) (*externalapi.SMSBroadcastSeriesResourceHeaders, error) {
	v, err := h.Series.Create(ctx, auth.TokenScoped(ctx), inputs.SmsBroadcastSeriesCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastSeriesCreated(v)), nil
}

func (h *Handlers) SMSBroadcastSeriesGet(ctx context.Context, params externalapi.SMSBroadcastSeriesGetParams) (*externalapi.SMSBroadcastSeriesGetOKHeaders, error) {
	v, err := h.Series.Get(ctx, auth.TokenScoped(ctx), seriesAt(channels.SMS, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) SMSBroadcastSeriesUpdate(ctx context.Context, req *externalapi.UpdateSMSBroadcastSeriesInput, params externalapi.SMSBroadcastSeriesUpdateParams) (*externalapi.SMSBroadcastSeriesGetOKHeaders, error) {
	in, err := inputs.SmsBroadcastSeriesUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.Series.Update(ctx, auth.TokenScoped(ctx), seriesAt(channels.SMS, params.BroadcastSeriesID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) SMSBroadcastSeriesPublish(ctx context.Context, params externalapi.SMSBroadcastSeriesPublishParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.publishSeriesAt(ctx, seriesAt(channels.SMS, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) SMSBroadcastSeriesRevert(ctx context.Context, params externalapi.SMSBroadcastSeriesRevertParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.revertSeriesAt(ctx, seriesAt(channels.SMS, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) SMSBroadcastSeriesDeactivate(ctx context.Context, params externalapi.SMSBroadcastSeriesDeactivateParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Deactivate(ctx, auth.TokenScoped(ctx), seriesAt(channels.SMS, params.BroadcastSeriesID)))
}

func (h *Handlers) SMSBroadcastSeriesArchive(ctx context.Context, params externalapi.SMSBroadcastSeriesArchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Archive(ctx, auth.TokenScoped(ctx), seriesAt(channels.SMS, params.BroadcastSeriesID)))
}

func (h *Handlers) SMSBroadcastSeriesUnarchive(ctx context.Context, params externalapi.SMSBroadcastSeriesUnarchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Unarchive(ctx, auth.TokenScoped(ctx), seriesAt(channels.SMS, params.BroadcastSeriesID)))
}

func (h *Handlers) SMSBroadcastSeriesReview(ctx context.Context, params externalapi.SMSBroadcastSeriesReviewParams) (*externalapi.BroadcastSeriesReview, error) {
	return h.reviewSeriesAt(ctx, seriesAt(channels.SMS, params.BroadcastSeriesID))
}

func (h *Handlers) SMSBroadcastSeriesListOccurrences(ctx context.Context, params externalapi.SMSBroadcastSeriesListOccurrencesParams) (*externalapi.BroadcastSeriesOccurrencePage, error) {
	return h.seriesOccurrencesAt(ctx, seriesAt(channels.SMS, params.BroadcastSeriesID), pagination.ParamsOf(params.Page, params.PageSize))
}

func (h *Handlers) WhatsappBroadcastSeriesCreate(ctx context.Context, req *externalapi.CreateWhatsAppBroadcastSeriesInput, _ externalapi.WhatsappBroadcastSeriesCreateParams) (*externalapi.WhatsAppBroadcastSeriesResourceHeaders, error) {
	v, err := h.Series.Create(ctx, auth.TokenScoped(ctx), inputs.WhatsAppBroadcastSeriesCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastSeriesCreated(v)), nil
}

func (h *Handlers) WhatsappBroadcastSeriesGet(ctx context.Context, params externalapi.WhatsappBroadcastSeriesGetParams) (*externalapi.WhatsappBroadcastSeriesGetOKHeaders, error) {
	v, err := h.Series.Get(ctx, auth.TokenScoped(ctx), seriesAt(channels.WhatsApp, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) WhatsappBroadcastSeriesUpdate(ctx context.Context, req *externalapi.UpdateWhatsAppBroadcastSeriesInput, params externalapi.WhatsappBroadcastSeriesUpdateParams) (*externalapi.WhatsappBroadcastSeriesGetOKHeaders, error) {
	in, err := inputs.WhatsAppBroadcastSeriesUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.Series.Update(ctx, auth.TokenScoped(ctx), seriesAt(channels.WhatsApp, params.BroadcastSeriesID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) WhatsappBroadcastSeriesPublish(ctx context.Context, params externalapi.WhatsappBroadcastSeriesPublishParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.publishSeriesAt(ctx, seriesAt(channels.WhatsApp, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) WhatsappBroadcastSeriesRevert(ctx context.Context, params externalapi.WhatsappBroadcastSeriesRevertParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.revertSeriesAt(ctx, seriesAt(channels.WhatsApp, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) WhatsappBroadcastSeriesDeactivate(ctx context.Context, params externalapi.WhatsappBroadcastSeriesDeactivateParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Deactivate(ctx, auth.TokenScoped(ctx), seriesAt(channels.WhatsApp, params.BroadcastSeriesID)))
}

func (h *Handlers) WhatsappBroadcastSeriesArchive(ctx context.Context, params externalapi.WhatsappBroadcastSeriesArchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Archive(ctx, auth.TokenScoped(ctx), seriesAt(channels.WhatsApp, params.BroadcastSeriesID)))
}

func (h *Handlers) WhatsappBroadcastSeriesUnarchive(ctx context.Context, params externalapi.WhatsappBroadcastSeriesUnarchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Unarchive(ctx, auth.TokenScoped(ctx), seriesAt(channels.WhatsApp, params.BroadcastSeriesID)))
}

func (h *Handlers) WhatsappBroadcastSeriesReview(ctx context.Context, params externalapi.WhatsappBroadcastSeriesReviewParams) (*externalapi.BroadcastSeriesReview, error) {
	return h.reviewSeriesAt(ctx, seriesAt(channels.WhatsApp, params.BroadcastSeriesID))
}

func (h *Handlers) WhatsappBroadcastSeriesListOccurrences(ctx context.Context, params externalapi.WhatsappBroadcastSeriesListOccurrencesParams) (*externalapi.BroadcastSeriesOccurrencePage, error) {
	return h.seriesOccurrencesAt(ctx, seriesAt(channels.WhatsApp, params.BroadcastSeriesID), pagination.ParamsOf(params.Page, params.PageSize))
}

func (h *Handlers) TelegramBroadcastSeriesCreate(ctx context.Context, req *externalapi.CreateTelegramBroadcastSeriesInput, _ externalapi.TelegramBroadcastSeriesCreateParams) (*externalapi.TelegramBroadcastSeriesResourceHeaders, error) {
	v, err := h.Series.Create(ctx, auth.TokenScoped(ctx), inputs.TelegramBroadcastSeriesCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastSeriesCreated(v)), nil
}

func (h *Handlers) TelegramBroadcastSeriesGet(ctx context.Context, params externalapi.TelegramBroadcastSeriesGetParams) (*externalapi.TelegramBroadcastSeriesGetOKHeaders, error) {
	v, err := h.Series.Get(ctx, auth.TokenScoped(ctx), seriesAt(channels.Telegram, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) TelegramBroadcastSeriesUpdate(ctx context.Context, req *externalapi.UpdateTelegramBroadcastSeriesInput, params externalapi.TelegramBroadcastSeriesUpdateParams) (*externalapi.TelegramBroadcastSeriesGetOKHeaders, error) {
	in, err := inputs.TelegramBroadcastSeriesUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.Series.Update(ctx, auth.TokenScoped(ctx), seriesAt(channels.Telegram, params.BroadcastSeriesID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastSeriesETagged(v)), nil
}

func (h *Handlers) TelegramBroadcastSeriesPublish(ctx context.Context, params externalapi.TelegramBroadcastSeriesPublishParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.publishSeriesAt(ctx, seriesAt(channels.Telegram, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) TelegramBroadcastSeriesRevert(ctx context.Context, params externalapi.TelegramBroadcastSeriesRevertParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return h.revertSeriesAt(ctx, seriesAt(channels.Telegram, params.BroadcastSeriesID), params.IfMatch)
}

func (h *Handlers) TelegramBroadcastSeriesDeactivate(ctx context.Context, params externalapi.TelegramBroadcastSeriesDeactivateParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Deactivate(ctx, auth.TokenScoped(ctx), seriesAt(channels.Telegram, params.BroadcastSeriesID)))
}

func (h *Handlers) TelegramBroadcastSeriesArchive(ctx context.Context, params externalapi.TelegramBroadcastSeriesArchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Archive(ctx, auth.TokenScoped(ctx), seriesAt(channels.Telegram, params.BroadcastSeriesID)))
}

func (h *Handlers) TelegramBroadcastSeriesUnarchive(ctx context.Context, params externalapi.TelegramBroadcastSeriesUnarchiveParams) (*externalapi.BroadcastSeriesSummaryHeaders, error) {
	return seriesSummarized(h.Series.Unarchive(ctx, auth.TokenScoped(ctx), seriesAt(channels.Telegram, params.BroadcastSeriesID)))
}

func (h *Handlers) TelegramBroadcastSeriesReview(ctx context.Context, params externalapi.TelegramBroadcastSeriesReviewParams) (*externalapi.BroadcastSeriesReview, error) {
	return h.reviewSeriesAt(ctx, seriesAt(channels.Telegram, params.BroadcastSeriesID))
}

func (h *Handlers) TelegramBroadcastSeriesListOccurrences(ctx context.Context, params externalapi.TelegramBroadcastSeriesListOccurrencesParams) (*externalapi.BroadcastSeriesOccurrencePage, error) {
	return h.seriesOccurrencesAt(ctx, seriesAt(channels.Telegram, params.BroadcastSeriesID), pagination.ParamsOf(params.Page, params.PageSize))
}
