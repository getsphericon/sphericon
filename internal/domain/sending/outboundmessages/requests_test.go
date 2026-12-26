package outboundmessages_test

import (
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The tests build a Request from the rows of a Broadcast and of an Automation. Outbound send takes
// neutral values and its key is opaque to it, so a test names a send by a key of its own, one no
// Broadcast or Automation module writes, and the key formats stay those modules' alone.

// broadcastRequest is the email Request of recipient rec of Broadcast b to c.
func broadcastRequest(b *ent.Broadcast, v *ent.BroadcastVariant, rec *ent.BroadcastRecipient, c *ent.Contact) outboundmessages.Request {
	content := outboundmessages.EmailContent{
		Subject: lo.FromPtr(v.Subject), Body: lo.FromPtr(v.Body), FromEmail: lo.FromPtr(b.FromEmail), FromName: lo.FromPtr(v.FromName),
	}
	return outboundmessages.Request{
		Key:         fmt.Sprintf("test-recipient:%d", rec.ID),
		Destination: outboundmessages.ContactDestination(content.Channel(), c),
		Contact:     c,
		Content:     content,
		Track:       true,
		Ref:         outboundmessages.BroadcastRef{BroadcastID: b.ID, RecipientID: rec.ID, TopicID: eligibility.BroadcastTopic(b.Channel, lo.FromPtr(b.TopicID))},
		Waited:      outboundmessages.Waited{Since: lo.FromPtr(rec.DeferredSince), Cause: lo.FromPtr(rec.DeferralCause)},
	}
}

// recipientFailure is the Failure of recipient rec of Broadcast b.
func recipientFailure(b *ent.Broadcast, rec *ent.BroadcastRecipient, cause error) outboundmessages.Failure {
	return outboundmessages.Failure{
		Key: fmt.Sprintf("test-recipient:%d", rec.ID), BroadcastID: rec.BroadcastID, RecipientID: rec.ID, ContactID: rec.ContactID,
		Waited:  outboundmessages.Waited{Since: lo.FromPtr(rec.DeferredSince), Cause: lo.FromPtr(rec.DeferralCause)},
		Channel: b.Channel, TopicID: lo.FromPtr(b.TopicID), Cause: cause,
	}
}

// automationStep is the Request for the send Step stepID of the version run stands on.
func automationStep(a *ent.Automation, run *ent.AutomationRun, stepID automationstep.ID, integrationID *int64, c *ent.Contact, content outboundmessages.Content, waited outboundmessages.Waited) outboundmessages.Request {
	return outboundmessages.Request{
		Key:         fmt.Sprintf("test-step:%d:%s", run.ID, stepID),
		Destination: outboundmessages.ContactDestination(content.Channel(), c),
		Contact:     c,
		Content:     content,
		Track:       true,
		Ref: outboundmessages.AutomationRef{
			AutomationID: a.ID, TopicID: eligibility.AutomationTopic(content.Channel(), lo.FromPtr(a.TopicID)), RunID: run.ID,
			Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: run.VersionID, StepID: stepID}, Version: 1},
		},
		IntegrationID: integrationID,
		Variables:     outboundmessages.EnrollmentVariables(lo.FromPtr(run.EventAction), run.EventProperties, outboundmessages.Kept{}),
		Waited:        waited,
	}
}
