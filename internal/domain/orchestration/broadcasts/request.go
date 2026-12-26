package broadcasts

import (
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The key of a Broadcast recipient's send is stored on every Outbound message made for it, so the
// format must not change while a send recorded under it may still be retried. It lives here, with
// the recipient it names, and Outbound send takes it as an opaque Request key.
func recipientKey(recipientID int64) string {
	return fmt.Sprintf("broadcast:%d", recipientID)
}

// contentOf is the Message content of Broadcast b, in the shape of its Channel (ADR 0078, 0080): on
// email its subject, body and From, on Telegram its text, image, buttons, link preview and
// unsubscribe button, on SMS its text and whether its links are tracked.
func contentOf(b *ent.Broadcast) (outboundmessages.Content, error) {
	switch b.Channel {
	case channels.Email:
		return emailContentOf(b), nil
	case channels.Telegram:
		return outboundmessages.TelegramContent{
			Text:              lo.FromPtr(b.Text),
			ImageURL:          lo.FromPtr(b.ImageURL),
			Buttons:           b.Buttons,
			NoLinkPreview:     !b.LinkPreview,
			UnsubscribeButton: lo.FromPtr(b.UnsubscribeButton),
		}, nil
	case channels.SMS:
		return outboundmessages.SMSContent{Text: lo.FromPtr(b.Text), NoLinkTracking: !b.LinkTracking}, nil
	case channels.WhatsApp:
		// No Broadcast content is of WhatsApp yet: refused below.
	}
	return nil, fmt.Errorf("broadcast %d is on channel %q, which has no content", b.ID, b.Channel)
}

// emailContentOf is the content of an email Broadcast (contentOf).
func emailContentOf(b *ent.Broadcast) outboundmessages.EmailContent {
	return outboundmessages.EmailContent{
		Subject:   lo.FromPtr(b.Subject),
		Body:      lo.FromPtr(b.Body),
		FromEmail: lo.FromPtr(b.FromEmail),
		FromName:  lo.FromPtr(b.FromName),
	}
}

// broadcastTest is the Test send of Broadcast b: its content, through the Integration a real send of
// it would use.
func broadcastTest(b *ent.Broadcast) (outboundmessages.BroadcastTest, error) {
	c, err := contentOf(b)
	if err != nil {
		return outboundmessages.BroadcastTest{}, err
	}
	return outboundmessages.BroadcastTest{Content: c, IntegrationID: b.IntegrationID}, nil
}

// recipientRequest is the Request for one recipient's message of Broadcast b on its Channel. Its
// Destination is the Contact's on that Channel: on email the address, which a Contact with none is
// Skipped for; a Channel of Bindings reads them when the message is sent. The recipient's wait so
// far (since its first Deferral, and the cause of its latest) is the Request's, which its message
// keeps once decided (ADR 0178).
func recipientRequest(b *ent.Broadcast, rec *ent.BroadcastRecipient, c *ent.Contact) (outboundmessages.Request, error) {
	msg, err := contentOf(b)
	if err != nil {
		return outboundmessages.Request{}, err
	}
	return outboundmessages.Request{
		Key:           recipientKey(rec.ID),
		Destination:   outboundmessages.ContactDestination(msg.Channel(), c),
		Contact:       c,
		Content:       msg,
		Track:         true,
		Ref:           outboundmessages.BroadcastRef{BroadcastID: b.ID, RecipientID: rec.ID, TopicID: eligibility.BroadcastTopic(b.Channel, lo.FromPtr(b.TopicID))},
		IntegrationID: b.IntegrationID,
		Waited:        recipientWaited(rec),
	}, nil
}

// recipientWaited is how a Broadcast recipient has waited so far: since its first Deferral, for
// the cause of its latest.
func recipientWaited(rec *ent.BroadcastRecipient) outboundmessages.Waited {
	return outboundmessages.Waited{Since: lo.FromPtr(rec.DeferredSince), Cause: lo.FromPtr(rec.DeferralCause)}
}

// recipientFailure is the Failure of recipient rec of Broadcast b: its send that can never go out.
func recipientFailure(b *ent.Broadcast, rec *ent.BroadcastRecipient, cause error) outboundmessages.Failure {
	return outboundmessages.Failure{
		Key: recipientKey(rec.ID), BroadcastID: rec.BroadcastID, RecipientID: rec.ID, ContactID: rec.ContactID,
		Waited: recipientWaited(rec), Channel: b.Channel, TopicID: lo.FromPtr(b.TopicID), Cause: cause,
	}
}
