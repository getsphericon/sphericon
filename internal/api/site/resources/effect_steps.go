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

// stepSetFieldValueIn is what a Set field step writes, by the member of the union its `kind` selects.
func stepSetFieldValueIn(v siteapi.SetFieldStepValueInput) ruleaction.Value {
	switch v.OneOf.Type {
	case siteapi.SetFieldLiteralInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(v.OneOf.SetFieldLiteralInput.Value)}
	case siteapi.SetFieldClearInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case siteapi.SetFieldStepPropertyInputSetFieldStepValueInputSum:
		p := v.OneOf.SetFieldStepPropertyInput
		switch p.Subject.OneOf.Type {
		case siteapi.TriggerSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: p.Key}
		case siteapi.AwaitedSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceAwaited, Name: string(p.Subject.OneOf.AwaitedSourceInput.Name), Key: p.Key}
		case siteapi.HttpSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceHttp, Name: string(p.Subject.OneOf.HttpSourceInput.Name), Key: p.Key}
		}
		panic(fmt.Sprintf("unexpected set field subject: %v", p.Subject.OneOf.Type))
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
		subject := siteapi.StepPropertySource{OneOf: siteapi.NewTriggerSourceStepPropertySourceSum(siteapi.TriggerSource{Kind: siteapi.TriggerSourceKindTrigger})}
		switch v.Source {
		case conditiontree.SourceAwaited:
			subject = siteapi.StepPropertySource{OneOf: siteapi.NewAwaitedSourceStepPropertySourceSum(siteapi.AwaitedSource{Kind: siteapi.AwaitedSourceKindAwaited, Name: siteapi.StepName(v.Name)})}
		case conditiontree.SourceHttp:
			subject = siteapi.StepPropertySource{OneOf: siteapi.NewHttpSourceStepPropertySourceSum(siteapi.HttpSource{Kind: siteapi.HttpSourceKindHTTP, Name: siteapi.StepName(v.Name)})}
		case conditiontree.SourceTrigger:
		}
		return siteapi.SetFieldStepValue{OneOf: siteapi.NewSetFieldStepPropertySetFieldStepValueSum(siteapi.SetFieldStepProperty{
			Kind: siteapi.SetFieldStepPropertyKindProperty, Key: v.Key, Subject: subject})}
	case ruleaction.Clear:
	}
	return siteapi.SetFieldStepValue{OneOf: siteapi.NewSetFieldClearSetFieldStepValueSum(siteapi.SetFieldClear{Kind: siteapi.SetFieldClearKindClear})}
}
