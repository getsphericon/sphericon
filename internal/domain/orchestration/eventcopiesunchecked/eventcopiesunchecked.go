// Package eventcopiesunchecked holds the part of an Erasure that reaches the copies of an Event's
// properties orchestration keeps for a Contact who stays: an Enrollment's triggering Event and its
// key, the Event a Wait for event arrived on, and a Rule Firing's Event. It is a step of an Erasure
// (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs it in the one transaction of the Erasure; only a use case may
// import this one (ADR 0110). It writes the rows of two modules, automations and rules, so it has no
// owner of its own.
package eventcopiesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
)

// Module holds the step; the use case that runs it builds its own in its constructor
// (docs/architecture/modules.md, the unchecked operations).
type Module struct{}

// New builds the unchecked operations; they need nothing but the scope each call is given.
func New() *Module { return &Module{} }

// Forget takes values out of the copies kept for the Contacts of contactIDs. The Enrollments and the
// Firings stay and go on with what is left. An Enrollment key that repeats a value becomes its
// digest, so the Enrollments of a Contact stay apart. Run it inside the Erasure's transaction.
func (m *Module) Forget(ctx context.Context, s *ent.Scoped, contactIDs []int64, values forgotten.Values) error {
	if len(contactIDs) == 0 {
		return nil
	}
	if err := forgetInEnrollments(ctx, s, contactIDs, values); err != nil {
		return err
	}
	firings, err := s.RuleFiring().Query().
		Where(rulefiring.ContactIDIn(contactIDs...), rulefiring.PropertiesNotNil()).
		Select(rulefiring.FieldID, rulefiring.FieldProperties).All(ctx)
	if err != nil {
		return err
	}
	for _, f := range firings {
		if err := s.RuleFiring().UpdateOneID(f.ID).SetProperties(values.Without(f.Properties)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func forgetInEnrollments(ctx context.Context, s *ent.Scoped, contactIDs []int64, values forgotten.Values) error {
	runs, err := s.AutomationRun().Query().
		Where(automationrun.ContactIDIn(contactIDs...), automationrun.Or(automationrun.EventPropertiesNotNil(), automationrun.KeyValueNotNil())).
		Select(automationrun.FieldID, automationrun.FieldEventProperties, automationrun.FieldKeyValue).All(ctx)
	if err != nil {
		return err
	}
	for _, r := range runs {
		update := s.AutomationRun().UpdateOneID(r.ID)
		if r.EventProperties != nil {
			update.SetEventProperties(values.Without(r.EventProperties))
		}
		if r.KeyValue != nil && values.In(*r.KeyValue) {
			update.SetKeyValue(events.RecipientKey(*r.KeyValue))
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
	}
	records, err := s.AutomationStepRecord().Query().
		Where(automationsteprecord.HasRunWith(automationrun.ContactIDIn(contactIDs...)), automationsteprecord.AwaitedPropertiesNotNil()).
		Select(automationsteprecord.FieldID, automationsteprecord.FieldAwaitedProperties).All(ctx)
	if err != nil {
		return err
	}
	for _, r := range records {
		if err := s.AutomationStepRecord().UpdateOneID(r.ID).SetAwaitedProperties(values.Without(r.AwaitedProperties)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
