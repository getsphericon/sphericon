package resources

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// The Set field and Notify steps (ADR 0125) as the contract writes and shows them: each is the Rule
// Action of its type with the Step's id beside it, and a oneOf is beyond goverter.

// setFieldStepIn is a Set field step as a request wrote it.
func setFieldStepIn(s externalapi.SetFieldStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(s.ID), Payload: automationstep.SetField{Field: s.Field, Value: stepSetFieldValueIn(s.Value)}}
}

// notifyStepIn is a Notify step as a request wrote it.
func notifyStepIn(n externalapi.NotifyStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(n.ID), Payload: automationstep.Notify{MembershipIDs: convert.Keys(n.MembershipIds), Text: n.Text}}
}

// setFieldStepSum is the arm of a Set field step's view.
func setFieldStepSum(v automations.SetFieldView) externalapi.AutomationStepSum {
	return externalapi.NewSetFieldStepAutomationStepSum(externalapi.SetFieldStep{
		ID: externalapi.StepId(v.ID), Type: externalapi.SetFieldStepTypeSetField, Field: v.Field, Value: stepSetFieldValue(v.Value)})
}

// notifyStepSum is the arm of a Notify step's view.
func notifyStepSum(v automations.NotifyView) externalapi.AutomationStepSum {
	return externalapi.NewNotifyStepAutomationStepSum(externalapi.NotifyStep{
		ID: externalapi.StepId(v.ID), Type: externalapi.NotifyStepTypeNotify, MembershipIds: convert.IDs[externalapi.EntityId](v.MembershipIDs), Text: v.Text})
}

// stepSetFieldValueIn is what a Set field step writes, by the member of the union its `kind` selects:
// a oneOf is beyond goverter.
func stepSetFieldValueIn(v externalapi.SetFieldStepValueInput) ruleaction.Value {
	switch v.OneOf.Type {
	case externalapi.SetFieldLiteralInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(v.OneOf.SetFieldLiteralInput.Value)}
	case externalapi.SetFieldClearInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case externalapi.SetFieldStepPropertyInputSetFieldStepValueInputSum:
		p := v.OneOf.SetFieldStepPropertyInput
		out := ruleaction.Value{Kind: ruleaction.Property, Key: p.Key}
		switch p.Subject.OneOf.Type {
		case externalapi.TriggerSourceInputStepPropertySourceInputSum:
			out.Source = conditiontree.SourceTrigger
		case externalapi.AwaitedSourceInputStepPropertySourceInputSum:
			out.Source, out.Name = conditiontree.SourceAwaited, string(p.Subject.OneOf.AwaitedSourceInput.Name)
		default:
			panic(fmt.Sprintf("unexpected set field step subject: %v", p.Subject.OneOf.Type))
		}
		return out
	}
	panic(fmt.Sprintf("unexpected set field value kind: %v", v.OneOf.Type))
}

// stepSetFieldValue is what a Set field step writes in the arm of its kind.
func stepSetFieldValue(v ruleaction.Value) externalapi.SetFieldStepValue {
	switch v.Kind {
	case ruleaction.Literal:
		return externalapi.SetFieldStepValue{OneOf: externalapi.NewSetFieldLiteralSetFieldStepValueSum(externalapi.SetFieldLiteral{
			Kind: externalapi.SetFieldLiteralKindLiteral, Value: convert.RawOf(v.Literal)})}
	case ruleaction.Property:
		return externalapi.SetFieldStepValue{OneOf: externalapi.NewSetFieldStepPropertySetFieldStepValueSum(externalapi.SetFieldStepProperty{
			Kind: externalapi.SetFieldStepPropertyKindProperty, Key: v.Key, Subject: stepPropertySource(v)})}
	case ruleaction.Clear:
	}
	return externalapi.SetFieldStepValue{OneOf: externalapi.NewSetFieldClearSetFieldStepValueSum(externalapi.SetFieldClear{Kind: externalapi.SetFieldClearKindClear})}
}

// stepPropertySource is whose property a Set field step copies, in the arm of its source.
func stepPropertySource(v ruleaction.Value) externalapi.StepPropertySource {
	if v.Source == conditiontree.SourceAwaited {
		return externalapi.StepPropertySource{OneOf: externalapi.NewAwaitedSourceStepPropertySourceSum(externalapi.AwaitedSource{
			Kind: externalapi.AwaitedSourceKindAwaited, Name: externalapi.StepName(v.Name)})}
	}
	return externalapi.StepPropertySource{OneOf: externalapi.NewTriggerSourceStepPropertySourceSum(externalapi.TriggerSource{Kind: externalapi.TriggerSourceKindTrigger})}
}
