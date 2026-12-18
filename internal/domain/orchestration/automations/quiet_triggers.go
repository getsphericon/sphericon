package automations

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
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
func (m *Module) QuietTriggers(ctx context.Context, s *ent.Scoped) ([]QuietTrigger, error) {
	active, err := s.Automation().Query().Where(
		automation.ActivityStateEQ(automation.ActivityStateActive),
		automation.HasLiveVersionWith(automationversion.TriggerDateIsNil()),
	).Order(ent.Asc(automation.FieldID)).All(ctx)
	if err != nil || len(active) == 0 {
		return nil, err
	}

	ids := make([]int64, 0, len(active))
	for _, a := range active {
		ids = append(ids, a.ID)
	}
	now := m.now()
	recent := now.Add(-triggerQuietAfter)
	start := recent.Add(-triggerBaseline)
	runs, err := s.AutomationRun().Query().Where(
		automationrun.AutomationIDIn(ids...),
		automationrun.TriggerSourceIDNotNil(),
		automationrun.BeganAtGTE(start),
		automationrun.BeganAtLTE(now),
	).Select(automationrun.FieldAutomationID, automationrun.FieldTriggerSourceID, automationrun.FieldBeganAt).All(ctx)
	if err != nil {
		return nil, err
	}
	skips, err := s.AutomationSkippedEntry().Query().Where(
		automationskippedentry.AutomationIDIn(ids...),
		automationskippedentry.SourceIDNotNil(),
		automationskippedentry.OccurredAtGTE(start),
		automationskippedentry.OccurredAtLTE(now),
	).Select(automationskippedentry.FieldAutomationID, automationskippedentry.FieldSourceID, automationskippedentry.FieldOccurredAt).All(ctx)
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
		record(run.AutomationID, *run.TriggerSourceID, run.BeganAt)
	}
	for _, skip := range skips {
		record(skip.AutomationID, *skip.SourceID, skip.OccurredAt)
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

// TriggerEventSourceInputs returns the Event source inputs behind the prior matches. A missing Event
// (for example, after Erasure) or one with no recorded input leaves the Trigger unexplained.
func (m *Module) TriggerEventSourceInputs(ctx context.Context, s *ent.Scoped, trigger QuietTrigger) ([]int64, error) {
	const batchSize = 1000
	inputs := map[int64]struct{}{}
	for ids := range slices.Chunk(trigger.eventIDs, batchSize) {
		rows, err := s.Event().Query().Where(event.SourceIDIn(ids...)).
			Select(event.FieldEventSourceInputID).All(ctx)
		if err != nil {
			return nil, err
		}
		if len(rows) != len(ids) {
			return nil, nil
		}
		for _, row := range rows {
			if row.EventSourceInputID == nil {
				return nil, nil
			}
			inputs[*row.EventSourceInputID] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(inputs)), nil
}
