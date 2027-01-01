package automations

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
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
	// WorkspaceResults is each Result of the Workspace's list over the paths, in the list's order
	// (ADR 0404).
	WorkspaceResults []SplitResult
}

// SplitResult is one Result over the paths of a Split: how many of each path's counted Enrollments
// had it within the Conversion window, and each path other than the first against the first. No
// Result is called significant.
type SplitResult struct {
	ResultID    int64
	Name        string
	Paths       []SplitResultPath
	Comparisons []ResultComparison
}

// SplitResultPath is the counted Enrollments of one path whose Contact had the Result.
type SplitResultPath struct {
	PathID      automationstep.ID
	Conversions int
}

// ResultComparison is one path of a Split against the control: the two sides, their difference and
// its interval, with no status and no direction, which is all a Result's comparison gives. Lower and
// Upper are nil while the interval has no width to give (the statistics are then infinite, which no
// JSON holds).
type ResultComparison struct {
	Control      ComparedPath
	Path         ComparedPath
	Difference   float64
	Lower, Upper *float64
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

// PathComparison is one path of a Split against the control on one figure, with the verdict.
type PathComparison struct {
	ResultComparison

	Figure    Figure
	Status    statistics.Status
	Direction statistics.Direction
}

// splitMinimum is what each side of a comparison needs before it is judged (ADR 0192).
var splitMinimum = statistics.Minimum{Samples: 100, Successes: 10}

// ErrVersionNotFound is the refusal for a version the Automation has not published.
var ErrVersionNotFound = validation.NotFound("automations: version not found", i18n.ErrorsAutomationVersionNotFound)

type splitReport struct {
	reports *Reports
	steps   []VersionStepFigures
	taken   map[versionPath]tookAndGoal
	// results is each Result of the Workspace's list with its Events.
	results []workspaceresults.ResultEvents
}

// splitsOf is the figures of each Split of the version number n of the Automation a, one of its
// versions (the live one when n is nil), at the Instance clock's now, with the message figures read
// from the Step figures steps of the report and the Enrollments each path took from taken
// (pathsTaken). An Automation never published has none.
func (m splitReport) splitsOf(ctx context.Context, s *scoped.Scoped, a *ent.Automation, versions []*ent.AutomationVersion, n *int) ([]SplitFigures, error) {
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

func (m splitReport) splitFiguresOf(ctx context.Context, s *scoped.Scoped, v *ent.AutomationVersion, stepID automationstep.ID, split automationstep.Split) (SplitFigures, error) {
	window := time.Duration(split.ConversionWindowDays) * 24 * time.Hour
	read := splitRead{stepID: stepID, countedBy: m.reports.now().Add(-window), window: window}
	past, err := pathCounts(ctx, s, v, read)
	if err != nil {
		return SplitFigures{}, err
	}
	var converted []map[automationstep.ID]int
	if v.Goal != nil {
		matched, err := condition.EventMatching(s.WorkspaceID(), *v.Goal)
		if err != nil {
			return SplitFigures{}, err
		}
		converted, err = pathConversions(ctx, s, v, read, []predicate.Event{matched})
		if err != nil {
			return SplitFigures{}, err
		}
	}
	out := SplitFigures{StepID: stepID, Version: v.Version, ConversionWindowDays: split.ConversionWindowDays, Absent: []AbsentFigure{}, Comparisons: []PathComparison{}, WorkspaceResults: []SplitResult{}}
	for _, p := range split.Paths {
		figures := SplitPathFigures{PathID: p.ID, Enrollments: m.taken[versionPath{versionID: v.ID, stepID: stepID, pathID: p.ID}].took, Counted: past[p.ID]}
		if v.Goal != nil {
			figures.Conversions = new(converted[0][p.ID])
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
	// A Result is not one of the comparisons the level is divided over (ADR 0404). With no figure of
	// the Split to share the level with, it is divided over the paths compared with the control.
	opts := statistics.Options{Comparisons: (len(out.Paths) - 1) * max(len(figures), 1), Minimum: splitMinimum}
	for _, figure := range []Figure{GoalRate, ClickRate, RevenuePerRecipient} {
		arms, ok := figures[figure]
		if !ok {
			continue
		}
		for i, p := range out.Paths[1:] {
			out.Comparisons = append(out.Comparisons, comparePaths(figure, out.Paths[0].PathID, p.PathID, arms[0], arms[i+1], opts))
		}
	}
	ofResults, err := pathConversions(ctx, s, v, read, lo.Map(m.results, func(r workspaceresults.ResultEvents, _ int) predicate.Event { return r.Events }))
	if err != nil {
		return SplitFigures{}, err
	}
	for i, r := range m.results {
		out.WorkspaceResults = append(out.WorkspaceResults, resultOfSplit(r, out.Paths, ofResults[i], opts))
	}
	return out, nil
}

// splitRead is which Enrollments of a Split a count reads: those that left it by countedBy, each
// with the Events of the window after it left.
type splitRead struct {
	stepID    automationstep.ID
	countedBy time.Time
	window    time.Duration
}

// resultOfSplit is one Result over the paths of a Split, converted its count of each path's
// Enrollments, and each path against the control. No Result gets a status.
func resultOfSplit(r workspaceresults.ResultEvents, paths []SplitPathFigures, converted map[automationstep.ID]int, opts statistics.Options) SplitResult {
	out := SplitResult{ResultID: r.ResultID, Name: r.Name, Comparisons: []ResultComparison{}}
	arms := make([]statistics.Arm, len(paths))
	for i, p := range paths {
		out.Paths = append(out.Paths, SplitResultPath{PathID: p.PathID, Conversions: converted[p.PathID]})
		arms[i] = statistics.Proportion(p.Counted, converted[p.PathID])
	}
	for i, p := range paths[1:] {
		comparison, _ := compareArms(paths[0].PathID, p.PathID, arms[0], arms[i+1], opts)
		out.Comparisons = append(out.Comparisons, comparison)
	}
	return out
}

// comparePaths is the path pathID against the control on one figure, from the arms of the two.
func comparePaths(figure Figure, controlID, pathID automationstep.ID, c, v statistics.Arm, opts statistics.Options) PathComparison {
	got, verdict := compareArms(controlID, pathID, c, v, opts)
	return PathComparison{Figure: figure, ResultComparison: got, Status: verdict.Status, Direction: verdict.Direction}
}

// compareArms is the two paths, their difference and its interval, and beside them what the test
// makes of it, which a Result's comparison leaves out.
func compareArms(controlID, pathID automationstep.ID, c, v statistics.Arm, opts statistics.Options) (ResultComparison, statistics.Comparison) {
	got := statistics.Compare(c, v, opts)
	return ResultComparison{
		Control:    ComparedPath{PathID: controlID, Count: c.N, Successes: c.Successes, Value: c.Mean},
		Path:       ComparedPath{PathID: pathID, Count: v.N, Successes: v.Successes, Value: v.Mean},
		Difference: got.Difference, Lower: finite(got.Lower), Upper: finite(got.Upper),
	}, got
}

// finite is f, or nil for an infinite bound.
func finite(f float64) *float64 {
	if math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// leftSplit is the step records of the Enrollments that took a path of read's Split by
// read.countedBy.
func leftSplit(read splitRead) predicate.AutomationStepRecord {
	return automationsteprecord.And(
		automationsteprecord.LeftAtLTE(read.countedBy), automationsteprecord.StepID(read.stepID), automationsteprecord.OutcomeEQ(automationstep.OutcomePath),
	)
}

// pathCounts counts the Enrollments of the version that took each path of the Split, by path id,
// among those that left the Split by read.countedBy.
func pathCounts(ctx context.Context, s *scoped.Scoped, v *ent.AutomationVersion, read splitRead) (map[automationstep.ID]int, error) {
	var rows []struct {
		PathID automationstep.ID `sql:"path_id"`
		N      int               `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().Where(leftSplit(read)).Modify(func(sel *sql.Selector) {
		run := joinRunsOf(sel, v.AutomationID)
		sel.Where(sql.EQ(run.C(automationrun.FieldVersionID), v.ID))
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

// pathConversions is pathCounts narrowed, once for each of matched (the goal's Events, or those of
// each Result), to the Enrollments whose Contact recorded one of them within the window after
// leaving the Split: live Events only (loaded history converts nobody), by a person, linked to the
// Contact when recorded. The counts are in matched's order, and an empty matched reads nothing.
// matched holds at most 63 predicates.
//
// One statement reads each Enrollment's Events once for all of them: a statement per Result takes
// seconds over 100,000 Enrollments.
func pathConversions(ctx context.Context, s *scoped.Scoped, v *ent.AutomationVersion, read splitRead, matched []predicate.Event) ([]map[automationstep.ID]int, error) {
	if len(matched) == 0 {
		return nil, nil
	}
	// A row is one Enrollment with an Event of at least one of matched; bit i of Matched says it has
	// one of matched[i].
	var rows []struct {
		PathID  automationstep.ID `sql:"path_id"`
		Matched int64             `sql:"matched"`
	}
	err := s.AutomationStepRecord().Query().Where(leftSplit(read)).Modify(func(sel *sql.Selector) {
		run := joinRunsOf(sel, v.AutomationID)
		sel.Where(sql.EQ(run.C(automationrun.FieldVersionID), v.ID))
		table := sql.Table(event.Table).As("converting")
		// The predicates of Events write their conditions onto a selector of the Events' own, so
		// their columns name the joined table and not the step records'.
		converting := sql.Dialect(sel.Dialect()).Select().From(table)
		reactions.LiveOccurrence()(converting)
		event.Or(matched...)(converting)
		sel.Join(table).OnP(sql.And(
			sql.ColumnsEQ(converting.C(event.FieldWorkspaceID), sel.C(automationsteprecord.FieldWorkspaceID)),
			sql.ColumnsEQ(converting.C(event.FieldContactID), run.C(automationrun.FieldContactID)),
			sql.ColumnsGTE(converting.C(event.FieldOccurredAt), sel.C(automationsteprecord.FieldLeftAt)),
			// raw sql: ent has no interval arithmetic; the end of the window after the record left the Split.
			sql.P(func(b *sql.Builder) {
				b.WriteString(converting.C(event.FieldOccurredAt) + " <= " + sel.C(automationsteprecord.FieldLeftAt) + " + make_interval(hours => ")
				b.Arg(int(read.window.Hours()))
				b.WriteString(")")
			}),
		))
		sel.Where(converting.P())
		sel.Select(sql.As(sel.C(automationsteprecord.FieldPathID), "path_id")).
			AppendSelectExprAs(aggregates.MatchingBits(converting, matched), "matched").
			GroupBy(sel.C(automationsteprecord.FieldID), sel.C(automationsteprecord.FieldPathID))
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("enrollments of a Split with a conversion: %w", err)
	}
	counts := make([]map[automationstep.ID]int, len(matched))
	for i := range counts {
		counts[i] = map[automationstep.ID]int{}
		for _, r := range rows {
			if r.Matched&(1<<i) != 0 {
				counts[i][r.PathID]++
			}
		}
	}
	return counts, nil
}
