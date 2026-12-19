package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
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
	Views         int64
	SubmitRate    *float64
	NewContacts   int64
}

type ListInput struct {
	Page     pagination.Params
	Search   string
	Archived bool
}

func (m *Module) List(ctx context.Context, s *ent.Scoped, in ListInput) (pagination.Page[ListItem], error) {
	q := s.OnsiteForm().Query()
	if in.Archived {
		q = s.OnsiteForm().QueryArchived()
	}
	if in.Search != "" {
		q.Where(onsiteform.NameContainsFold(in.Search))
	}
	forms, err := pagination.List(ctx, in.Page, q.WithLiveAndDraftVersions(versionNumbers).Order(ent.Desc(onsiteform.FieldID)))
	if err != nil {
		return pagination.Page[ListItem]{}, err
	}
	page := pagination.Page[ListItem]{
		Page: forms.Page, PageSize: forms.PageSize, TotalItems: forms.TotalItems, TotalPages: forms.TotalPages,
		Items: make([]ListItem, 0, len(forms.Items)),
	}
	ids := make([]int64, 0, len(forms.Items))
	for _, form := range forms.Items {
		ids = append(ids, form.ID)
	}
	if len(ids) == 0 {
		return page, nil
	}
	window, err := m.reportWindow(ctx, s)
	if err != nil {
		return pagination.Page[ListItem]{}, err
	}
	var rows []struct {
		FormID      int64 `json:"onsite_form_id"`
		Views       int64 `json:"views"`
		Submits     int64 `json:"submits"`
		NewContacts int64 `json:"new_contacts"`
	}
	err = s.OnsiteFormDailyFigures().Query().Where(onsiteformdailyfigures.OnsiteFormIDIn(ids...),
		onsiteformdailyfigures.DayGTE(window.First()), onsiteformdailyfigures.DayLTE(window.Last())).
		GroupBy(onsiteformdailyfigures.FieldOnsiteFormID).
		Aggregate(sumFigure(onsiteformdailyfigures.FieldViews), sumFigure(onsiteformdailyfigures.FieldSubmits),
			sumFigure(onsiteformdailyfigures.FieldNewContacts)).Scan(ctx, &rows)
	if err != nil {
		return pagination.Page[ListItem]{}, err
	}
	totals := make(map[int64]Figures, len(rows))
	for _, row := range rows {
		totals[row.FormID] = Figures{Views: row.Views, NewContacts: row.NewContacts, SubmitRate: submitRate(row.Submits, row.Views)}
	}
	for _, form := range forms.Items {
		page.Items = append(page.Items, ListItem{
			ID: form.ID, Name: form.Name, Format: form.Format, Revision: form.Revision,
			ActivityState: form.ActivityState, ArchivedAt: form.ArchivedAt, LiveVersion: form.LiveVersion(),
			DraftVersion: form.DraftVersion(), Views: totals[form.ID].Views,
			SubmitRate: totals[form.ID].SubmitRate, NewContacts: totals[form.ID].NewContacts,
		})
	}
	return page, nil
}

func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.OnsiteForm, error) {
	form, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).WithLiveAndDraftVersions().Only(ctx)
	return form, db.NotFoundAs(err, ErrNotFound)
}

func versionNumbers(q *ent.OnsiteFormVersionQuery) {
	q.Select(onsiteformversion.FieldVersion)
}
