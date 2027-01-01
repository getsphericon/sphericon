package onsiteforms

import (
	"cmp"
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

type ListItem struct {
	ID            int64
	Name          string
	Format        onsiteformdef.Format
	Revision      int64
	ActivityState definitionstate.ActivityState
	ArchivedAt    *time.Time
	LiveVersion   *ent.OnsiteFormVersion
	DraftVersion  *ent.OnsiteFormVersion
	Purpose       onsiteformdef.Purpose
	Priority      onsiteformdef.Priority
	Views         int64
	SubmitRate    *float64
	NewContacts   int64
}

type ListInput struct {
	Page     pagination.Params
	Search   string
	Archived bool
	// Purposes keeps the forms whose shown version has one of these; every form when empty.
	Purposes []onsiteformdef.Purpose
	// Sort and Direction order the list: by id, the newest first, when Sort is empty.
	Sort      Sort
	Direction pagination.Direction
}

// Sort is what the list is ordered by besides its default.
type Sort string

// SortPriority orders by the On-site priority of the shown version, the high ones first unless the
// direction is ascending.
const SortPriority Sort = "priority"

func (m *Module) List(ctx context.Context, s *scoped.Scoped, in ListInput) (pagination.Page[ListItem], error) {
	q := s.OnsiteForm().Query()
	if in.Archived {
		q = s.OnsiteForm().QueryArchived()
	}
	if in.Search != "" {
		q.Where(onsiteform.NameContainsFold(in.Search))
	}
	if len(in.Purposes) == 1 {
		// The other purpose is every form the predicate of the asking ones leaves out.
		asking := shownVersion(asksInput())
		if in.Purposes[0] == onsiteformdef.PurposeNotice {
			asking = onsiteform.Not(asking)
		}
		q.Where(asking)
	}
	if in.Sort == SortPriority {
		q.Order(byShownPriority(in.Direction))
	}
	forms, err := pagination.List(ctx, in.Page, q.WithLiveAndDraftVersions(listedVersion).Order(ent.Desc(onsiteform.FieldID)))
	if err != nil {
		return pagination.Page[ListItem]{}, err
	}
	totals, err := m.listTotals(ctx, s, lo.Map(forms.Items, func(form *ent.OnsiteForm, _ int) int64 { return form.ID }))
	if err != nil {
		return pagination.Page[ListItem]{}, err
	}
	return forms.Map(func(form *ent.OnsiteForm) ListItem {
		shown := Shown(form)
		return ListItem{
			Purpose: shown.Content.Purpose(), Priority: cmp.Or(shown.DisplayRules.Priority, onsiteformdef.PriorityNormal),
			ID: form.ID, Name: form.Name, Format: form.Format, Revision: form.Revision,
			ActivityState: form.ActivityState, ArchivedAt: form.ArchivedAt, LiveVersion: form.LiveVersion(),
			DraftVersion: form.DraftVersion(), Views: totals[form.ID].Views,
			SubmitRate: totals[form.ID].SubmitRate, NewContacts: totals[form.ID].NewContacts,
		}
	}), nil
}

// listTotals are the figures the list shows, over the report window, keyed by form id.
func (m *Module) listTotals(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]Figures, error) {
	if len(ids) == 0 {
		return map[int64]Figures{}, nil
	}
	window, err := m.reportWindow(ctx, s)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Figures

		FormID int64 `sql:"onsite_form_id"`
	}
	err = s.OnsiteFormDailyFigures().Query().Where(onsiteformdailyfigures.OnsiteFormIDIn(ids...),
		onsiteformdailyfigures.DayGTE(window.First()), onsiteformdailyfigures.DayLTE(window.Last())).
		GroupBy(onsiteformdailyfigures.FieldOnsiteFormID).
		Aggregate(sumFigure(onsiteformdailyfigures.FieldViews), sumFigure(onsiteformdailyfigures.FieldSubmits),
			sumFigure(onsiteformdailyfigures.FieldNewContacts)).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	totals := make(map[int64]Figures, len(rows))
	for _, row := range rows {
		row.SubmitRate = submitRate(row.Submits, row.Views)
		totals[row.FormID] = row.Figures
	}
	return totals, nil
}

func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OnsiteForm, error) {
	form, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).WithLiveAndDraftVersions().Only(ctx)
	return form, db.NotFoundAs(err, ErrNotFound)
}

func listedVersion(q *ent.OnsiteFormVersionQuery) {
	q.Select(onsiteformversion.FieldVersion, onsiteformversion.FieldContent, onsiteformversion.FieldDisplayRules)
}

// Shown is the version that says what a form is: the live one, which visitors see, and the draft of
// a form never published. The form is read with its live version and draft.
func Shown(form *ent.OnsiteForm) *ent.OnsiteFormVersion {
	return cmp.Or(form.LiveVersion(), form.DraftVersion())
}

// shownVersion keeps the forms whose shown version meets pred.
func shownVersion(pred predicate.OnsiteFormVersion) predicate.OnsiteForm {
	return onsiteform.Or(
		onsiteform.HasLiveVersionWith(pred),
		onsiteform.And(onsiteform.Not(onsiteform.HasLiveVersion()), onsiteform.HasDraftVersionWith(pred)),
	)
}

// asksInput keeps the versions that hold an answer control, as Content.Purpose reads it.
func asksInput() predicate.OnsiteFormVersion {
	return onsiteformversion.Or(lo.Map(onsiteformdef.AnswerControls(), func(control string, _ int) predicate.OnsiteFormVersion {
		return func(s *sql.Selector) {
			s.Where(sqljson.ValueContains(onsiteformversion.FieldContent, []map[string]string{{"type": control}},
				sqljson.Path("root", "props", "capture")))
		}
	})...)
}

// byShownPriority orders the forms by the On-site priority of their shown version. A form has at most
// one live version and one draft, so joining both adds no row.
func byShownPriority(direction pagination.Direction) onsiteform.OrderOption {
	return func(s *sql.Selector) {
		live, draft := joinVersion(s, "live", definitionstate.PublicationStateLive), joinVersion(s, "draft", definitionstate.PublicationStateDraft)
		// raw sql: ent orders by no CASE over a key of a JSON column, chosen between two joined rows.
		s.OrderExpr(sql.ExprFunc(func(b *sql.Builder) {
			// The rules are the live version's when there is one: its whole document, never a mix.
			b.WriteString("CASE COALESCE(").Ident(live.C(onsiteformversion.FieldDisplayRules)).Comma().
				Ident(draft.C(onsiteformversion.FieldDisplayRules)).WriteString(") ->> 'priority' WHEN ").
				Arg(string(onsiteformdef.PriorityHigh)).WriteString(" THEN 2 WHEN ").
				Arg(string(onsiteformdef.PriorityLow)).WriteString(" THEN 0 ELSE 1 END")
			if direction != pagination.Asc {
				b.WriteString(" DESC")
			}
		}))
	}
}

func joinVersion(s *sql.Selector, alias string, state definitionstate.PublicationState) *sql.SelectTable {
	version := sql.Table(onsiteformversion.Table).As(alias)
	s.LeftJoin(version).OnP(sql.And(
		sql.ColumnsEQ(version.C(onsiteformversion.FieldWorkspaceID), s.C(onsiteform.FieldWorkspaceID)),
		sql.ColumnsEQ(version.C(onsiteformversion.FieldOnsiteFormID), s.C(onsiteform.FieldID)),
		sql.EQ(version.C(onsiteformversion.FieldPublicationState), string(state)),
	))
	return version
}
