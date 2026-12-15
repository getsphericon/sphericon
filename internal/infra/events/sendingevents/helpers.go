package sendingevents

import (
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// automationStepData is the version and the Step of the Automation message an Event is about.
type automationStepData struct {
	Version int               `json:"version"`
	StepID  automationstep.ID `json:"stepId"`
}

func automationStepOrNull(s *automationstep.Sent) *automationStepData {
	if s == nil {
		return nil
	}
	return &automationStepData{Version: s.Version, StepID: s.StepID}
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
