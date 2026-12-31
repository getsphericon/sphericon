package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteAdSpendReadingsGet reads the state of the reading of a Connection's ad spend (ADR 0427).
func (h *Handlers) SiteAdSpendReadingsGet(ctx context.Context, params siteapi.SiteAdSpendReadingsGetParams) (*siteapi.SiteAdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteAdSpendReadingsTurnOn starts the reading with the whole history.
func (h *Handlers) SiteAdSpendReadingsTurnOn(ctx context.Context, params siteapi.SiteAdSpendReadingsTurnOnParams) (*siteapi.SiteAdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.TurnOn(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteAdSpendReadingsSettleOverlap says what becomes of spend given before, and goes on.
func (h *Handlers) SiteAdSpendReadingsSettleOverlap(ctx context.Context, req *siteapi.SiteSettleAdSpendOverlapInput, params siteapi.SiteAdSpendReadingsSettleOverlapParams) (*siteapi.SiteAdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.SettleOverlap(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), inputs.SettleAdSpendOverlap(req)))
}

// SiteAdSpendReadingsRead reads now, beside the daily read.
func (h *Handlers) SiteAdSpendReadingsRead(ctx context.Context, params siteapi.SiteAdSpendReadingsReadParams) (*siteapi.SiteAdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.ReadNow(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteAdSpendReadingsTurnOff ends the reading and keeps what was read.
func (h *Handlers) SiteAdSpendReadingsTurnOff(ctx context.Context, params siteapi.SiteAdSpendReadingsTurnOffParams) (*siteapi.SiteAdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.TurnOff(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteAdSpendReadingsListSyncRuns lists the reads of the Connection's ad spend.
func (h *Handlers) SiteAdSpendReadingsListSyncRuns(ctx context.Context, params siteapi.SiteAdSpendReadingsListSyncRunsParams) (*siteapi.SiteAdSpendReadingsListSyncRunsOK, error) {
	runs, err := h.AdSpendReadings.ListRuns(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.AdSpendSyncRunsListPage(runs), nil
}

func adSpendReadingAnswer(reading adspendreadings.Reading, err error) (*siteapi.SiteAdSpendReading, error) {
	if err != nil {
		return nil, err
	}
	return resources.AdSpendReading(mapper, reading), nil
}
