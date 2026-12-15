package automations

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// The checks of the Set field and Notify steps (ADR 0125): what a step is held to on its own
// (validateSetField), and what it is held to against the Workspace, at a save and at Publish
// (checkEffects).

// validateSetField checks a Set field on its own: it names a field, and its value is a literal, a
// clear or a property of the Event the Enrollment began with or of the one a Wait for event arrived
// on. The other subject of a property (an HTTP step's body) is not read yet.
func validateSetField(st *automationstep.Step, s automationstep.SetField) error {
	if s.Field == "" {
		return refuse(st, "a set field step names the custom field it sets")
	}
	switch s.Value.Kind {
	case ruleaction.Literal, ruleaction.Clear:
	case ruleaction.Property:
		switch s.Value.Source {
		case conditiontree.SourceTrigger:
		case conditiontree.SourceAwaited:
			if s.Value.Name == "" {
				return refuse(st, "a set field step copying an awaited event's property names the wait for event")
			}
		default:
			return refuse(st, "a set field step copies a property of the event the enrollment began with or of an awaited event only")
		}
		if s.Value.Key == "" {
			return refuse(st, "a set field step needs the property's key")
		}
	default:
		return refuse(st, fmt.Sprintf("unknown set field value %q", s.Value.Kind))
	}
	return nil
}

// checkEffects refuses a Set field whose Custom field the Workspace's catalogue has none of, which a
// Set field never creates and a core attribute is not, or whose literal the field's type does not
// read (contacts.TypeReads, the one type check of a Custom field's value); and a Notify whose Members
// or text the Notify module refuses, which at Publish (publish true) is also one on an Instance
// with no System sender.
func (m *Module) checkEffects(ctx context.Context, s *ent.Scoped, steps automationstep.Path, publish bool) error {
	var keys []string
	for _, st := range automationstep.All(steps) {
		if set, ok := st.Payload.(automationstep.SetField); ok {
			keys = append(keys, set.Field)
		}
	}
	fields := map[string]*ent.CustomField{}
	if len(keys) > 0 {
		var err error
		if fields, err = m.people.CustomFieldsByKey(ctx, s, lo.Uniq(keys)); err != nil {
			return err
		}
	}
	for _, st := range automationstep.All(steps) {
		switch p := st.Payload.(type) {
		case automationstep.SetField:
			field, ok := fields[p.Field]
			if !ok {
				return refuse(st, fmt.Sprintf("%q is no custom field of the Workspace", p.Field))
			}
			if p.Value.Kind == ruleaction.Literal && !contacts.TypeReads(field.Type, p.Value.Literal) {
				return refuse(st, fmt.Sprintf("the %s field %q does not read this value", field.Type, p.Field))
			}
			if p.Value.Kind == ruleaction.Property && p.Value.Source == conditiontree.SourceAwaited {
				if why := awaitedNamesProblem(steps, st.ID, []string{p.Value.Name}, "the awaited event it copies", "the step"); why != "" {
					return refuse(st, why)
				}
			}
		case automationstep.Notify:
			if err := m.checkNotify(ctx, s, st, p, publish); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *Module) checkNotify(ctx context.Context, s *ent.Scoped, st *automationstep.Step, p automationstep.Notify, publish bool) error {
	if m.notify == nil {
		return refuse(st, "this module cannot notify")
	}
	err := m.notify.Check(ctx, s, p.MembershipIDs, p.Text)
	if err == nil && publish {
		err = m.notify.CheckSender()
	}
	if bad, ok := errors.AsType[*notifies.InvalidError](err); ok {
		return refuse(st, bad.Detail)
	}
	return err
}
