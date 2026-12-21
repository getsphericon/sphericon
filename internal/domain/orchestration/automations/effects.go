package automations

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The checks of the Set field and Notify steps (ADR 0125): what a step is held to on its own
// (validateSetField), and what it is held to against the Workspace, at a save and at Publish
// (checkEffects).

// validateSetField checks a Set field on its own: it names a field, and its value is a literal, a
// clear or a property of the Event the Enrollment began with, of the one a Wait for event arrived on
// or of an HTTP step's response body, the last two of which must name their step (checkAwaitedTests
// checks that one comes before).
func validateSetField(st *automationstep.Step, s automationstep.SetField) error {
	if s.Field == "" {
		return refuseAt(st, fieldname.Field, "a set field step names the custom field it sets")
	}
	switch s.Value.Kind {
	case ruleaction.Literal, ruleaction.Clear:
	case ruleaction.Property:
		switch s.Value.Source {
		case conditiontree.SourceTrigger:
		case conditiontree.SourceAwaited, conditiontree.SourceHttp:
			if s.Value.Name == "" {
				return refuseAt(st, validation.Nested(validation.Nested(fieldname.Value, fieldname.Subject), fieldname.Name), "a set field step copying from a wait for event or an http step names it")
			}
		default:
			return refuseAt(st, validation.Nested(fieldname.Value, fieldname.Subject), "a set field step copies a property of the event the enrollment began with an awaited event or an http step's response")
		}
		if s.Value.Key == "" {
			return refuseAt(st, validation.Nested(fieldname.Value, fieldname.Key), "a set field step needs the property's key")
		}
	default:
		return refuseAt(st, validation.Nested(fieldname.Value, fieldname.Kind), fmt.Sprintf("unknown set field value %q", s.Value.Kind))
	}
	return nil
}

// validateOptOut checks a Record opt-out on its own, by the one check a Rule's Action has
// (ruleaction.OptOutMember.Problem, ADR 0277). That an Automation it names is the Workspace's is
// checkEffects'.
func validateOptOut(st *automationstep.Step, s automationstep.OptOut) error {
	if _, why := ruleaction.OptOutMember(s).Problem(); why != "" {
		return refuse(st, why)
	}
	return nil
}

// checkOptOutSources refuses a Record opt-out whose Sending source is an Automation or a Topic the
// Workspace does not have, by the one check a Rule's Action has (rules.Module.UnknownOptOutSource).
func (m *DefinitionChecks) checkOptOutSources(ctx context.Context, s *ent.Scoped, steps automationstep.Path) error {
	var sources []sendingsource.Source
	var places []*automationstep.Step
	for _, st := range automationstep.All(steps) {
		if p, ok := st.Payload.(automationstep.OptOut); ok {
			sources, places = append(sources, p.SendingSource), append(places, st)
		}
	}
	unknown, err := m.rules.UnknownOptOutSource(ctx, s, sources)
	if err != nil || unknown == nil {
		return err
	}
	return refuse(places[unknown.Index], unknown.Reason())
}

// checkEffects refuses a Set field the Workspace's catalogue cannot take (contacts.CheckFieldWrite,
// the one check of it), and a Notify whose Members or text the Notify module refuses, which at
// Publish (publish true) is also one on an Instance with no System sender.
func (m *DefinitionChecks) checkEffects(ctx context.Context, s *ent.Scoped, steps automationstep.Path, publish bool) error {
	if err := m.checkOptOutSources(ctx, s, steps); err != nil {
		return err
	}
	var keys []string
	for _, st := range automationstep.All(steps) {
		if set, ok := st.Payload.(automationstep.SetField); ok {
			keys = append(keys, set.Field)
		}
	}
	fields, err := m.people.CustomFieldsByKey(ctx, s, lo.Uniq(keys))
	if err != nil {
		return err
	}
	for _, st := range automationstep.All(steps) {
		switch p := st.Payload.(type) {
		case automationstep.SetField:
			if err := contacts.CheckFieldWrite(fields[p.Field], ruleaction.SetFieldMember(p)); err != nil {
				// A literal the field's type does not read is about the value, any other refusal the field.
				at := fieldname.Field
				if errors.Is(err, contacts.ErrCustomFieldType) {
					at = validation.Nested(fieldname.Value, fieldname.Value)
				}
				return refuseAt(st, at, validation.Message(err))
			}
		case automationstep.Notify:
			err := m.notify.Check(ctx, s, p.MembershipIDs, p.Text)
			if err == nil && publish {
				err = m.notify.CheckSender()
			}
			if validation.IsRefusal(err) {
				return refusePart(st, "", err)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *DefinitionChecks) previewNotify(ctx context.Context, s *ent.Scoped, walk *previewWalk, p automationstep.Notify) (notifies.Outcome, error) {
	return m.notify.PreviewStep(ctx, s, walk.contact, notifies.StepNotify{
		MembershipIDs: p.MembershipIDs, Text: p.Text, Variables: enrollmentVariables(walk.run, walk.kept),
	})
}
