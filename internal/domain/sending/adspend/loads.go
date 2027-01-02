package adspend

import (
	"context"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendload"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A row of a file is of the load that gave it last, also when it gave the same values again: a later file takes it
// over, and to undo the earlier one leaves it. No other origin writes it, since each keeps rows of its own, so a load
// only ever loses rows: to a later file, to a deletion, or to a Connection that replaces them.

// Refusals of an undo.
var (
	// ErrLoadNotFound: no such load in this Workspace, or it was undone already.
	ErrLoadNotFound = validation.NotFound("adspend: load not found", i18n.ErrorsAdSpendLoadNotFound)
	// ErrLoadChanged: the load has another number of rows left than the person confirmed, or none.
	ErrLoadChanged = validation.Conflict("adspend: the load has other rows than confirmed", i18n.ErrorsAdSpendLoadChanged)
)

// DiffReplaced is the key of an undo's Audit diff beside DiffDeleted: how many of the deleted rows had replaced earlier ones.
const DiffReplaced = "replaced"

// Load is a load of a file and what is left of it.
type Load struct {
	ID        int64
	CreatedAt time.Time
	// LoadedBy is the name of the Member who loaded the file, nil once they left the Workspace.
	LoadedBy *string
	// RowCount are the rows that the file gave.
	RowCount int
	// RowsLeft are the rows that are still the load's: what an undo deletes.
	RowsLeft int
	// ReplacedRows are those of RowsLeft that the load wrote over a row that was there. An undo does not bring the
	// earlier one back.
	ReplacedRows int
}

// ListLoads is one page of the loads of files, the latest first. A file that was loaded before the loads were kept has
// none.
func (m *Module) ListLoads(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[Load], error) {
	page, err := pagination.List(ctx, p, s.AdSpendLoad().Query().
		WithMembership(func(q *ent.MembershipQuery) { q.WithUser() }).
		Order(ent.Desc(adspendload.FieldID)))
	if err != nil {
		return pagination.Page[Load]{}, err
	}
	left, err := leftOf(ctx, s, lo.Map(page.Items, func(l *ent.AdSpendLoad, _ int) int64 { return l.ID }))
	if err != nil {
		return pagination.Page[Load]{}, err
	}
	return page.Map(func(l *ent.AdSpendLoad) Load {
		of := Load{
			ID: l.ID, CreatedAt: l.CreatedAt, RowCount: l.RowCount,
			RowsLeft: left[l.ID].rows, ReplacedRows: left[l.ID].replaced,
		}
		// The User is read after the Membership, so one who deletes themself in between is missing alone.
		if by := l.Edges.Membership; by != nil && by.Edges.User != nil {
			of.LoadedBy = &by.Edges.User.Name
		}
		return of
	}), nil
}

// remains are the rows that are still a load's.
type remains struct{ rows, replaced int }

func leftOf(ctx context.Context, s *scoped.Scoped, loads []int64) (map[int64]remains, error) {
	var counted []struct {
		Load     int64 `json:"ad_spend_load_id"`
		Replaced bool  `json:"replaced_earlier"`
		Rows     int   `json:"rows"`
	}
	err := s.AdSpend().Query().
		Where(entadspend.AdSpendLoadIDIn(loads...)).
		GroupBy(entadspend.FieldAdSpendLoadID, entadspend.FieldReplacedEarlier).
		Aggregate(ent.As(ent.Count(), "rows")).
		Scan(ctx, &counted)
	if err != nil {
		return nil, err
	}
	left := map[int64]remains{}
	for _, c := range counted {
		of := left[c.Load]
		of.rows += c.Rows
		if c.Replaced {
			of.replaced += c.Rows
		}
		left[c.Load] = of
	}
	return left, nil
}

// UndoLoad deletes the rows that are still the load's, and the load, with one ad_spend.undo_import entry of the Audit
// log. The values those rows had replaced do not come back. The person confirmed how many rows go: a load that has
// another number left by then, or none, is ErrLoadChanged. Since a load only loses rows, the same number is the same
// rows. An unknown id is ErrLoadNotFound.
func (m *Module) UndoLoad(ctx context.Context, s *scoped.Scoped, id int64, confirmedRows int) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := m.takeTurn(ctx, ts); err != nil {
			return err
		}
		if _, err := ts.AdSpendLoad().Get(ctx, id); err != nil {
			return db.NotFoundAs(err, ErrLoadNotFound)
		}
		counted, err := leftOf(ctx, ts, []int64{id})
		if err != nil {
			return err
		}
		left := counted[id]
		if left.rows == 0 || left.rows != confirmedRows {
			return ErrLoadChanged
		}
		if _, err := ts.AdSpend().Delete().Where(entadspend.AdSpendLoadID(id)).Exec(ctx); err != nil {
			return err
		}
		if err := ts.AdSpendLoad().DeleteOneID(id).Exec(ctx); err != nil {
			return err
		}
		return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: auditaction.AdSpendUndoImport,
			TargetType: adspendload.Label, TargetID: strconv.FormatInt(id, 10),
			Diff: map[string]any{DiffDeleted: left.rows, DiffReplaced: left.replaced},
		})
	})
}
