package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AdSpendReadingsGet reads the state of the reading of a Connection's ad spend (ADR 0427).
func (h *Handlers) AdSpendReadingsGet(ctx context.Context, params externalapi.AdSpendReadingsGetParams) (*externalapi.AdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// AdSpendReadingsTurnOn starts the reading with the whole history.
func (h *Handlers) AdSpendReadingsTurnOn(ctx context.Context, params externalapi.AdSpendReadingsTurnOnParams) (*externalapi.AdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.TurnOn(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// AdSpendReadingsSettleOverlap says what becomes of spend given before, and goes on.
func (h *Handlers) AdSpendReadingsSettleOverlap(ctx context.Context, req *externalapi.SettleAdSpendOverlapInput, params externalapi.AdSpendReadingsSettleOverlapParams) (*externalapi.AdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.SettleOverlap(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), inputs.SettleAdSpendOverlap(req)))
}

// AdSpendReadingsRead reads now, beside the daily read.
func (h *Handlers) AdSpendReadingsRead(ctx context.Context, params externalapi.AdSpendReadingsReadParams) (*externalapi.AdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.ReadNow(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// AdSpendReadingsTurnOff ends the reading and keeps what was read.
func (h *Handlers) AdSpendReadingsTurnOff(ctx context.Context, params externalapi.AdSpendReadingsTurnOffParams) (*externalapi.AdSpendReading, error) {
	return adSpendReadingAnswer(h.AdSpendReadings.TurnOff(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// AdSpendReadingsListSyncRuns lists the reads of the Connection's ad spend.
func (h *Handlers) AdSpendReadingsListSyncRuns(ctx context.Context, params externalapi.AdSpendReadingsListSyncRunsParams) (*externalapi.SyncRunPage, error) {
	runs, err := h.AdSpendReadings.ListRuns(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SyncRunPage(runs), nil
}

func adSpendReadingAnswer(reading adspendreadings.Reading, err error) (*externalapi.AdSpendReading, error) {
	if err != nil {
		return nil, err
	}
	return resources.AdSpendReading(mapper, reading), nil
}
