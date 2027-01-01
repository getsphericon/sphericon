package adspend

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendentry"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
)

// maxPeriodDays is the longest period of an entry, a leap year: an even part of a longer one says
// little of any of its days.
const maxPeriodDays = 366

// Refusals of an entry by hand.
var (
	// ErrEntryNotFound: no such entry in this Workspace.
	ErrEntryNotFound = validation.NotFound("adspend: entry not found", i18n.ErrorsAdSpendEntryNotFound)
	// ErrPeriodReversed: the last day is before the first.
	ErrPeriodReversed = validation.RefuseField(fieldname.LastDay, "adspend: the period is reversed", i18n.ErrorsAdSpendPeriodReversed)
	// ErrPeriodTooLong: the period has more than maxPeriodDays (Args "Max").
	ErrPeriodTooLong = validation.RefuseField(fieldname.LastDay, "adspend: the period is too long", i18n.ErrorsAdSpendPeriodTooLong)
)

// EntryInput is what a Member enters: what a campaign spent over a period.
type EntryInput struct {
	CampaignName string
	// CampaignID is the campaign's id at its platform, empty when the Member gives none.
	CampaignID string
	// FirstDay and LastDay are midnight UTC of the period's days, both of which count in it.
	FirstDay time.Time
	LastDay  time.Time
	Currency string
	// Spend is the whole amount, a decimal in the main unit of the currency.
	Spend json.Number
}

// period is an entry that was checked: its rows, one for each day in the order of the days, whose
// amounts add up to spend.
type period struct {
	EntryInput

	spend money.Amount
	rows  []checked
}

// checkEntry is the entry as it is kept with the rows of its days, or every field of it that is refused.
func checkEntry(in EntryInput) (period, error) {
	in.CampaignName, in.CampaignID = strings.TrimSpace(in.CampaignName), strings.TrimSpace(in.CampaignID)
	spend, amountErr := amount(in.Spend, in.Currency)
	if err := validation.Fields(checkEntryCampaign(in), checkPeriod(in.FirstDay, in.LastDay), amountErr); err != nil {
		return period{}, err
	}
	p := period{EntryInput: in, spend: spend}
	for i, part := range spend.Split(daysOf(in.FirstDay, in.LastDay)) {
		p.rows = append(p.rows, checked{
			CampaignID: in.CampaignID, CampaignName: in.CampaignName, Day: in.FirstDay.AddDate(0, 0, i),
			spend: part,
		})
	}
	return p, nil
}

// checkEntryCampaign is checkCampaign for an entry, which always has the campaign's name: a person
// reads it in the list.
func checkEntryCampaign(in EntryInput) error {
	if in.CampaignName == "" {
		return ErrCampaignRequired
	}
	return checkCampaign(in.CampaignID, in.CampaignName)
}

func checkPeriod(first, last time.Time) error {
	switch days := daysOf(first, last); {
	case days < 1:
		return ErrPeriodReversed
	case days > maxPeriodDays:
		return ErrPeriodTooLong.Args(map[string]any{"Max": maxPeriodDays})
	}
	return nil
}

// daysOf is how many days a period has, below 1 for a reversed one.
func daysOf(first, last time.Time) int { return int(last.Sub(first)/(24*time.Hour)) + 1 }

// PreviewEntry says where else spend of the campaign is held on the days of an entry. It refuses what is
// wrong in the entry itself, and keeps nothing.
func (m *Module) PreviewEntry(ctx context.Context, s *scoped.Scoped, in EntryInput) ([]Elsewhere, error) {
	p, err := checkEntry(in)
	if err != nil {
		return nil, err
	}
	found, err := near(ctx, s, p.rows)
	if err != nil {
		return nil, err
	}
	return elsewhereOf(adspendorigin.Manual, p.rows, found), nil
}

// takeDays waits for the turn to write the days of p, and refuses them as ErrDaysTaken when another
// entry has one under the campaign's name and only one of the two gives its id. Two entries with the
// same id, or with none, are the constraints' to refuse.
func (m *Module) takeDays(ctx context.Context, ts *scoped.Scoped, p period, others ...predicate.AdSpend) error {
	if err := m.takeTurn(ctx, ts); err != nil {
		return err
	}
	oneID := entadspend.CampaignIDNEQ("")
	if p.CampaignID != "" {
		oneID = entadspend.CampaignIDEQ("")
	}
	taken, err := ts.AdSpend().Query().
		Where(entadspend.OriginEQ(adspendorigin.Manual), entadspend.CampaignNameEQ(p.CampaignName), oneID,
			entadspend.DayGTE(p.FirstDay), entadspend.DayLTE(p.LastDay)).
		Where(others...).
		Exist(ctx)
	if err != nil {
		return err
	}
	if taken {
		return ErrDaysTaken
	}
	return nil
}

// CreateEntry keeps an entry and the rows of its days: the amount is spread evenly over them, the
// smallest units left over on the first days, so the rows add up to it. A day an entry of the campaign
// has already is ErrDaysTaken.
func (m *Module) CreateEntry(ctx context.Context, s *scoped.Scoped, in EntryInput) (*ent.AdSpendEntry, error) {
	p, err := checkEntry(in)
	if err != nil {
		return nil, err
	}
	var entry *ent.AdSpendEntry
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := m.takeDays(ctx, ts, p); err != nil {
			return err
		}
		entry, err = ts.AdSpendEntry().Create().
			SetCampaignName(p.CampaignName).SetCampaignID(p.CampaignID).SetFirstDay(p.FirstDay).SetLastDay(p.LastDay).
			SetCurrency(p.spend.Currency()).SetSpend(p.spend.Decimal()).
			Save(ctx)
		if err != nil {
			return err
		}
		return addDays(ctx, ts, entry.ID, p.rows)
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// GetEntry is an entry as it was made. An unknown id is ErrEntryNotFound.
func (m *Module) GetEntry(ctx context.Context, s *scoped.Scoped, id int64) (*ent.AdSpendEntry, error) {
	entry, err := s.AdSpendEntry().Get(ctx, id)
	return entry, db.NotFoundAs(err, ErrEntryNotFound)
}

// UpdateEntry corrects an entry, its days spread anew. The row of a day that stays in the period keeps
// its id. It refuses what CreateEntry does, and an unknown id as ErrEntryNotFound.
func (m *Module) UpdateEntry(ctx context.Context, s *scoped.Scoped, id int64, in EntryInput) error {
	p, err := checkEntry(in)
	if err != nil {
		return err
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := m.takeDays(ctx, ts, p, entadspend.AdSpendEntryIDNEQ(id)); err != nil {
			return err
		}
		err := ts.AdSpendEntry().UpdateOneID(id).
			SetCampaignName(p.CampaignName).SetCampaignID(p.CampaignID).SetFirstDay(p.FirstDay).SetLastDay(p.LastDay).
			SetCurrency(p.spend.Currency()).SetSpend(p.spend.Decimal()).
			Exec(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrEntryNotFound)
		}
		return respread(ctx, ts, id, p)
	})
}

// respread makes the rows of the entry those of p: it deletes the days that left the period, writes
// the ones that stay over and adds the new ones.
func respread(ctx context.Context, ts *scoped.Scoped, id int64, p period) error {
	_, err := ts.AdSpend().Delete().
		Where(entadspend.AdSpendEntryID(id), entadspend.Or(entadspend.DayLT(p.FirstDay), entadspend.DayGT(p.LastDay))).
		Exec(ctx)
	if err != nil {
		return err
	}
	stay, err := ts.AdSpend().Query().Where(entadspend.AdSpendEntryID(id)).All(ctx)
	if err != nil {
		return err
	}
	// The days of one amount follow each other (money.Amount.Split), so there are two amounts at most.
	for _, same := range lo.PartitionBy(p.rows, func(r checked) string { return r.spend.String() }) {
		err := constraints.Write(ctx, ts, func() error {
			return ts.AdSpend().Update().
				Where(entadspend.AdSpendEntryID(id), entadspend.DayGTE(same[0].Day), entadspend.DayLTE(same[len(same)-1].Day)).
				SetCampaignID(p.CampaignID).SetCampaignName(p.CampaignName).
				SetCurrency(p.spend.Currency()).SetSpend(same[0].spend.Decimal()).
				Exec(ctx)
		})
		if err != nil {
			return err
		}
	}
	has := lo.Keyify(lo.Map(stay, func(r *ent.AdSpend, _ int) string { return r.Day.Format(time.DateOnly) }))
	return addDays(ctx, ts, id, lo.Reject(p.rows, func(r checked, _ int) bool {
		return lo.HasKey(has, r.Day.Format(time.DateOnly))
	}))
}

// addDays inserts the rows of days the entry has none of.
func addDays(ctx context.Context, ts *scoped.Scoped, id int64, rows []checked) error {
	if len(rows) == 0 {
		return nil
	}
	return constraints.Write(ctx, ts, func() error {
		return ts.AdSpend().CreateBulk(lo.Map(rows, func(r checked, _ int) *scoped.AdSpendScopedCreate {
			return create(ts, source{origin: adspendorigin.Manual}, r).SetAdSpendEntryID(id)
		})...).Exec(ctx)
	})
}

// DeleteEntry removes an entry with every row of it. An unknown id is ErrEntryNotFound.
func (m *Module) DeleteEntry(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error { return deleteEntry(ctx, ts, id) })
}

func deleteEntry(ctx context.Context, ts *scoped.Scoped, id int64) error {
	// The entry before its rows, as a correction locks them.
	if _, err := ts.AdSpendEntry().Query().Where(adspendentry.ID(id)).ForUpdate().Only(ctx); err != nil {
		return db.NotFoundAs(err, ErrEntryNotFound)
	}
	// By a delete of their own rather than the key's cascade, which no hook sees.
	if _, err := ts.AdSpend().Delete().Where(entadspend.AdSpendEntryID(id)).Exec(ctx); err != nil {
		return err
	}
	return ts.AdSpendEntry().DeleteOneID(id).Exec(ctx)
}
