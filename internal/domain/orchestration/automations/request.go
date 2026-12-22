package automations

import (
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

type messageStep struct {
	automation *ent.Automation
	run        *ent.AutomationRun
	version    int
	step       *automationstep.Step
	contact    *ent.Contact
}

// request is the Request for the send Step stepID of the version an Automation run stands on:
// its content, on the content's Channel, through the Integration the step names (nil: that Channel's
// default, ADR 0081). The Destination is the Contact's on that Channel; a Contact with none is
// Skipped with skipreason.NoDestination, recorded for the step like any other skip. Each Automation
// is its own unsubscribe Sending source. Email and Telegram use the Automation's Topic as their
// Sending source when one is assigned (ADR 0276). The message binds the Event the run began on as
// `event` (#752), and what the run kept by the names of its Steps: the Events its Wait for event
// Steps arrived on as `awaited` (ADR 0136) and the responses of its HTTP steps as `http` (ADR 0161).
// Its key is messageKey. waited is how the send has waited at the Step so far (the zero Waited: not at
// all), which its message keeps.
func (m messageStep) request(kept outboundmessages.Kept, content outboundmessages.Content, waited outboundmessages.Waited) outboundmessages.Request {
	a, run, stepID := m.automation, m.run, m.step.ID
	topicID := eligibility.AutomationTopic(content.Channel(), lo.FromPtr(a.TopicID))
	return outboundmessages.Request{
		Key:         messageKey(run.ID, stepID),
		Destination: outboundmessages.ContactDestination(content.Channel(), m.contact),
		Contact:     m.contact,
		Content:     content,
		Track:       true,
		Ref: outboundmessages.AutomationRef{
			AutomationID: a.ID, TopicID: topicID, RunID: run.ID,
			Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: run.VersionID, StepID: stepID}, Version: m.version},
		},
		IntegrationID: m.step.Integration(),
		Variables:     enrollmentVariables(run, kept),
		Waited:        waited,
	}
}

// messageKey is the key of the message the send Step stepID makes for the Enrollment runID. It names
// the run and the Step id, which every version keeps, so a Step inserted above it never changes the
// key (ADR 0122), and is stored on every Outbound message of the step, so its format must not change
// while a send recorded under it may still be retried.
func messageKey(runID int64, stepID automationstep.ID) string {
	return fmt.Sprintf("automation:%d:%s", runID, stepID)
}

// enrollmentVariables are the merge tags the run's steps bind besides the Contact's
// (outboundmessages.EnrollmentVariables), empty `event` for a nil run.
func enrollmentVariables(run *ent.AutomationRun, kept outboundmessages.Kept) map[string]any {
	if run == nil {
		return outboundmessages.EnrollmentVariables("", nil, kept)
	}
	return outboundmessages.EnrollmentVariables(lo.FromPtr(run.EventAction), run.EventProperties, kept)
}
