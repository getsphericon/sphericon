package rules

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// DryRunOutcome is whether a stored Event would fire a Rule, and if not, why.
type DryRunOutcome string

const (
	// WouldFire: the Event's action is a Trigger event and the Condition holds.
	WouldFire DryRunOutcome = "would_fire"
	// NotTriggered: the Event's action is none of the Rule's Trigger events.
	NotTriggered DryRunOutcome = "not_triggered"
	// Machine: software made the Event (a mail scanner's open or click, ADR 0053), and an Event
	// like that never triggers a Rule.
	Machine DryRunOutcome = "machine"
	// Backfill: the Event is history (a Backfill or an import's, events.IsHistory), and history never
	// triggers a Rule.
	Backfill DryRunOutcome = "backfill"
	// NoContact: the Event is about no Contact, so a Rule never reacts to it.
	NoContact DryRunOutcome = "no_contact"
	// ConditionNotMet: the Condition does not hold for the Contact right now.
	ConditionNotMet DryRunOutcome = "condition_not_met"
)

// PlannedAction is one Action a Rule would run, described for a person: its type and a one-line
// summary. A new Action kind needs only a case in Summary; an unknown one shows its type.
type PlannedAction struct {
	Type    ruleaction.Type
	Summary string
}

// DryRun is what a stored Event would do to a Rule. Actions are the ones that would run, in
// order, and empty unless the Outcome is WouldFire.
type DryRun struct {
	Outcome DryRunOutcome
	Actions []PlannedAction
}

// DryRun evaluates a stored Event against one Rule's draft, or its live version when it has no
// draft, as Evaluate does (the same Trigger event match and the same Condition evaluation, against
// the Contact's data now) and reports what would happen. It writes nothing and runs nothing: no Firing, no job, no Action. Unlike a
// real firing it ignores the Rule's status and activation time, so an inactive Rule can be tried.
// A deleted Rule acts on nothing, so it is not found here.
func (m *Module) DryRun(ctx context.Context, s *scoped.Scoped, ruleID, eventID int64) (DryRun, error) {
	r, err := m.Get(ctx, s, ruleID)
	if err != nil {
		return DryRun{}, err
	}
	if r.DiscardedAt != nil {
		return DryRun{}, ErrNotFound
	}
	stored, err := s.Event().Get(ctx, eventID)
	if err != nil {
		return DryRun{}, db.NotFoundAs(err, ErrEventNotFound)
	}
	if events.WasHistory(stored) {
		return DryRun{Outcome: Backfill}, nil
	}
	if stored.Machine {
		return DryRun{Outcome: Machine}, nil
	}
	if stored.ContactID == nil || !stored.LinkedOnRecording {
		return DryRun{Outcome: NoContact}, nil
	}
	if stored.SendLocked || stored.RuleCaused || stored.ReactionSuppressed {
		return DryRun{Outcome: NotTriggered}, nil
	}
	properties, err := events.ExactProperties(ctx, s, stored.ID)
	if err != nil {
		return DryRun{}, err
	}
	ev := Event{RowID: stored.ID, ContactID: *stored.ContactID, Action: stored.Action, Properties: events.BoundedProperties(properties)}

	// The draft is what the author is editing, so it is what a dry run tries; with none, the live
	// version (ADR 0065).
	v := versioneddefinition.Base(r)
	if v == nil {
		return DryRun{Outcome: NotTriggered}, nil
	}
	triggered, err := matchTriggers(ctx, s, []*ent.RuleVersion{v}, ev)
	if err != nil {
		return DryRun{}, err
	}
	if err := triggered[0].err; err != nil {
		return DryRun{}, err
	}
	if !triggered[0].matched {
		return DryRun{Outcome: NotTriggered}, nil
	}
	holds, err := m.holds(ctx, s, v.Condition, ev)
	if err != nil {
		return DryRun{}, err
	}
	if !holds {
		return DryRun{Outcome: ConditionNotMet}, nil
	}
	actions := v.Actions
	planned := make([]PlannedAction, 0, len(actions))
	for i := range actions {
		a := &actions[i]
		planned = append(planned, PlannedAction{Type: a.Type, Summary: a.Summary()})
	}
	return DryRun{Outcome: WouldFire, Actions: planned}, nil
}
