package automations

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// Counts is how many Enrollments an Automation of the list has (ADR 0209), over the RecentWindow
// ending at the read.
type Counts struct {
	// InProgress counts the Enrollments active now.
	InProgress int
	// Entered counts the Enrollments that began inside the window.
	Entered int
	// Failed counts the Enrollments that ended failed inside the window, as Needs attention reports
	// them; 0 for an archived Automation (ADR 0099).
	Failed int
}

// Listed is an Automation of the list with what the list shows beside the row. The Automation is a
// field, not embedded, as in EditorView.
type Listed struct {
	Automation *ent.Automation
	// Counts is nil for an Automation without a live version.
	Counts *Counts
	// Hold is what a send of the Automation would be held for now, as Needs attention lists it; nil
	// unless the Automation is active, kept and cannot send.
	Hold *holdreason.Reason
	// TemplateHold is where the step stands when Hold is template_unavailable, nil otherwise.
	TemplateHold *templatestanding.Standing
}

// listing reads what the list shows beside each Automation of the page, in a bounded number of
// queries whatever the page's size.
func (m *Module) listing(ctx context.Context, s *scoped.Scoped, page pagination.Page[*ent.Automation]) (pagination.Page[Listed], error) {
	live := lo.Filter(page.Items, func(a *ent.Automation, _ int) bool { return a.LiveVersion() != nil })
	ids := lo.Map(live, func(a *ent.Automation, _ int) int64 { return a.ID })
	counts, err := m.countsOf(ctx, s, live, ids)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	holds, err := m.holdsOf(ctx, s, live)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(a *ent.Automation) Listed {
		listed := Listed{Automation: a, Counts: counts[a.ID]}
		if u, ok := holds[a.ID]; ok {
			listed.Hold, listed.TemplateHold = &u.Hold, lo.EmptyableToPtr(u.TemplateHold)
		}
		return listed
	}), nil
}

// holdsOf reads what holds the sends of the Automations as, each with its live version loaded, keyed
// by id: Needs attention's read (the same unsendable), over them, so the list and the report cannot
// disagree. Only an active, kept Automation has one, and the Workspace is read only when one of them
// sends.
func (m *Module) holdsOf(ctx context.Context, s *scoped.Scoped, as []*ent.Automation) (map[int64]Unsendable, error) {
	senders := lo.Filter(as, func(a *ent.Automation, _ int) bool { return active(a) && len(sendSteps(a.LiveVersion())) > 0 })
	if len(senders) == 0 {
		return map[int64]Unsendable{}, nil
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	unsendable, err := m.unsendable(ctx, s, ws, senders)
	if err != nil {
		return nil, err
	}
	return lo.KeyBy(unsendable, func(u Unsendable) int64 { return u.Automation.ID }), nil
}

// enrollmentCount is the Enrollments of one Automation that are in progress now and that began
// inside the window.
type enrollmentCount struct {
	AutomationID int64 `sql:"automation_id"`
	InProgress   int   `sql:"in_progress"`
	Entered      int   `sql:"entered"`
}

// countsOf counts the Enrollments of the Automations as, whose ids are ids, keyed by id: the ones in
// progress and the ones that entered in one grouped query over the Enrollment indexes, and the failed
// ones through Needs attention's read, narrowed to these Automations.
func (m *Module) countsOf(ctx context.Context, s *scoped.Scoped, as []*ent.Automation, ids []int64) (map[int64]*Counts, error) {
	if len(ids) == 0 {
		return map[int64]*Counts{}, nil
	}
	since := m.now().Add(-RecentWindow)
	active := automationrun.ProgressStateEQ(runstate.ProgressStateActive)
	entered := automationrun.BeganAtGTE(since)

	var rows []enrollmentCount
	err := s.AutomationRun().Query().
		Where(automationrun.AutomationIDIn(ids...), automationrun.Or(active, entered)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(automationrun.FieldAutomationID)).
				AppendSelectExprAs(aggregates.CountMatching(sel, active), "in_progress").
				AppendSelectExprAs(aggregates.CountMatching(sel, entered), "entered").
				GroupBy(sel.C(automationrun.FieldAutomationID))
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	byID := lo.SliceToMap(rows, func(r enrollmentCount) (int64, enrollmentCount) { return r.AutomationID, r })
	counts := lo.SliceToMap(as, func(a *ent.Automation) (int64, *Counts) {
		return a.ID, &Counts{InProgress: byID[a.ID].InProgress, Entered: byID[a.ID].Entered}
	})
	failed, err := failedGroups(ctx, failedRunsQuery(s, since).Where(automationrun.AutomationIDIn(ids...)))
	if err != nil {
		return nil, err
	}
	for _, g := range failed {
		counts[g.AutomationID].Failed = g.Count
	}
	return counts, nil
}
