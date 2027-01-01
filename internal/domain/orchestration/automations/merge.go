package automations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// EnrollmentMerge is a plan read under both Contact locks. The caller must move the Rule
// Firings after applying it, in the same transaction (ADR 0250).
type EnrollmentMerge struct {
	Ending   []int64
	Count    int
	from, to int64
	runs     []*ent.AutomationRun
	last     map[int64]int
	held     map[occurrenceKey]bool
}

type occurrenceKey struct {
	automation int64
	occurrence datetrigger.StoredOccurrence
	locked     bool
}

type activeKey struct {
	automation int64
	keyed      bool
	value      string
}

func activeOf(r *ent.AutomationRun) activeKey {
	return activeKey{r.AutomationID, r.KeyValue != nil, lo.FromPtr(r.KeyValue)}
}

// PlanMerge reads only the fields that constrain a move, in descending ordinal order
// so assigning the new ordinals never collides with a row waiting to move.
func (m *Module) PlanMerge(ctx context.Context, s *scoped.Scoped, from, to contactlock.Locked) (*EnrollmentMerge, error) {
	p := &EnrollmentMerge{from: from.Contact().ID, to: to.Contact().ID, last: map[int64]int{}, held: map[occurrenceKey]bool{}, Ending: []int64{}}
	rows, err := s.AutomationRun().Query().Where(automationrun.ContactIDIn(p.from, p.to)).
		Select(automationrun.FieldID, automationrun.FieldContactID, automationrun.FieldAutomationID, automationrun.FieldOrdinal, automationrun.FieldOccurrence, automationrun.FieldProgressState, automationrun.FieldKeyValue, automationrun.FieldFiringID).
		Order(ent.Desc(automationrun.FieldOrdinal), ent.Asc(automationrun.FieldID)).ForUpdate().All(ctx)
	if err != nil {
		return nil, err
	}
	active := map[activeKey]bool{}
	for _, r := range rows {
		if r.ContactID == p.from {
			p.runs = append(p.runs, r)
			continue
		}
		p.last[r.AutomationID] = max(p.last[r.AutomationID], r.Ordinal)
		if r.ProgressState == runstate.ProgressStateActive {
			active[activeOf(r)] = true
		}
		if r.Occurrence != nil {
			p.held[occurrenceKey{r.AutomationID, *r.Occurrence, false}] = true
		}
	}
	p.Count = len(p.runs)
	for _, r := range p.runs {
		if r.ProgressState == runstate.ProgressStateActive && active[activeOf(r)] {
			p.Ending = append(p.Ending, r.ID)
		}
	}
	return p, nil
}

// MergeIn ends competing Enrollments silently and appends the moved history to the
// survivor's. Only a date occurrence is unique per Contact. Event and Firing keys
// are already unique across Contacts in the Workspace.
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, p *EnrollmentMerge) error {
	if len(p.Ending) > 0 {
		now := m.now()
		active := func(context.Context) (runstate.ProgressState, error) { return runstate.ProgressStateActive, nil }
		if err := machineOf(s, automationrun.IDIn(p.Ending...), active, now, endingDetails(runstate.ExitReasonMerged, "")).FireCtx(ctx, triggerExit); err != nil {
			return err
		}
		if err := afterEnd(ctx, s, p.Ending, triggerExit, now); err != nil {
			return err
		}
	}
	for _, r := range p.runs {
		q := s.AutomationRun().UpdateOneID(r.ID).SetOrdinal(p.last[r.AutomationID] + r.Ordinal)
		if r.Occurrence != nil && p.held[occurrenceKey{r.AutomationID, *r.Occurrence, false}] {
			q.ClearOccurrence()
		}
		// The owner key moves these Enrollments when the Firing moves.
		if r.FiringID == nil {
			q.SetContactID(p.to)
		}
		if err := q.Exec(ctx); err != nil {
			return err
		}
	}
	return moveSkips(ctx, s, p)
}

func moveSkips(ctx context.Context, s *scoped.Scoped, p *EnrollmentMerge) error {
	rows, err := s.AutomationSkippedEntry().Query().Where(automationskippedentry.ContactIDIn(p.from, p.to), automationskippedentry.OccurrenceNotNil()).All(ctx)
	if err != nil {
		return err
	}
	key := func(r *ent.AutomationSkippedEntry) occurrenceKey {
		return occurrenceKey{r.AutomationID, *r.Occurrence, r.Reason == automationstep.SkipSendLocked}
	}
	held := map[occurrenceKey]bool{}
	for _, r := range rows {
		if r.ContactID == p.to {
			held[key(r)] = true
		}
	}
	for _, r := range rows {
		if r.ContactID == p.from && held[key(r)] {
			if err := s.AutomationSkippedEntry().UpdateOneID(r.ID).ClearOccurrence().Exec(ctx); err != nil {
				return err
			}
		}
	}
	return s.AutomationSkippedEntry().Update().Where(automationskippedentry.ContactID(p.from)).SetContactID(p.to).Exec(ctx)
}
