package automations

import (
	"context"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// The reads of what in the Automations Needs attention (ADR 0102): an active Automation that
// cannot send, and the runs that failed.

// Unsendable is an active Automation whose live version has a send step that a send would hold
// now for a reason of its own source.
type Unsendable struct {
	Automation *ent.Automation
	// Hold is what a send of its first such step would be held for now.
	Hold holdreason.Reason
	// TemplateHold is where that step stands when Hold is template_unavailable, "" otherwise.
	TemplateHold templatestanding.Standing
}

// CannotSend reads the active Automations whose live version has a send step that a send would
// hold now for a reason of its own source (holdreason.Source), in id order: whatever Send would
// hold, once per Automation, with the reason of its first such step. ws is the scope's Workspace
// row, which the send path's Preflight reads. A send step has no From of its own, so the answer
// depends only on the step's Channel and the Integration it names (or that Channel's default), and
// the send path is asked once per such pair, not once per step. Nothing stores when a route began
// to hold. The Automation list reads the same answer for its page (holdsOf).
func (m *Module) CannotSend(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) ([]Unsendable, error) {
	live, err := s.Automation().Query().
		Where(automation.ActivityStateEQ(definitionstate.ActivityStateActive), automation.HasLiveVersion()).
		WithLiveVersion().
		Order(ent.Asc(automation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return m.unsendable(ctx, s, ws, live)
}

// unsendable is CannotSend's answer for the active Automations as, each with its live version loaded;
// one without a send step is never in it. A Hold of the Send route ranks above the template Hold of a
// step: the send path decides it first.
func (m *Module) unsendable(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, as []*ent.Automation) ([]Unsendable, error) {
	templates, err := m.out.AutomationTemplateHolds(ctx, s, lo.Map(as, func(a *ent.Automation, _ int) int64 { return a.ID }))
	if err != nil {
		return nil, err
	}
	routes := routeHolds{m: m, ws: ws, holdOf: map[sendRoute]holdreason.Reason{}}
	var cannot []Unsendable
	for _, a := range as {
		steps := sendSteps(a.LiveVersion())
		for i := range steps {
			held, err := routes.of(ctx, s, &steps[i])
			if err != nil {
				return nil, err
			}
			if held != "" {
				cannot = append(cannot, Unsendable{Automation: a, Hold: held})
				break
			}
			if len(templates) == 0 {
				continue
			}
			standing, err := templateStanding(ctx, s, m.out, a.ID, steps[i], templates)
			if err != nil {
				return nil, err
			}
			if standing != "" {
				cannot = append(cannot, Unsendable{Automation: a, Hold: holdreason.TemplateUnavailable, TemplateHold: standing})
				break
			}
		}
	}
	return cannot, nil
}

// routeHolds asks the send path once per Send route what holds it.
type routeHolds struct {
	m      *Module
	ws     *ent.Workspace
	holdOf map[sendRoute]holdreason.Reason
}

// of is the reason of its own source that holds the route of the step st, "" for none.
func (r routeHolds) of(ctx context.Context, s *scoped.Scoped, st *SendStep) (holdreason.Reason, error) {
	key := st.route()
	hold, asked := r.holdOf[key]
	if !asked {
		content, err := st.Content()
		if err != nil {
			return "", err
		}
		if hold, err = r.m.out.PreflightWith(ctx, s, r.ws, outboundmessages.PreflightInput{Content: content, IntegrationID: st.Step.Integration()}); err != nil {
			return "", err
		}
		r.holdOf[key] = hold
	}
	if !slices.Contains(holdreason.Source(), hold) {
		return "", nil
	}
	return hold, nil
}

// FailedRuns is the runs of one kept Automation that failed.
type FailedRuns struct {
	// Automation is the Automation with its id and name only.
	Automation *ent.Automation
	Count      int
	// Since is when the first of them ended.
	Since time.Time
}

// RecentWindow is how far back a failed Enrollment stays in the Automations' reads: Needs attention
// lists those that failed inside it (ADR 0209), and the Automation list counts them and the
// Enrollments that began inside it.
const RecentWindow = 7 * 24 * time.Hour

// failedGroup is the failed Enrollments of one kept Automation: how many, and when the first ended.
type failedGroup struct {
	AutomationID int64     `json:"automation_id"`
	Count        int       `json:"count"`
	Since        time.Time `json:"min"`
}

// failedRunsQuery is the Enrollments that failed at or after since, of the kept Automations only:
// an archived Automation has none (ADR 0099). Needs attention reads all of them; the Automation
// list narrows the query to its page.
func failedRunsQuery(s *scoped.Scoped, since time.Time) *ent.AutomationRunQuery {
	return s.AutomationRun().Query().
		Where(
			automationrun.ProgressStateEQ(runstate.ProgressStateFailed),
			automationrun.EndedAtGTE(since),
			automationrun.HasAutomationWith(automation.ArchivedAtIsNil()),
		)
}

// failedGroups reads, per Automation, how many of the Enrollments of q failed and when the first
// ended.
func failedGroups(ctx context.Context, q *ent.AutomationRunQuery) ([]failedGroup, error) {
	var groups []failedGroup
	err := q.GroupBy(automationrun.FieldAutomationID).
		Aggregate(ent.Count(), ent.Min(automationrun.FieldEndedAt)).
		Scan(ctx, &groups)
	return groups, err
}

// FailedRunsSince reads, per kept Automation, the runs that failed at or after since, counted and
// dated by the first of them. An archived Automation's failed runs are left out (ADR 0099), as an
// archived Broadcast's failure asks for no attention.
func (m *Module) FailedRunsSince(ctx context.Context, s *scoped.Scoped, since time.Time) ([]FailedRuns, error) {
	groups, err := failedGroups(ctx, failedRunsQuery(s, since))
	if err != nil || len(groups) == 0 {
		return nil, err
	}
	ids := lo.Map(groups, func(g failedGroup, _ int) int64 { return g.AutomationID })
	kept, err := m.ByIDs(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	failed := make([]FailedRuns, 0, len(groups))
	for _, g := range groups {
		a, ok := kept[g.AutomationID]
		if !ok {
			continue
		}
		failed = append(failed, FailedRuns{Automation: a, Count: g.Count, Since: g.Since})
	}
	return failed, nil
}
