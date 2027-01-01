package adspend

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/adspendbounds"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Connection of an ad platform reads a period page by page. Each page is written as it comes, over the rows
// an earlier read brought, and says nothing of the campaigns and days that are not on it: another page may
// have them. Only the end of the period tells which the platform no longer reports, and those go to zero.
//
// The rows are named by the ad account and not by the Connection, so a new Connection of the same account goes
// on with the rows of one that was deleted, and does not count them twice.

// ErrPage says that a page holds a row the contract does not allow. None of it is kept.
var ErrPage = validation.Refuse("adspend: a page of the platform is wrong", i18n.ErrorsAdSpendPage)

// Reading is one read of a period of an ad account through a Connection.
type Reading struct {
	ConnectionID int64
	ProviderID   providers.ID
	AccountID    string
	// StartedAt marks the rows of the read. No two reads of an account have the same. Two Connections of one account may
	// read it at once, and the later mark is the one that counts.
	StartedAt time.Time
	// FirstDay and LastDay are midnight UTC of the period's days, both of which count in it.
	FirstDay time.Time
	LastDay  time.Time
}

// ReadRow is what one campaign spent on one day, as the platform gives it.
type ReadRow struct {
	CampaignID string
	// CampaignName is empty when the platform gives none. One that is too long is cut.
	CampaignName string
	Day          time.Time
	Currency     string
	// Spend may have more places than the currency: a platform counts what a click cost in parts of a cent.
	Spend decimal.Decimal
	// Impressions and Clicks are nil when the platform does not tell them.
	Impressions *int64
	Clicks      *int64
}

// checkPage is the rows of a page as they are kept, or ErrPage. That no two are of one campaign and day is the
// contract's, which the provider module holds a page to.
func (r Reading) checkPage(rows []ReadRow) ([]checked, error) {
	out := make([]checked, len(rows))
	for i, row := range rows {
		counts := lo.Compact([]*int64{row.Impressions, row.Clicks})
		if row.CampaignID == "" || len(row.CampaignID) > adspendbounds.AdPlatformIDMaxLength ||
			row.Day.Before(r.FirstDay) || row.Day.After(r.LastDay) ||
			!money.Known(row.Currency) || row.Spend.IsNegative() ||
			lo.SomeBy(counts, func(n *int64) bool { return *n < 0 }) {
			return nil, ErrPage
		}
		out[i] = checked{
			AccountID: r.AccountID, CampaignID: row.CampaignID,
			CampaignName: lo.Substring(row.CampaignName, 0, adspendbounds.AdCampaignNameMaxLength),
			Day:          row.Day, Impressions: row.Impressions, Clicks: row.Clicks,
			spend: money.New(row.Spend, row.Currency),
		}
	}
	return out, nil
}

// given are the rows a person gave, by hand, by file or through the API.
func given() predicate.AdSpend {
	return entadspend.OriginIn(adspendorigin.File, adspendorigin.API, adspendorigin.Manual)
}

// KeepPageInput is a page to keep.
type KeepPageInput struct {
	Rows []ReadRow
	// Settled are the places a Member chose for: of the spend a person gave there for the same campaigns and days,
	// what becomes.
	Settled []adspendoverlap.Settled
}

// KeepPage writes a page of the read in the transaction of ts. One that meets spend a person gave for the same
// campaigns and days in a place without a choice is not written, and the places are returned.
func (m *Module) KeepPage(ctx context.Context, ts *scoped.Scoped, r Reading, in KeepPageInput) ([]Elsewhere, error) {
	rows, err := r.checkPage(in.Rows)
	if err != nil {
		return nil, err
	}
	if err := m.takeTurn(ctx, ts); err != nil {
		return nil, err
	}
	found, err := near(ctx, ts, rows, given())
	if err != nil {
		return nil, err
	}
	choices := lo.SliceToMap(in.Settled, func(s adspendoverlap.Settled) (adspendoverlap.Place, adspendoverlap.Choice) {
		return adspendoverlap.Place{Origin: s.Origin, AccountID: s.AccountID}, s.Choice
	})
	chosen := lo.GroupBy(found, func(h *ent.AdSpend) adspendoverlap.Choice { return choices[placeOf(h)] })
	if unsettled := elsewhereOf(adspendorigin.Connection, rows, chosen[""]); len(unsettled) > 0 {
		return unsettled, nil
	}
	if err := m.removeGiven(ctx, ts, rows, chosen[adspendoverlap.Replace]); err != nil {
		return nil, err
	}
	// Another Connection of the account may have begun a later read, whose figures are the newer ones.
	later, err := near(ctx, ts, rows, r.rows(), entadspend.ReadAtGT(r.StartedAt))
	if err != nil {
		return nil, err
	}
	newer := lo.SliceToMap(later, func(h *ent.AdSpend) (campaignDay, bool) { return byID(h.AccountID, h.CampaignID, h.Day), true })
	rows = lo.Reject(rows, func(row checked, _ int) bool { return newer[row.byID()] })
	return nil, upsert(ctx, ts, source{origin: adspendorigin.Connection, connectionID: &r.ConnectionID, readAt: &r.StartedAt}, rows)
}

// removeGiven deletes those of found, rows a person gave, that are of the campaigns and days of rows. An entry by hand
// with such a day goes whole at once: were only its day deleted, the entry would still tell of it, and a correction of
// the entry would bring it back.
func (m *Module) removeGiven(ctx context.Context, ts *scoped.Scoped, rows []checked, found []*ent.AdSpend) error {
	var ids, entries []int64
	for h := range pairs(rows, found) {
		if h.AdSpendEntryID != nil {
			entries = append(entries, *h.AdSpendEntryID)
		} else {
			ids = append(ids, h.ID)
		}
	}
	for _, id := range slices.Compact(slices.Sorted(slices.Values(entries))) {
		// One that a person deleted meanwhile is gone, as it should be.
		if err := deleteEntry(ctx, ts, id); err != nil && !errors.Is(err, ErrEntryNotFound) {
			return err
		}
	}
	if len(ids) == 0 {
		return nil
	}
	for chunk := range slices.Chunk(ids, writeChunk) {
		if _, err := ts.AdSpend().Delete().Where(entadspend.IDIn(chunk...)).Exec(ctx); err != nil {
			return err
		}
	}
	return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: auditaction.AdSpendDelete, TargetType: entadspend.Label,
		Diff: map[string]any{diffDeleted: len(ids)},
	})
}

// EndPeriod ends a read whose every page was kept, in the transaction of ts: a campaign and day of the period
// that no page had goes to zero and keeps its row. One that a later read of the account brought meanwhile, through
// another Connection, stays.
func (m *Module) EndPeriod(ctx context.Context, ts *scoped.Scoped, r Reading) error {
	if err := m.takeTurn(ctx, ts); err != nil {
		return err
	}
	unreported := entadspend.And(
		r.rows(), entadspend.DayGTE(r.FirstDay), entadspend.DayLTE(r.LastDay),
		entadspend.Or(entadspend.ReadAtIsNil(), entadspend.ReadAtLT(r.StartedAt)),
	)
	// Each figure on its own: one the platform does not tell stays unknown.
	if err := ts.AdSpend().Update().Where(unreported, entadspend.ImpressionsGT(0)).SetImpressions(0).Exec(ctx); err != nil {
		return err
	}
	if err := ts.AdSpend().Update().Where(unreported, entadspend.ClicksGT(0)).SetClicks(0).Exec(ctx); err != nil {
		return err
	}
	// The mark comes last, since it is what the rows are told by. It keeps an earlier read that still runs from
	// writing its figures over the zeros.
	return ts.AdSpend().Update().Where(unreported).SetSpend(decimal.Zero).SetReadAt(r.StartedAt).Exec(ctx)
}

// rows are the rows read of the ad account, whichever Connection of its Provider read them.
func (r Reading) rows() predicate.AdSpend {
	return entadspend.And(
		entadspend.OriginEQ(adspendorigin.Connection), entadspend.AccountID(r.AccountID),
		entadspend.HasConnectionWith(connection.ProviderID(r.ProviderID)),
	)
}
