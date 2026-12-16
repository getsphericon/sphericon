package automations

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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

// validateOptOut checks a Record opt-out on its own, by the rules the API's create of an Unsubscribe
// and a Rule's Action have (ADR 0277): a known Channel and a Sending source, which sms and telegram
// take as `everything` only. That an Automation it names is the Workspace's is checkEffects'.
func validateOptOut(st *automationstep.Step, s automationstep.OptOut) error {
	if !s.Channel.Valid() {
		return refuse(st, fmt.Sprintf("unknown channel %q", s.Channel))
	}
	if sendingsource.Required(s.SendingSource) != nil {
		return refuse(st, "a record opt-out step names a Sending source: everything, broadcasts or an automation")
	}
	switch s.Channel {
	case channels.SMS, channels.Telegram:
		if s.SendingSource != sendingsource.Everything() {
			return refuse(st, fmt.Sprintf("an %s opt-out is for everything", s.Channel))
		}
	case channels.Email:
	}
	return nil
}

// checkOptOutSources refuses a Record opt-out whose Sending source is an Automation the Workspace
// does not have, as the API's create of an Unsubscribe does: one archived is still a source to leave.
func checkOptOutSources(ctx context.Context, s *ent.Scoped, steps automationstep.Path) error {
	var named []int64
	for _, st := range automationstep.All(steps) {
		if p, ok := st.Payload.(automationstep.OptOut); ok {
			if id, isAutomation := p.SendingSource.AutomationID(); isAutomation {
				named = append(named, id)
			}
		}
	}
	if len(named) == 0 {
		return nil
	}
	found, err := s.Automation().Query().Where(automation.IDIn(lo.Uniq(named)...)).IDs(ctx)
	if err != nil {
		return err
	}
	for _, st := range automationstep.All(steps) {
		if p, ok := st.Payload.(automationstep.OptOut); ok {
			if id, isAutomation := p.SendingSource.AutomationID(); isAutomation && !slices.Contains(found, id) {
				return refuse(st, fmt.Sprintf("automation %d not found", id))
			}
		}
	}
	return nil
}

// checkEffects refuses a Set field the Workspace's catalogue cannot take (contacts.CheckFieldWrite,
// the one check of it), and a Notify whose Members or text the Notify module refuses, which at
// Publish (publish true) is also one on an Instance with no System sender.
func (m *Module) checkEffects(ctx context.Context, s *ent.Scoped, steps automationstep.Path, publish bool) error {
	if err := checkOptOutSources(ctx, s, steps); err != nil {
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
