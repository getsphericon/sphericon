package resources

import (
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// The Set field and Notify steps (ADR 0125) as the contract writes and shows them: each is the Rule
// Action of its type with the Step's id beside it, and a oneOf is beyond goverter.

// setFieldStepIn is a Set field step as a request wrote it.
func setFieldStepIn(s externalapi.SetFieldStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(s.ID), Payload: automationstep.SetField{Field: s.Field, Value: setFieldValueIn(s.Value)}}
}

// notifyStepIn is a Notify step as a request wrote it.
func notifyStepIn(n externalapi.NotifyStepInput) automationstep.Step {
	return automationstep.Step{ID: stepIDIn(n.ID), Payload: automationstep.Notify{MembershipIDs: convert.Keys(n.MembershipIds), Text: n.Text}}
}

// setFieldStepSum is the arm of a Set field step's view.
func setFieldStepSum(v automations.SetFieldView) externalapi.AutomationStepSum {
	return externalapi.NewSetFieldStepAutomationStepSum(externalapi.SetFieldStep{
		ID: externalapi.StepId(v.ID), Type: externalapi.SetFieldStepTypeSetField, Field: v.Field, Value: setFieldValue(v.Value)})
}

// notifyStepSum is the arm of a Notify step's view.
func notifyStepSum(v automations.NotifyView) externalapi.AutomationStepSum {
	return externalapi.NewNotifyStepAutomationStepSum(externalapi.NotifyStep{
		ID: externalapi.StepId(v.ID), Type: externalapi.NotifyStepTypeNotify, MembershipIds: convert.IDs[externalapi.EntityId](v.MembershipIDs), Text: v.Text})
}
