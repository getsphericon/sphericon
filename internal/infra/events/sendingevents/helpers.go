package sendingevents

import (
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func automationStepOrNull(s *automationstep.Sent) *webhookAutomationStep {
	if s == nil {
		return nil
	}
	return &webhookAutomationStep{Version: narrow.Int32(s.Version), StepID: s.StepID.String()}
}

// setAutomationStep names on an Event's properties the version, by its number, and the Step id of
// the Automation message it is about (ADR 0122), and returns the version and Step its row keeps:
// none for any other message.
func setAutomationStep(props map[string]any, sent *automationstep.Sent) *automationstep.VersionStep {
	if sent == nil {
		return nil
	}
	props[systemevent.AutomationVersionProperty] = sent.Version
	props[systemevent.AutomationStepIDProperty] = sent.StepID.String()
	return &sent.VersionStep
}
