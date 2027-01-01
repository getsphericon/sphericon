package automations

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
)

const (
	triggerQuietAfter = 7 * 24 * time.Hour
	triggerBaseline   = 28 * 24 * time.Hour
	triggerMinMatches = 10
)

// QuietTrigger identifies a live Automation whose Event Trigger's matches stopped.
type QuietTrigger struct {
	Automation *ent.Automation
	Since      time.Time
	eventIDs   []string
}

// QuietTriggers reads Event entries in the last seven days and the preceding 28. An Event counts
// once whether it began an Enrollment or was skipped. An entry caused by a Rule, a Step or a date
// has no Trigger source id.
func (m *Module) QuietTriggers(ctx context.Context, s *scoped.Scoped) ([]QuietTrigger, error) {
	active, err := s.Automation().Query().Where(
		automation.ActivityStateEQ(definitionstate.ActivityStateActive),
		automation.HasLiveVersionWith(automationversion.TriggerDateIsNil()),
	).WithLiveVersion(func(q *ent.AutomationVersionQuery) {
		q.Select(automationversion.FieldTriggerAction, automationversion.FieldTriggerFilter, automationversion.FieldTriggerDate)
	}).Order(ent.Asc(automation.FieldID)).All(ctx)
	if err != nil || len(active) == 0 {
		return nil, err
	}

	ids := make([]int64, 0, len(active))
	current := make(map[int64]Trigger, len(active))
	unambiguous := make(map[int64]bool, len(active))
	for _, a := range active {
		// The versions load in a second query. Publication may have changed in between.
		live := a.LiveVersion()
		if live == nil || live.TriggerDate != nil {
			continue
		}
		ids = append(ids, a.ID)
		unambiguous[a.ID] = true
		current[a.ID] = TriggerOf(live)
	}
	// A new publication can keep the same Trigger. Compare only matcher fields, without loading historical Steps.
	versions, err := s.AutomationVersion().Query().Where(automationversion.AutomationIDIn(ids...), publishedVersions()).
		Select(automationversion.FieldAutomationID, automationversion.FieldTriggerAction,
			automationversion.FieldTriggerFilter, automationversion.FieldTriggerDate).All(ctx)
	if err != nil {
		return nil, err
	}
	versionMatches := make(map[int64]bool, len(versions))
	for _, v := range versions {
		matches := sameTrigger(current[v.AutomationID], TriggerOf(v))
		versionMatches[v.ID] = matches
		unambiguous[v.AutomationID] = unambiguous[v.AutomationID] && matches
	}
	now := m.now()
	recent := now.Add(-triggerQuietAfter)
	start := recent.Add(-triggerBaseline)
	runs, err := s.AutomationRun().Query().Where(
		automationrun.AutomationIDIn(ids...),
		automationrun.TriggerSourceIDNotNil(),
		automationrun.BeganAtGTE(start),
		automationrun.BeganAtLTE(now),
	).Select(automationrun.FieldVersionID, automationrun.FieldAutomationID, automationrun.FieldTriggerSourceID, automationrun.FieldBeganAt).All(ctx)
	if err != nil {
		return nil, err
	}
	skips, err := s.AutomationSkippedEntry().Query().Where(
		automationskippedentry.AutomationIDIn(ids...),
		automationskippedentry.SourceIDNotNil(),
		automationskippedentry.OccurredAtGTE(start),
		automationskippedentry.OccurredAtLTE(now),
	).Select(automationskippedentry.FieldTriggerVersionID, automationskippedentry.FieldAutomationID, automationskippedentry.FieldSourceID, automationskippedentry.FieldOccurredAt).All(ctx)
	if err != nil {
		return nil, err
	}

	type matches struct {
		latest time.Time
		ids    map[string]struct{}
	}
	history := make(map[int64]*matches, len(active))
	record := func(automationID int64, eventID string, at time.Time) {
		h := history[automationID]
		if h == nil {
			h = &matches{ids: map[string]struct{}{}}
			history[automationID] = h
		}
		if at.After(h.latest) {
			h.latest = at
		}
		h.ids[eventID] = struct{}{}
	}
	for _, run := range runs {
		if versionMatches[run.VersionID] {
			record(run.AutomationID, *run.TriggerSourceID, run.BeganAt)
		}
	}
	for _, skip := range skips {
		// Legacy rows can only be attributed when every published version has the same Trigger.
		matches := unambiguous[skip.AutomationID]
		if skip.TriggerVersionID != nil {
			matches = versionMatches[*skip.TriggerVersionID]
		}
		if matches {
			record(skip.AutomationID, *skip.SourceID, skip.OccurredAt)
		}
	}

	var quiet []QuietTrigger
	for _, a := range active {
		h := history[a.ID]
		if h == nil || len(h.ids) < triggerMinMatches || !h.latest.Before(recent) {
			continue
		}
		quiet = append(quiet, QuietTrigger{
			Automation: a,
			Since:      h.latest.Add(triggerQuietAfter),
			eventIDs:   slices.Collect(maps.Keys(h.ids)),
		})
	}
	return quiet, nil
}

// TriggerEventSourceInputs returns the Event source inputs behind the prior matches of each Trigger,
// keyed by its Automation's id. The Events of all the Triggers are read together. A missing Event (for
// example, after Erasure) or one with no recorded input leaves its Trigger unexplained: it is not a key.
func (m *Module) TriggerEventSourceInputs(ctx context.Context, s *scoped.Scoped, triggers []QuietTrigger) (map[int64][]int64, error) {
	const batchSize = 1000
	eventIDs := lo.Uniq(lo.FlatMap(triggers, func(t QuietTrigger, _ int) []string { return t.eventIDs }))
	inputOf := make(map[string]int64, len(eventIDs))
	for ids := range slices.Chunk(eventIDs, batchSize) {
		rows, err := s.Event().Query().Where(event.SourceIDIn(ids...), event.EventSourceInputIDNotNil()).
			Select(event.FieldSourceID, event.FieldEventSourceInputID).All(ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			inputOf[*row.SourceID] = *row.EventSourceInputID
		}
	}
	out := make(map[int64][]int64, len(triggers))
	for _, t := range triggers {
		inputs := make(map[int64]struct{})
		explained := lo.EveryBy(t.eventIDs, func(id string) bool {
			input, ok := inputOf[id]
			inputs[input] = struct{}{}
			return ok
		})
		if explained {
			out[t.Automation.ID] = slices.Sorted(maps.Keys(inputs))
		}
	}
	return out, nil
}
