package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The pages of the Broadcast series (ADR 0135). What every Channel shares is found by the series' id alone;
// its definition is read and saved at its Channel's own address (ADR 0210).

// seriesOf names a series of any Channel.
func seriesOf(id siteapi.EntityID) series.Address {
	return series.Address{ID: resources.EntityKey(id)}
}

// seriesOn names a series of the Channel: one of another Channel is a 404 there.
func seriesOn(ch channels.Channel, id siteapi.EntityID) series.Address {
	return series.Address{ID: resources.EntityKey(id), Channel: ch}
}

// seriesAnswered answers an action with the series it left.
func seriesAnswered(v series.View, err error) (*siteapi.SiteBroadcastSeriesResource, error) {
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteBroadcastSeriesList(ctx context.Context, params siteapi.SiteBroadcastSeriesListParams) (*siteapi.SiteBroadcastSeriesListOK, error) {
	page, err := h.Series.List(ctx, workspaceScope(ctx), inputs.BroadcastSeriesList(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastSeriesListPage(page), nil
}

// SiteBroadcastSeriesCreate makes a series inactive, with nothing written yet.
func (h *Handlers) SiteBroadcastSeriesCreate(ctx context.Context, req *siteapi.SiteCreateBroadcastSeriesInput, _ siteapi.SiteBroadcastSeriesCreateParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Create(ctx, workspaceScope(ctx), inputs.BroadcastSeriesCreate(req)))
}

func (h *Handlers) SiteBroadcastSeriesGet(ctx context.Context, params siteapi.SiteBroadcastSeriesGetParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Get(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID)))
}

// SiteBroadcastSeriesPublish makes the revision the Member reviewed live: issues go out from now on.
func (h *Handlers) SiteBroadcastSeriesPublish(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteBroadcastSeriesPublishParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Publish(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID), int64(req.Revision)))
}

// SiteBroadcastSeriesReview reads what the next Publish would approve (ADR 0132).
func (h *Handlers) SiteBroadcastSeriesReview(ctx context.Context, params siteapi.SiteBroadcastSeriesReviewParams) (*siteapi.SiteBroadcastSeriesReview, error) {
	r, err := h.Series.Review(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastSeriesReviewToResource(r)), nil
}

// SiteBroadcastSeriesRevert drops the draft: the live version is again the latest.
func (h *Handlers) SiteBroadcastSeriesRevert(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteBroadcastSeriesRevertParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Revert(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID), new(int64(req.Revision))))
}

func (h *Handlers) SiteBroadcastSeriesDeactivate(ctx context.Context, params siteapi.SiteBroadcastSeriesDeactivateParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Deactivate(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID)))
}

func (h *Handlers) SiteBroadcastSeriesArchive(ctx context.Context, params siteapi.SiteBroadcastSeriesArchiveParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Archive(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID)))
}

func (h *Handlers) SiteBroadcastSeriesUnarchive(ctx context.Context, params siteapi.SiteBroadcastSeriesUnarchiveParams) (*siteapi.SiteBroadcastSeriesResource, error) {
	return seriesAnswered(h.Series.Unarchive(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID)))
}

// SiteBroadcastSeriesListOccurrences lists what each occurrence came to, its issue with the figures or the
// reason it was skipped.
func (h *Handlers) SiteBroadcastSeriesListOccurrences(ctx context.Context, params siteapi.SiteBroadcastSeriesListOccurrencesParams) (*siteapi.SiteBroadcastSeriesListOccurrencesOK, error) {
	page, err := h.SeriesOccurrences.List(ctx, workspaceScope(ctx), seriesOf(params.BroadcastSeriesID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastSeriesListOccurrencesPage(page), nil
}

func (h *Handlers) SiteEmailBroadcastSeriesGet(ctx context.Context, params siteapi.SiteEmailBroadcastSeriesGetParams) (*siteapi.SiteEmailBroadcastSeriesResource, error) {
	v, err := h.Series.Get(ctx, workspaceScope(ctx), seriesOn(channels.Email, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteEmailBroadcastSeriesUpdate(ctx context.Context, req *siteapi.SiteUpdateEmailBroadcastSeriesInput, params siteapi.SiteEmailBroadcastSeriesUpdateParams) (*siteapi.SiteEmailBroadcastSeriesResource, error) {
	v, err := h.Series.Update(ctx, workspaceScope(ctx), seriesOn(channels.Email, params.BroadcastSeriesID), inputs.EmailBroadcastSeriesUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteSMSBroadcastSeriesGet(ctx context.Context, params siteapi.SiteSMSBroadcastSeriesGetParams) (*siteapi.SiteSMSBroadcastSeriesResource, error) {
	v, err := h.Series.Get(ctx, workspaceScope(ctx), seriesOn(channels.SMS, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteSMSBroadcastSeriesUpdate(ctx context.Context, req *siteapi.SiteUpdateSMSBroadcastSeriesInput, params siteapi.SiteSMSBroadcastSeriesUpdateParams) (*siteapi.SiteSMSBroadcastSeriesResource, error) {
	v, err := h.Series.Update(ctx, workspaceScope(ctx), seriesOn(channels.SMS, params.BroadcastSeriesID), inputs.SmsBroadcastSeriesUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteWhatsAppBroadcastSeriesGet(ctx context.Context, params siteapi.SiteWhatsAppBroadcastSeriesGetParams) (*siteapi.SiteWhatsAppBroadcastSeriesResource, error) {
	v, err := h.Series.Get(ctx, workspaceScope(ctx), seriesOn(channels.WhatsApp, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteWhatsAppBroadcastSeriesUpdate(ctx context.Context, req *siteapi.SiteUpdateWhatsAppBroadcastSeriesInput, params siteapi.SiteWhatsAppBroadcastSeriesUpdateParams) (*siteapi.SiteWhatsAppBroadcastSeriesResource, error) {
	v, err := h.Series.Update(ctx, workspaceScope(ctx), seriesOn(channels.WhatsApp, params.BroadcastSeriesID), inputs.WhatsAppBroadcastSeriesUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteTelegramBroadcastSeriesGet(ctx context.Context, params siteapi.SiteTelegramBroadcastSeriesGetParams) (*siteapi.SiteTelegramBroadcastSeriesResource, error) {
	v, err := h.Series.Get(ctx, workspaceScope(ctx), seriesOn(channels.Telegram, params.BroadcastSeriesID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastSeriesToResource(v)), nil
}

func (h *Handlers) SiteTelegramBroadcastSeriesUpdate(ctx context.Context, req *siteapi.SiteUpdateTelegramBroadcastSeriesInput, params siteapi.SiteTelegramBroadcastSeriesUpdateParams) (*siteapi.SiteTelegramBroadcastSeriesResource, error) {
	v, err := h.Series.Update(ctx, workspaceScope(ctx), seriesOn(channels.Telegram, params.BroadcastSeriesID), inputs.TelegramBroadcastSeriesUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramBroadcastSeriesToResource(v)), nil
}
