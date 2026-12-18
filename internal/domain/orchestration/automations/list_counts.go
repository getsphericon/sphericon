package automations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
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
}

// Listing reads what the list shows beside each Automation of the page, in a bounded number of
// queries whatever the page's size.
func (m *Module) Listing(ctx context.Context, s *ent.Scoped, page pagination.Page[*ent.Automation]) (pagination.Page[Listed], error) {
	live := lo.Filter(page.Items, func(a *ent.Automation, _ int) bool { return a.LiveVersion() != nil })
	counts, err := m.countsOf(ctx, s, live)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	holds, err := m.holdsOf(ctx, s, live)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(a *ent.Automation) Listed {
		return Listed{Automation: a, Counts: counts[a.ID], Hold: holds[a.ID]}
	}), nil
}

// holdsOf reads what holds the sends of the Automations, keyed by id: Needs attention's read
// (CannotSend), narrowed to these Automations, so the list and the report cannot disagree. Only an
// active, kept Automation has one.
func (m *Module) holdsOf(ctx context.Context, s *ent.Scoped, as []*ent.Automation) (map[int64]*holdreason.Reason, error) {
	if len(as) == 0 {
		return map[int64]*holdreason.Reason{}, nil
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	unsendable, err := m.CannotSend(ctx, s, ws, lo.Map(as, func(a *ent.Automation, _ int) int64 { return a.ID })...)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(unsendable, func(u Unsendable) (int64, *holdreason.Reason) { return u.Automation.ID, &u.Hold }), nil
}

// countsOf counts the Enrollments of the Automations, keyed by id: three grouped queries over the
// Enrollment indexes (the partial index of the active ones, began_at and ended_at). The failed ones are Needs attention's read, narrowed to these Automations.
func (m *Module) countsOf(ctx context.Context, s *ent.Scoped, as []*ent.Automation) (map[int64]*Counts, error) {
	if len(as) == 0 {
		return map[int64]*Counts{}, nil
	}
	ids := lo.Map(as, func(a *ent.Automation, _ int) int64 { return a.ID })
	since := m.now().Add(-RecentWindow)

	active, err := countsBy(ctx, s, ids, automationrun.ProgressStateEQ(automationrun.ProgressStateActive))
	if err != nil {
		return nil, err
	}
	entered, err := countsBy(ctx, s, ids, automationrun.BeganAtGTE(since))
	if err != nil {
		return nil, err
	}
	counts := lo.SliceToMap(as, func(a *ent.Automation) (int64, *Counts) {
		return a.ID, &Counts{InProgress: active[a.ID], Entered: entered[a.ID]}
	})
	kept := lo.FilterMap(as, func(a *ent.Automation, _ int) (int64, bool) { return a.ID, a.ArchivedAt == nil })
	if len(kept) == 0 {
		return counts, nil
	}
	failed, err := failedGroups(ctx, s, since, kept...)
	if err != nil {
		return nil, err
	}
	for _, g := range failed {
		counts[g.AutomationID].Failed = g.Count
	}
	return counts, nil
}

// countsBy counts, per Automation of ids, the Enrollments that where lets through.
func countsBy(ctx context.Context, s *ent.Scoped, ids []int64, where predicate.AutomationRun) (map[int64]int, error) {
	var groups []struct {
		AutomationID int64 `json:"automation_id"`
		Count        int   `json:"count"`
	}
	err := s.AutomationRun().Query().
		Where(automationrun.AutomationIDIn(ids...), where).
		GroupBy(automationrun.FieldAutomationID).
		Aggregate(ent.Count()).
		Scan(ctx, &groups)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(groups, func(g struct {
		AutomationID int64 `json:"automation_id"`
		Count        int   `json:"count"`
	}) (int64, int) {
		return g.AutomationID, g.Count
	}), nil
}
