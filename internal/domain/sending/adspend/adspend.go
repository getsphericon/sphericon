// Package adspend is the ad spend domain module (ADR 0427): what a Workspace's advertising campaigns
// spent, a row for an origin, an ad account, a campaign and a day. A row sent again replaces the one
// before in place, so it keeps its id. Two origins that give the same campaign and day are two rows:
// neither knows what the other holds, so neither replaces it.
//
// A campaign is named by its id at the ad platform, and by its exact name where the origin knows no id
// (campaigns.go).
// What a Member enters by hand is an entry of a campaign and a period (entries.go), whose even parts
// are the rows of its days. What a Connection of an ad platform reads comes in pages of a period
// (reading.go). A file is undone whole by its load (loads.go).
package adspend

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendload"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/adspendbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"

	entsql "entgo.io/ent/dialect/sql"
)

// writeChunk is how many rows one statement writes, far below PostgreSQL's limit of parameters.
const writeChunk = 1000

// Refusals of a row. Callers match with errors.Is.
var (
	// ErrNotFound: no such row in this Workspace.
	ErrNotFound = validation.NotFound("adspend: row not found", i18n.ErrorsAdSpendNotFound)
	// ErrRowOfEntry: a row of an entry by hand is changed and removed with its entry only.
	ErrRowOfEntry = validation.Conflict("adspend: the row is a day of an entry", i18n.ErrorsAdSpendRowOfEntry).Coded(validation.CodeInvalidState)
	// ErrCampaignRequired: the row names its campaign neither by its id nor by its name.
	ErrCampaignRequired = validation.RefuseField(fieldname.CampaignName, "adspend: no campaign", i18n.ErrorsAdSpendCampaignRequired)
	// ErrUnknownCurrency: ISO 4217 has no such currency.
	ErrUnknownCurrency = validation.RefuseField(fieldname.Currency, "adspend: unknown currency", i18n.ErrorsCurrencyUnknown)
	// ErrAmount: the amount is no amount of its currency; the refusal says why.
	ErrAmount = validation.RefuseField(fieldname.Spend, "adspend: invalid amount", i18n.ErrorsAdSpendAmount)
	// ErrRepeated: two rows given together have one account, campaign and day. Neither is kept: one of
	// them alone would lose what the other spent, and nothing says they are parts of one sum.
	ErrRepeated = validation.Refuse("adspend: the row is repeated", i18n.ErrorsAdSpendRepeated)
	// ErrAmbiguous: the row gives only a name, and several campaigns with an id have it that day.
	ErrAmbiguous = validation.RefuseField(fieldname.CampaignID, "adspend: the name is of several campaigns", i18n.ErrorsAdSpendAmbiguous)
	// ErrDaysTaken: an entry of the campaign has a day of the period already.
	ErrDaysTaken = validation.Conflict("adspend: an entry has some of the days", i18n.ErrorsAdSpendDaysTaken).Coded(validation.CodeAlreadyExists)
)

// The two names of a row. An origin that sends rows inserts them ON CONFLICT, so only an entry by hand
// reaches the constraints.
var constraints = db.Declare(
	db.Refusal("ad_spend_campaign_id_day", ErrDaysTaken),
	db.Refusal("ad_spend_campaign_name_day", ErrDaysTaken),
)

// Module keeps the ad spend. It holds no client: every call takes the Workspace's scoped client
// (ADR 0017).
type Module struct{ bus *events.Bus }

// New builds the module over the bus its transactions run on.
func New(bus *events.Bus) *Module { return &Module{bus: bus} }

// Row is what one campaign spent on one day, as an origin gives it.
type Row struct {
	// AccountID is the ad account, empty when the origin names none.
	AccountID string
	// CampaignID names the campaign; without it, CampaignName does.
	CampaignID   string
	CampaignName string
	// Day is midnight UTC of the ad account's own day.
	Day      time.Time
	Currency string
	// Spend is a decimal in the main unit of the currency.
	Spend json.Number
	// Impressions and Clicks are nil when the origin does not know them.
	Impressions *int64
	Clicks      *int64
}

// checked is a Row as it is kept.
type checked struct {
	Row

	spend money.Amount
}

// check is the row as it is kept, or every field of it that is refused.
func check(in Row) (checked, error) {
	in.AccountID = strings.TrimSpace(in.AccountID)
	in.CampaignID = strings.TrimSpace(in.CampaignID)
	in.CampaignName = strings.TrimSpace(in.CampaignName)
	spend, amountErr := amount(in.Spend, in.Currency)
	err := validation.Fields(
		checkDay(in.Day),
		validation.MaxLength(fieldname.AccountID, in.AccountID, adspendbounds.AdPlatformIDMaxLength),
		checkCampaign(in.CampaignID, in.CampaignName),
		amountErr,
		count(fieldname.Impressions, in.Impressions),
		count(fieldname.Clicks, in.Clicks),
	)
	return checked{Row: in, spend: spend}, err
}

// checkDay refuses the zero day, 1 January of the year 1: it stands for no day (Row.named).
func checkDay(day time.Time) error {
	if day.IsZero() {
		return ErrNotDate
	}
	return nil
}

// checkCampaign refuses a campaign with no name at all, and an id or a name that is too long.
func checkCampaign(id, name string) error {
	if id == "" && name == "" {
		return ErrCampaignRequired
	}
	return validation.Fields(
		validation.MaxLength(fieldname.CampaignID, id, adspendbounds.AdPlatformIDMaxLength),
		validation.MaxLength(fieldname.CampaignName, name, adspendbounds.AdCampaignNameMaxLength),
	)
}

// amount reads an amount in its currency.
func amount(spend json.Number, currency string) (money.Amount, error) {
	if !money.Known(currency) {
		return money.Amount{}, ErrUnknownCurrency
	}
	a, err := money.Parse(spend, currency)
	if err != nil {
		return money.Amount{}, ErrAmount.Reason(fieldname.Spend, i18n.TextOf(err), nil)
	}
	return a, nil
}

// count refuses a negative count; nil is unknown.
func count(field string, n *int64) error {
	if n == nil {
		return nil
	}
	return validation.Min(field, int(*n), adspendbounds.CountMin)
}

// UpsertBatch keeps the rows a client of the external API sends: each takes the place of the one the
// API gave before for its account, campaign and day. A row that is refused stops no other. The rows
// that are right are written together, with one ad_spend.import entry of the Audit log. A batch of
// fewer or more rows than the contract's is refused whole.
func (m *Module) UpsertBatch(ctx context.Context, s *scoped.Scoped, rows []Row) (batch.Result[struct{}], error) {
	if err := validation.Items(fieldname.Rows, len(rows), adspendbounds.BatchMinItems, adspendbounds.BatchMaxItems); err != nil {
		return batch.Result[struct{}]{}, err
	}
	judged := refuseRepeated(batch.Each(rows, check).Items)
	judged, err := m.keep(ctx, s, giver{origin: adspendorigin.API}, judged)
	if err != nil {
		return batch.Result[struct{}]{}, err
	}
	return batch.Result[struct{}]{Items: lo.Map(judged, func(i batch.Item[checked], _ int) batch.Item[struct{}] {
		return batch.Item[struct{}]{Err: i.Err}
	})}, nil
}

// The keys of an import's Audit diff: how many rows were kept and how many refused.
const (
	diffOrigin  = "origin"
	diffSaved   = "saved"
	diffFailed  = "failed"
	diffDeleted = "deleted"
)

// takeTurn makes the writes of the Workspace's ad spend wait for each other to the end of their
// transactions: that a name and an id are one campaign is read before it is written, and no
// constraint holds it.
func (m *Module) takeTurn(ctx context.Context, ts *scoped.Scoped) error {
	return m.bus.LockIn(ctx, ts, postgres.WorkspaceKey("ad-spend", ts.WorkspaceID()))
}

// giver is who gives rows that are kept together.
type giver struct {
	origin adspendorigin.Origin
	// loader is the Membership of the Member who loads a file, whose rows are then of a load; nil of any other
	// origin.
	loader *int64
}

// keep writes the right rows of the giver in one transaction, and records it; with none it does
// nothing. It returns the rows with what became of each beside those held.
func (m *Module) keep(ctx context.Context, s *scoped.Scoped, by giver, items []batch.Item[checked]) ([]batch.Item[checked], error) {
	if len(right(items)) == 0 {
		return items, nil
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := m.takeTurn(ctx, ts); err != nil {
			return err
		}
		found, err := near(ctx, ts, saying(items), entadspend.OriginEQ(by.origin))
		if err != nil {
			return err
		}
		was := heldOf(found, by.origin)
		items = was.settle(items)
		rows := right(items)
		if len(rows) == 0 {
			return nil
		}
		if err := was.adopt(ctx, ts, rows); err != nil {
			return err
		}
		record := &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: auditaction.AdSpendImport, TargetType: entadspend.Label,
			Diff: map[string]any{diffOrigin: string(by.origin), diffSaved: len(rows), diffFailed: len(items) - len(rows)},
		}
		from := source{origin: by.origin}
		if by.loader != nil {
			load, err := ts.AdSpendLoad().Create().SetMembershipID(*by.loader).SetRowCount(len(rows)).Save(ctx)
			if err != nil {
				return err
			}
			from.loadID = &load.ID
			record.TargetType, record.TargetID = adspendload.Label, strconv.FormatInt(load.ID, 10)
		}
		if err := upsert(ctx, ts, from, rows); err != nil {
			return err
		}
		return m.bus.RecordAuditIn(ctx, ts, record)
	})
	return items, err
}

// source is where rows come from: of a Connection's, also the Connection and the mark of the read, and of a file's,
// also its load.
type source struct {
	origin       adspendorigin.Origin
	connectionID *int64
	readAt       *time.Time
	loadID       *int64
}

// upsert writes rows of different names, each over the one its origin gave before.
func upsert(ctx context.Context, ts *scoped.Scoped, from source, rows []checked) error {
	withID, nameOnly := lo.FilterReject(rows, func(r checked, _ int) bool { return r.CampaignID != "" })
	for _, named := range []struct {
		rows   []checked
		index  *entsql.Predicate
		column string
	}{
		{withID, entsql.NEQ(entadspend.FieldCampaignID, ""), entadspend.FieldCampaignID},
		{nameOnly, entsql.EQ(entadspend.FieldCampaignID, ""), entadspend.FieldCampaignName},
	} {
		for chunk := range slices.Chunk(named.rows, writeChunk) {
			creates := lo.Map(chunk, func(r checked, _ int) *scoped.AdSpendScopedCreate { return create(ts, from, r) })
			err := ts.AdSpend().CreateBulk(creates...).
				OnConflictColumnsWhere(named.index,
					entadspend.FieldWorkspaceID, entadspend.FieldOrigin, entadspend.FieldAccountID, named.column, entadspend.FieldDay).
				// Every value of the row, also one the new row does not know.
				Update(func(u *scoped.AdSpendScopedUpsert) {
					u.UpdateCampaignName().UpdateCurrency().UpdateSpend().UpdateImpressions().UpdateClicks().
						UpdateConnectionID().UpdateReadAt().UpdateAdSpendLoadID().UpdateUpdatedAt().UpdateWrittenXid().
						// The row was there. An inserted one has the column's default.
						SetReplacedEarlier(true)
				}).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func create(ts *scoped.Scoped, from source, r checked) *scoped.AdSpendScopedCreate {
	return ts.AdSpend().Create().SetOrigin(from.origin).SetNillableConnectionID(from.connectionID).SetNillableReadAt(from.readAt).
		SetNillableAdSpendLoadID(from.loadID).SetAccountID(r.AccountID).
		SetCampaignID(r.CampaignID).SetCampaignName(r.CampaignName).SetDay(r.Day).
		SetCurrency(r.spend.Currency()).SetSpend(r.spend.Decimal()).
		SetNillableImpressions(r.Impressions).SetNillableClicks(r.Clicks)
}

// ListFilter is what a list of ad spend narrows to; the zero value lists every row.
type ListFilter struct {
	// Search is text of the campaign's name or id.
	Search string
	// Origins are the origins the rows are of, every origin with none.
	Origins []adspendorigin.Origin
	// From and To are the first and the last day, midnight UTC of each.
	From *time.Time
	To   *time.Time
}

// List is one page of the Workspace's ad spend, the latest day first.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, filter ListFilter) (pagination.Page[*ent.AdSpend], error) {
	var where []predicate.AdSpend
	if filter.Search != "" {
		where = append(where, entadspend.Or(entadspend.CampaignNameContainsFold(filter.Search), entadspend.CampaignIDContainsFold(filter.Search)))
	}
	if len(filter.Origins) > 0 {
		where = append(where, entadspend.OriginIn(filter.Origins...))
	}
	if filter.From != nil {
		where = append(where, entadspend.DayGTE(*filter.From))
	}
	if filter.To != nil {
		where = append(where, entadspend.DayLTE(*filter.To))
	}
	return pagination.List(ctx, p, s.AdSpend().Query().Where(where...).
		Order(ent.Desc(entadspend.FieldDay, entadspend.FieldID)))
}

// Delete deletes one row of any origin but an entry's. One that a Connection reads may come back with its next read. An unknown id is ErrNotFound, and a day of an entry by
// hand ErrRowOfEntry.
func (m *Module) Delete(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		n, err := m.deleteRows(ctx, ts, []int64{id})
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}

// DeleteMany deletes the rows of the ids; one that is gone already is no error. A day of an entry by
// hand among them is ErrRowOfEntry, and nothing is deleted.
func (m *Module) DeleteMany(ctx context.Context, s *scoped.Scoped, ids []int64) error {
	if err := validation.Items(fieldname.IDs, len(ids), adspendbounds.SelectionMinItems, adspendbounds.SelectionMaxItems); err != nil {
		return err
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		_, err := m.deleteRows(ctx, ts, ids)
		return err
	})
}

// deleteRows deletes the rows of the ids in the transaction of ts and records how many there were.
func (m *Module) deleteRows(ctx context.Context, ts *scoped.Scoped, ids []int64) (int, error) {
	// An import writes the same rows in an order of its own.
	if err := m.takeTurn(ctx, ts); err != nil {
		return 0, err
	}
	ofEntry, err := ts.AdSpend().Query().Where(entadspend.IDIn(ids...), entadspend.OriginEQ(adspendorigin.Manual)).Exist(ctx)
	if err != nil {
		return 0, err
	}
	if ofEntry {
		return 0, ErrRowOfEntry
	}
	n, err := ts.AdSpend().Delete().Where(entadspend.IDIn(ids...)).Exec(ctx)
	if err != nil || n == 0 {
		return 0, err
	}
	return n, m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: auditaction.AdSpendDelete, TargetType: entadspend.Label,
		Diff: map[string]any{diffDeleted: n},
	})
}

// fieldsOf are the refused fields of a row, none for a refusal of the row as a whole.
func fieldsOf(err error) []validation.FieldRefusal {
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		return form.Fields
	}
	return nil
}
