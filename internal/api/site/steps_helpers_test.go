package site_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// storedEmail is the email step at i of a stored path.
func storedEmail(t *testing.T, p automationstep.Path, i int) automationstep.Email {
	t.Helper()
	step, err := lo.Nth(p.Steps, i)
	require.NoError(t, err, "the path has a step %d", i)
	email, ok := step.Payload.(automationstep.Email)
	require.True(t, ok, "step %d is an email step", i)
	return email
}

// storedHTTP is the HTTP step at i of a stored path.
func storedHTTP(t *testing.T, p automationstep.Path, i int) automationstep.HTTP {
	t.Helper()
	step, err := lo.Nth(p.Steps, i)
	require.NoError(t, err, "the path has a step %d", i)
	call, ok := step.Payload.(automationstep.HTTP)
	require.True(t, ok, "step %d is an HTTP step", i)
	return call
}

// siteStepIDs are the ids of a version's Steps, in order.
func siteStepIDs(p siteapi.AutomationPath) []string {
	ids := make([]string, len(p.Steps))
	for i := range p.Steps {
		switch s := &p.Steps[i].OneOf; s.Type {
		case siteapi.EmailStepAutomationStepSum:
			ids[i] = uuid.UUID(s.EmailStep.ID).String()
		case siteapi.TelegramStepAutomationStepSum:
			ids[i] = uuid.UUID(s.TelegramStep.ID).String()
		case siteapi.SMSStepAutomationStepSum:
			ids[i] = uuid.UUID(s.SMSStep.ID).String()
		case siteapi.WhatsAppStepAutomationStepSum:
			ids[i] = uuid.UUID(s.WhatsAppStep.ID).String()
		case siteapi.EnrollStepAutomationStepSum:
			ids[i] = uuid.UUID(s.EnrollStep.ID).String()
		case siteapi.SetFieldStepAutomationStepSum:
			ids[i] = uuid.UUID(s.SetFieldStep.ID).String()
		case siteapi.NotifyStepAutomationStepSum:
			ids[i] = uuid.UUID(s.NotifyStep.ID).String()
		case siteapi.RecordOptOutStepAutomationStepSum:
			ids[i] = uuid.UUID(s.RecordOptOutStep.ID).String()
		case siteapi.WaitStepAutomationStepSum:
			ids[i] = uuid.UUID(s.WaitStep.ID).String()
		case siteapi.WaitUntilStepAutomationStepSum:
			ids[i] = uuid.UUID(s.WaitUntilStep.ID).String()
		case siteapi.ApplyTagStepAutomationStepSum:
			ids[i] = uuid.UUID(s.ApplyTagStep.ID).String()
		case siteapi.RemoveTagStepAutomationStepSum:
			ids[i] = uuid.UUID(s.RemoveTagStep.ID).String()
		case siteapi.HTTPStepAutomationStepSum:
			ids[i] = uuid.UUID(s.HTTPStep.ID).String()
		case siteapi.EndStepAutomationStepSum:
			ids[i] = uuid.UUID(s.EndStep.ID).String()
		case siteapi.BranchStepAutomationStepSum:
			ids[i] = uuid.UUID(s.BranchStep.ID).String()
		case siteapi.SplitStepAutomationStepSum:
			ids[i] = uuid.UUID(s.SplitStep.ID).String()
		case siteapi.WaitForEventStepAutomationStepSum:
			ids[i] = uuid.UUID(s.WaitForEventStep.ID).String()
		}
	}
	return ids
}
