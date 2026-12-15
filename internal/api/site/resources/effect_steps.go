package resources

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// The Set field and Notify steps (ADR 0125) as the contract writes and shows them: each is the Rule
// Action of its type with the Step's id beside it, and a oneOf is beyond goverter.

// setFieldStepIn is a Set field step as a request wrote it.
func setFieldStepIn(s siteapi.SetFieldStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(s.ID), Payload: automationstep.SetField{Field: s.Field, Value: stepSetFieldValueIn(s.Value)}}
}

// notifyStepIn is a Notify step as a request wrote it.
func notifyStepIn(n siteapi.NotifyStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(n.ID), Payload: automationstep.Notify{MembershipIDs: convert.Keys(n.MembershipIds), Text: n.Text}}
}

// setFieldStepSum is the arm of a Set field step's view.
func setFieldStepSum(v automations.SetFieldView) siteapi.AutomationStepSum {
	return siteapi.NewSetFieldStepAutomationStepSum(siteapi.SetFieldStep{
		ID: siteapi.StepId(v.ID), Type: siteapi.SetFieldStepTypeSetField, Field: v.Field, Value: stepSetFieldValue(v.Value)})
}

// notifyStepSum is the arm of a Notify step's view.
func notifyStepSum(v automations.NotifyView) siteapi.AutomationStepSum {
	return siteapi.NewNotifyStepAutomationStepSum(siteapi.NotifyStep{
		ID: siteapi.StepId(v.ID), Type: siteapi.NotifyStepTypeNotify, MembershipIds: convert.IDs[siteapi.EntityId](v.MembershipIDs), Text: v.Text})
}

// stepSetFieldValueIn is what a Set field step writes, by the member of the union its `kind` selects:
// a oneOf is beyond goverter.
func stepSetFieldValueIn(v siteapi.SetFieldStepValueInput) ruleaction.Value {
	switch v.OneOf.Type {
	case siteapi.SetFieldLiteralInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(v.OneOf.SetFieldLiteralInput.Value)}
	case siteapi.SetFieldClearInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case siteapi.SetFieldStepPropertyInputSetFieldStepValueInputSum:
		p := v.OneOf.SetFieldStepPropertyInput
		out := ruleaction.Value{Kind: ruleaction.Property, Key: p.Key}
		switch p.Subject.OneOf.Type {
		case siteapi.TriggerSourceInputStepPropertySourceInputSum:
			out.Source = conditiontree.SourceTrigger
		case siteapi.AwaitedSourceInputStepPropertySourceInputSum:
			out.Source, out.Name = conditiontree.SourceAwaited, string(p.Subject.OneOf.AwaitedSourceInput.Name)
		default:
			panic(fmt.Sprintf("unexpected set field step subject: %v", p.Subject.OneOf.Type))
		}
		return out
	}
	panic(fmt.Sprintf("unexpected set field value kind: %v", v.OneOf.Type))
}

// stepSetFieldValue is what a Set field step writes in the arm of its kind.
func stepSetFieldValue(v ruleaction.Value) siteapi.SetFieldStepValue {
	switch v.Kind {
	case ruleaction.Literal:
		return siteapi.SetFieldStepValue{OneOf: siteapi.NewSetFieldLiteralSetFieldStepValueSum(siteapi.SetFieldLiteral{
			Kind: siteapi.SetFieldLiteralKindLiteral, Value: convert.RawOf(v.Literal)})}
	case ruleaction.Property:
		return siteapi.SetFieldStepValue{OneOf: siteapi.NewSetFieldStepPropertySetFieldStepValueSum(siteapi.SetFieldStepProperty{
			Kind: siteapi.SetFieldStepPropertyKindProperty, Key: v.Key, Subject: stepPropertySource(v)})}
	case ruleaction.Clear:
	}
	return siteapi.SetFieldStepValue{OneOf: siteapi.NewSetFieldClearSetFieldStepValueSum(siteapi.SetFieldClear{Kind: siteapi.SetFieldClearKindClear})}
}

// stepPropertySource is whose property a Set field step copies, in the arm of its source.
func stepPropertySource(v ruleaction.Value) siteapi.StepPropertySource {
	if v.Source == conditiontree.SourceAwaited {
		return siteapi.StepPropertySource{OneOf: siteapi.NewAwaitedSourceStepPropertySourceSum(siteapi.AwaitedSource{
			Kind: siteapi.AwaitedSourceKindAwaited, Name: siteapi.StepName(v.Name)})}
	}
	return siteapi.StepPropertySource{OneOf: siteapi.NewTriggerSourceStepPropertySourceSum(siteapi.TriggerSource{Kind: siteapi.TriggerSourceKindTrigger})}
}
