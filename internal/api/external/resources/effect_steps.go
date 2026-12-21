package resources

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"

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
		ID: externalapi.StepID(v.ID), Type: externalapi.SetFieldStepTypeSetField, Field: v.Field, Value: stepSetFieldValue(v.Value)})
}

// notifyStepSum is the arm of a Notify step's view.
func notifyStepSum(v automations.NotifyView) externalapi.AutomationStepSum {
	return externalapi.NewNotifyStepAutomationStepSum(externalapi.NotifyStep{
		ID: externalapi.StepID(v.ID), Type: externalapi.NotifyStepTypeNotify, MembershipIds: convert.IDs[externalapi.EntityID](v.MembershipIDs), Text: v.Text})
}

// optOutStepIn is a Record opt-out step (ADR 0277) as a request wrote it. A kind and an Automation that
// do not go together name no source (the zero Source), which the save refuses, naming the Step.
func optOutStepIn(c Inputs, o externalapi.RecordOptOutStepInput) automationstep.Step {
	source, err := validation.SendingSourceOf(c.SendingSourceKindIn(o.SendingSource.Kind), entityIDPtrIn(o.SendingSource.AutomationID), entityIDPtrIn(o.SendingSource.TopicID))
	if err != nil {
		source = sendingsource.Source{}
	}
	return automationstep.Step{ID: stepIDIn(o.ID), Payload: automationstep.OptOut{Channel: c.ChannelStateChannelIn(o.Channel), SendingSource: source}}
}

// optOutStepSum is the arm of a Record opt-out step's view.
func optOutStepSum(c Converter, v automations.OptOutView) externalapi.AutomationStepSum {
	return externalapi.NewRecordOptOutStepAutomationStepSum(externalapi.RecordOptOutStep{
		ID: externalapi.StepID(v.ID), Type: externalapi.RecordOptOutStepTypeRecordOptOut, Channel: c.ChannelStateChannelToResource(v.Channel),
		SendingSource: sendingSource(c, v.SendingSource.Kind(), v.SendingSource.AutomationRef(), v.SendingSource.TopicRef())})
}

// stepSetFieldValueIn is what a Set field step writes, by the member of the union its `kind` selects.
func stepSetFieldValueIn(v externalapi.SetFieldStepValueInput) ruleaction.Value {
	switch v.OneOf.Type {
	case externalapi.SetFieldLiteralInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(v.OneOf.SetFieldLiteralInput.Value)}
	case externalapi.SetFieldClearInputSetFieldStepValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case externalapi.SetFieldStepPropertyInputSetFieldStepValueInputSum:
		p := v.OneOf.SetFieldStepPropertyInput
		switch p.Subject.OneOf.Type {
		case externalapi.TriggerSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: p.Key}
		case externalapi.AwaitedSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceAwaited, Name: string(p.Subject.OneOf.AwaitedSourceInput.Name), Key: p.Key}
		case externalapi.HTTPSourceInputStepPropertySourceInputSum:
			return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceHttp, Name: string(p.Subject.OneOf.HTTPSourceInput.Name), Key: p.Key}
		}
		panic(fmt.Sprintf("unexpected set field subject: %v", p.Subject.OneOf.Type))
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
		subject := externalapi.StepPropertySource{OneOf: externalapi.NewTriggerSourceStepPropertySourceSum(externalapi.TriggerSource{Kind: externalapi.TriggerSourceKindTrigger})}
		switch v.Source {
		case conditiontree.SourceAwaited:
			subject = externalapi.StepPropertySource{OneOf: externalapi.NewAwaitedSourceStepPropertySourceSum(externalapi.AwaitedSource{Kind: externalapi.AwaitedSourceKindAwaited, Name: externalapi.StepName(v.Name)})}
		case conditiontree.SourceHttp:
			subject = externalapi.StepPropertySource{OneOf: externalapi.NewHTTPSourceStepPropertySourceSum(externalapi.HTTPSource{Kind: externalapi.HTTPSourceKindHTTP, Name: externalapi.StepName(v.Name)})}
		case conditiontree.SourceTrigger:
		}
		return externalapi.SetFieldStepValue{OneOf: externalapi.NewSetFieldStepPropertySetFieldStepValueSum(externalapi.SetFieldStepProperty{
			Kind: externalapi.SetFieldStepPropertyKindProperty, Key: v.Key, Subject: subject})}
	case ruleaction.Clear:
	}
	return externalapi.SetFieldStepValue{OneOf: externalapi.NewSetFieldClearSetFieldStepValueSum(externalapi.SetFieldClear{Kind: externalapi.SetFieldClearKindClear})}
}
