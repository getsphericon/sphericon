package workspaceresults

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/conditioncheck"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// AutomationCredits is the credits of one Automation's messages over its whole history, by Result
// and by the version and Step that sent the clicked message, so every part of its report is a sum
// of them (ADR 0404).
type AutomationCredits struct {
	listed []*ent.WorkspaceResult
	steps  map[stepOfResult]stepCredits
}

type stepOfResult struct {
	resultID int64
	step     automationstep.VersionStep
}

// stepCredits is one Step's credits of a Result: the Events, those of them after the end of the
// Enrollment that sent the clicked message, and the tracked messages with one.
type stepCredits struct {
	count, afterEnd, messages int
}

// AutomationFigure is a Result's figure over every message of an Automation.
type AutomationFigure struct {
	ResultFigure

	// AfterEnd is those of Count that happened after the Enrollment that sent the clicked message
	// ended.
	AfterEnd int
}

// AutomationCredits reads the credits of the Automation's messages for every Result of the list;
// none while the list is empty.
func (m *Module) AutomationCredits(ctx context.Context, s *scoped.Scoped, automationID int64) (AutomationCredits, error) {
	listed, err := m.List(ctx, s)
	if err != nil || len(listed) == 0 {
		return AutomationCredits{}, err
	}
	out := AutomationCredits{listed: listed, steps: map[stepOfResult]stepCredits{}}
	var counted []struct {
		ResultID  int64             `sql:"result_id"`
		VersionID int64             `sql:"version_id"`
		StepID    automationstep.ID `sql:"step_id"`
		Count     int               `sql:"count"`
		AfterEnd  int               `sql:"after_end"`
	}
	err = s.ResultCredit().Query().
		Where(resultcredit.AutomationID(automationID)).
		Modify(func(sel *sql.Selector) {
			run := sql.Table(automationrun.Table)
			sel.LeftJoin(run).OnP(sql.And(
				sql.ColumnsEQ(sel.C(resultcredit.FieldWorkspaceID), run.C(automationrun.FieldWorkspaceID)),
				sql.ColumnsEQ(sel.C(resultcredit.FieldAutomationRunID), run.C(automationrun.FieldID)),
			))
			columns := []string{sel.C(resultcredit.FieldResultID), sel.C(resultcredit.FieldVersionID), sel.C(resultcredit.FieldStepID)}
			sel.Select(columns...).
				AppendSelectAs(sql.Count("*"), "count").
				AppendSelectExprAs(aggregates.CountMatching(sel, func(q *sql.Selector) {
					q.Where(sql.ColumnsGT(q.C(resultcredit.FieldOccurredAt), run.C(automationrun.FieldEndedAt)))
				}), "after_end").
				GroupBy(columns...)
		}).Scan(ctx, &counted)
	if err != nil {
		return AutomationCredits{}, fmt.Errorf("count the Result credits of the Automation %d: %w", automationID, err)
	}
	for _, row := range counted {
		key := stepOfResult{resultID: row.ResultID, step: automationstep.VersionStep{VersionID: row.VersionID, StepID: row.StepID}}
		out.steps[key] = stepCredits{count: row.Count, afterEnd: row.AfterEnd}
	}
	var rated []struct {
		ResultID  int64             `json:"result_id"`
		VersionID int64             `json:"version_id"`
		StepID    automationstep.ID `json:"step_id"`
		Messages  int               `json:"messages"`
	}
	err = s.ResultCredit().Query().
		Where(resultcredit.AutomationID(automationID), inRate(outboundmessage.AutomationID(automationID))).
		GroupBy(resultcredit.FieldResultID, resultcredit.FieldVersionID, resultcredit.FieldStepID).
		Aggregate(ent.As(distinct(resultcredit.FieldMessageID), "messages")).
		Scan(ctx, &rated)
	if err != nil {
		return AutomationCredits{}, fmt.Errorf("count the credited messages of the Automation %d: %w", automationID, err)
	}
	for _, row := range rated {
		key := stepOfResult{resultID: row.ResultID, step: automationstep.VersionStep{VersionID: row.VersionID, StepID: row.StepID}}
		credits := out.steps[key]
		credits.messages = row.Messages
		out.steps[key] = credits
	}
	return out, nil
}

// Over is the figure of every Result, in the list's order, over the messages of the Steps, whose
// tracked messages are tracked in number. A message was sent by one Step of one version, so the
// figures of disjoint sets of Steps add up.
func (c AutomationCredits) Over(tracked int, steps ...automationstep.VersionStep) []ResultFigure {
	out := make([]ResultFigure, len(c.listed))
	for i, r := range c.listed {
		var sum stepCredits
		for _, step := range steps {
			credits := c.steps[stepOfResult{resultID: r.ID, step: step}]
			sum.count += credits.count
			sum.messages += credits.messages
		}
		out[i] = resultFigure(r, sum.count, ratio.Of(sum.messages, tracked))
	}
	return out
}

// All is the figure of every Result over every message of the Automation, whose tracked messages
// are tracked in number.
func (c AutomationCredits) All(tracked int) []AutomationFigure {
	steps := make(map[automationstep.VersionStep]struct{}, len(c.steps))
	for key := range c.steps {
		steps[key.step] = struct{}{}
	}
	afterEnd := map[int64]int{}
	for key, credits := range c.steps {
		afterEnd[key.resultID] += credits.afterEnd
	}
	figures := c.Over(tracked, slices.Collect(maps.Keys(steps))...)
	out := make([]AutomationFigure, len(figures))
	for i, figure := range figures {
		out[i] = AutomationFigure{ResultFigure: figure, AfterEnd: afterEnd[figure.ResultID]}
	}
	return out
}

// WithMatcher is the first Result of the list whose matcher is that one, filter included, nil when
// none is: a matcher no Result may have is none.
func (c AutomationCredits) WithMatcher(matcher eventmatcher.Matcher) *int64 {
	// The only error is a refusal of the matcher as a Result's.
	stored, err := checked(matcher)
	if err != nil {
		return nil
	}
	i := slices.IndexFunc(c.listed, func(r *ent.WorkspaceResult) bool { return conditioncheck.Same(r.Matcher, stored) })
	if i < 0 {
		return nil
	}
	return &c.listed[i].ID
}
