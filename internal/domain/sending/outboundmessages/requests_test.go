package outboundmessages_test

import (
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The tests build a Request as the Broadcast and Automation modules do from their rows (their own
// tests pin the key formats): Outbound send takes neutral values and holds no such constructor.

// broadcastRequest is the email Request of recipient rec of Broadcast b to c.
func broadcastRequest(b *ent.Broadcast, rec *ent.BroadcastRecipient, c *ent.Contact) outboundmessages.Request {
	content := outboundmessages.EmailContent{
		Subject: lo.FromPtr(b.Subject), Body: lo.FromPtr(b.Body), FromEmail: lo.FromPtr(b.FromEmail), FromName: lo.FromPtr(b.FromName),
	}
	return outboundmessages.Request{
		Key:         fmt.Sprintf("broadcast:%d", rec.ID),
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
		Key: fmt.Sprintf("broadcast:%d", rec.ID), BroadcastID: rec.BroadcastID, RecipientID: rec.ID, ContactID: rec.ContactID,
		Waited:  outboundmessages.Waited{Since: lo.FromPtr(rec.DeferredSince), Cause: lo.FromPtr(rec.DeferralCause)},
		Channel: b.Channel, TopicID: lo.FromPtr(b.TopicID), Cause: cause,
	}
}

// automationStep is the Request for the send Step stepID of the version run stands on.
func automationStep(a *ent.Automation, run *ent.AutomationRun, stepID automationstep.ID, integrationID *int64, c *ent.Contact, content outboundmessages.Content, waited outboundmessages.Waited) outboundmessages.Request {
	return outboundmessages.Request{
		Key:         fmt.Sprintf("automation:%d:%s", run.ID, stepID),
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
