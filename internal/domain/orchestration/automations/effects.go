package automations

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The checks of the Set field, Notify and Record opt-out steps against the Workspace, at a save and at
// Publish (checkEffects, ADR 0125); what a step is held to on its own is stepcheck.Each's.

// checkOptOutSources refuses a Record opt-out whose Sending source is an Automation or a Topic the
// Workspace does not have, by the one check a Rule's Action has (rules.Module.UnknownOptOutSource).
func (m *DefinitionChecks) checkOptOutSources(ctx context.Context, s *scoped.Scoped, steps automationstep.Path) error {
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
func (m *DefinitionChecks) checkEffects(ctx context.Context, s *scoped.Scoped, steps automationstep.Path, publish bool) error {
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
				return refuseAt(st, at, validation.TextOf(err))
			}
		case automationstep.Notify:
			err := m.notify.Check(ctx, s, notifies.CheckInput{MembershipIDs: p.MembershipIDs, Text: p.Text, Publish: publish})
			if validation.IsRefusal(err) {
				return refusePart(st, "", err)
			}
			if err != nil {
				return err
			}
		default: // the other kinds are checked elsewhere (stepcheck, checkEnrollTargets)
		}
	}
	return nil
}

func (m *DefinitionChecks) previewNotify(ctx context.Context, s *scoped.Scoped, walk *previewWalk, p automationstep.Notify) (notifies.Outcome, error) {
	return m.notify.PreviewStep(ctx, s, walk.contact, notifies.StepNotify{
		MembershipIDs: p.MembershipIDs, Text: p.Text, Variables: enrollmentVariables(walk.run, walk.kept),
	})
}
