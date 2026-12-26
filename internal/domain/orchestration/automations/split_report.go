package automations

import (
	"context"
	"math"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Figure is what a Split's paths are compared on (ADR 0192).
type Figure string

const (
	GoalRate            Figure = "goal_rate"
	ClickRate           Figure = "click_rate"
	RevenuePerRecipient Figure = "revenue_per_recipient"
)

// AbsentReason is why a figure of a Split is not given.
type AbsentReason string

const (
	// NoGoal: the version has no goal action, so no Enrollment can convert.
	NoGoal AbsentReason = "no_goal"
	// PathsUnlike: the Split is no content variant (each path holding one send Step, all on one
	// Channel), so no message figure of one path is the other's.
	PathsUnlike AbsentReason = "paths_unlike"
)

// AbsentFigure is a figure the Split's comparison does not give, and why.
type AbsentFigure struct {
	Figure Figure
	Reason AbsentReason
}

// SplitFigures is what the report says of one Split of one version (ADR 0192): the figures of its
// paths over that version's Enrollments, and each path other than the first, the control, against
// the control. Publishing a version starts them again.
type SplitFigures struct {
	StepID               automationstep.ID
	Version              int
	ConversionWindowDays int
	Paths                []SplitPathFigures
	Comparisons          []PathComparison
	Absent               []AbsentFigure
}

// SplitPathFigures is one path of a Split over the read version: the Enrollments that took it, the
// ones among them counted (they left the Split at least the Conversion window ago) and how many of
// those converted: the Contact recorded the version's goal action within the window after leaving,
// whatever its Enrollment did afterwards. Conversions is nil when the version has no goal.
type SplitPathFigures struct {
	PathID      automationstep.ID
	Enrollments int
	Counted     int
	Conversions *int
}

// ComparedPath is one side of a PathComparison: the path, its counted samples, the ones that
// succeeded and the figure's value over them.
type ComparedPath struct {
	PathID           automationstep.ID
	Count, Successes int
	Value            float64
}

// PathComparison is one path of a Split against the control on one figure. Lower and Upper are nil
// while the interval has no width to give (the statistics are then infinite, which no JSON holds).
type PathComparison struct {
	Figure       Figure
	Control      ComparedPath
	Path         ComparedPath
	Difference   float64
	Lower, Upper *float64
	Status       statistics.Status
	Direction    statistics.Direction
}

// splitMinimum is what each side of a comparison needs before it is judged (ADR 0192).
var splitMinimum = statistics.Minimum{Samples: 100, Successes: 10}

// ErrVersionNotFound is the refusal for a version the Automation has not published.
var ErrVersionNotFound = validation.NotFound("automations: version not found", i18n.ErrorsAutomationVersionNotFound)

type splitReport struct {
	reports *Reports
	steps   []VersionStepFigures
	taken   map[versionPath]tookAndGoal
}

// splitsOf is the figures of each Split of the version number n of the Automation a, one of its
// versions (the live one when n is nil), at the Instance clock's now, with the message figures read
// from the Step figures steps of the report and the Enrollments each path took from taken
// (pathsTaken). An Automation never published has none.
func (m splitReport) splitsOf(ctx context.Context, s *ent.Scoped, a *ent.Automation, versions []*ent.AutomationVersion, n *int) ([]SplitFigures, error) {
	v := a.LiveVersion()
	if n != nil {
		named, ok := lo.Find(versions, func(v *ent.AutomationVersion) bool { return v.Version == *n })
		// A draft was never published: it has no Enrollments to compare.
		if !ok || named.PublicationState == definitionstate.PublicationStateDraft {
			return nil, ErrVersionNotFound
		}
		v = named
	}
	figures := []SplitFigures{}
	if v == nil {
		return figures, nil
	}
	for _, st := range automationstep.All(v.Steps) {
		split, ok := st.Payload.(automationstep.Split)
		if !ok {
			continue
		}
		f, err := m.splitFiguresOf(ctx, s, v, st.ID, split)
		if err != nil {
			return nil, err
		}
		figures = append(figures, f)
	}
	return figures, nil
}

func (m splitReport) splitFiguresOf(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion, stepID automationstep.ID, split automationstep.Split) (SplitFigures, error) {
	window := time.Duration(split.ConversionWindowDays) * 24 * time.Hour
	counted := m.reports.now().Add(-window)
	past, err := pathCounts(ctx, s, v, stepID, counted, nil)
	if err != nil {
		return SplitFigures{}, err
	}
	var converted map[automationstep.ID]int
	if v.Goal != nil {
		matched, err := condition.EventMatching(s.WorkspaceID(), *v.Goal)
		if err != nil {
			return SplitFigures{}, err
		}
		goal := event.And(matched, reactions.LiveOccurrence())
		converted, err = pathCounts(ctx, s, v, stepID, counted, &conversion{goal: goal, window: window})
		if err != nil {
			return SplitFigures{}, err
		}
	}
	out := SplitFigures{StepID: stepID, Version: v.Version, ConversionWindowDays: split.ConversionWindowDays, Absent: []AbsentFigure{}, Comparisons: []PathComparison{}}
	for _, p := range split.Paths {
		figures := SplitPathFigures{PathID: p.ID, Enrollments: m.taken[versionPath{versionID: v.ID, stepID: stepID, pathID: p.ID}].took, Counted: past[p.ID]}
		if v.Goal != nil {
			figures.Conversions = new(converted[p.ID])
		}
		out.Paths = append(out.Paths, figures)
	}
	// Every figure given is one more comparison the level is divided over (Bonferroni).
	figures := map[Figure][]statistics.Arm{}
	if v.Goal == nil {
		out.Absent = append(out.Absent, AbsentFigure{Figure: GoalRate, Reason: NoGoal})
	} else {
		figures[GoalRate] = lo.Map(out.Paths, func(p SplitPathFigures, _ int) statistics.Arm {
			return statistics.Proportion(p.Counted, *p.Conversions)
		})
	}
	messages, content := messageArmsOf(m.steps, v.Version, split)
	if content {
		figures[ClickRate], figures[RevenuePerRecipient] = messages[ClickRate], messages[RevenuePerRecipient]
	} else {
		out.Absent = append(out.Absent,
			AbsentFigure{Figure: ClickRate, Reason: PathsUnlike}, AbsentFigure{Figure: RevenuePerRecipient, Reason: PathsUnlike})
	}
	opts := statistics.Options{Comparisons: (len(out.Paths) - 1) * len(figures), Minimum: splitMinimum}
	for _, figure := range []Figure{GoalRate, ClickRate, RevenuePerRecipient} {
		arms, ok := figures[figure]
		if !ok {
			continue
		}
		for i, p := range out.Paths[1:] {
			out.Comparisons = append(out.Comparisons, comparePaths(figure, out.Paths[0].PathID, p.PathID, arms[0], arms[i+1], opts))
		}
	}
	return out, nil
}

// comparePaths is the path pathID against the control on one figure, from the arms of the two.
func comparePaths(figure Figure, controlID, pathID automationstep.ID, c, v statistics.Arm, opts statistics.Options) PathComparison {
	got := statistics.Compare(c, v, opts)
	return PathComparison{
		Figure:     figure,
		Control:    ComparedPath{PathID: controlID, Count: c.N, Successes: c.Successes, Value: c.Mean},
		Path:       ComparedPath{PathID: pathID, Count: v.N, Successes: v.Successes, Value: v.Mean},
		Difference: got.Difference, Lower: finite(got.Lower), Upper: finite(got.Upper),
		Status: got.Status, Direction: got.Direction,
	}
}

// finite is f, or nil for an infinite bound.
func finite(f float64) *float64 {
	if math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// conversion narrows a count of a Split's Enrollments to those whose Contact recorded the goal
// Event within the window after leaving the Split.
type conversion struct {
	goal   predicate.Event
	window time.Duration
}

// pathCounts counts the Enrollments of the version that took each path of the Split, by path id,
// among those that left the Split by leftBy; with c, only those whose Contact converted too (live
// Events only: loaded history converts nobody).
func pathCounts(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion, stepID automationstep.ID, leftBy time.Time, c *conversion) (map[automationstep.ID]int, error) {
	var rows []struct {
		PathID automationstep.ID `sql:"path_id"`
		N      int               `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().Where(
		automationsteprecord.LeftAtLTE(leftBy), automationsteprecord.StepID(stepID), automationsteprecord.OutcomeEQ(automationstep.OutcomePath),
	).Modify(func(sel *sql.Selector) {
		run := joinRunsOf(sel, v.AutomationID)
		sel.Where(sql.EQ(run.C(automationrun.FieldVersionID), v.ID))
		if c != nil {
			sel.Where(sql.Exists(goalOf(sel, run, c)))
		}
		sel.Select(sql.As(sel.C(automationsteprecord.FieldPathID), "path_id"), sql.As(sql.Count("*"), "n")).
			GroupBy(sel.C(automationsteprecord.FieldPathID))
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := map[automationstep.ID]int{}
	for _, r := range rows {
		counts[r.PathID] = r.N
	}
	return counts, nil
}

// goalOf is the live goal Events of the record's Contact, from the moment the record left the Split
// to the end of the window after it.
func goalOf(record *sql.Selector, run *sql.SelectTable, c *conversion) *sql.Selector {
	table := sql.Table(event.Table).As("goals")
	goals := sql.Dialect(record.Dialect()).Select(table.C(event.FieldID)).From(table)
	for _, p := range []predicate.Event{c.goal, events.Live()} {
		p(goals)
	}
	return goals.Where(sql.And(
		sql.ColumnsEQ(goals.C(event.FieldWorkspaceID), record.C(automationsteprecord.FieldWorkspaceID)),
		sql.ColumnsEQ(goals.C(event.FieldContactID), run.C(automationrun.FieldContactID)),
		sql.ColumnsGTE(goals.C(event.FieldOccurredAt), record.C(automationsteprecord.FieldLeftAt)),
		// raw sql: ent has no interval arithmetic; the end of the window after the record left the Split.
		sql.P(func(b *sql.Builder) {
			b.WriteString(goals.C(event.FieldOccurredAt) + " <= " + record.C(automationsteprecord.FieldLeftAt) + " + make_interval(hours => ")
			b.Arg(int(c.window.Hours()))
			b.WriteString(")")
		}),
	))
}
