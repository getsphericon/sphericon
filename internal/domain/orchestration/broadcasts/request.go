package broadcasts

import (
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/feedlist"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The key of a Broadcast recipient's send is stored on every Outbound message made for it, so the
// format must not change while a send recorded under it may still be retried. It lives here, with
// the recipient it names, and Outbound send takes it as an opaque Request key.
func recipientKey(recipientID int64) string {
	return fmt.Sprintf("broadcast:%d", recipientID)
}

// contentOf is the Message content of Broadcast b, its first Variant's (firstVariant), in the shape
// of its Channel (ADR 0078, 0080): on email the subject, body and From name with the Broadcast's From
// address, on Telegram the text, image, buttons, link preview and unsubscribe button, on SMS the
// text and whether its links are tracked.
func contentOf(b *ent.Broadcast) (outboundmessages.Content, error) {
	v, err := firstVariant(b)
	if err != nil {
		return nil, err
	}
	return variantContent(b, v)
}

// contentsOf is the content of each Variant of b, in their order.
func contentsOf(b *ent.Broadcast) ([]outboundmessages.Content, error) {
	variants, err := variantsOf(b)
	if err != nil {
		return nil, err
	}
	contents := make([]outboundmessages.Content, len(variants))
	for i, v := range variants {
		if contents[i], err = variantContent(b, v); err != nil {
			return nil, err
		}
	}
	return contents, nil
}

// variantContent is contentOf for a caller that read the Variant v of b by itself.
func variantContent(b *ent.Broadcast, v *ent.BroadcastVariant) (outboundmessages.Content, error) {
	switch b.Channel {
	case channels.Email:
		return emailContent(b, v), nil
	case channels.Telegram:
		return outboundmessages.TelegramContent{
			Text:              lo.FromPtr(v.Text),
			ImageURL:          lo.FromPtr(v.ImageURL),
			Buttons:           v.Buttons,
			NoLinkPreview:     !v.LinkPreview,
			UnsubscribeButton: lo.FromPtr(v.UnsubscribeButton),
		}, nil
	case channels.SMS:
		return outboundmessages.SMSContent{Text: lo.FromPtr(v.Text), NoLinkTracking: !v.LinkTracking}, nil
	case channels.WhatsApp:
		// An unset content names no template, which Schedule refuses.
		return outboundmessages.WhatsAppContent(lo.FromPtr(v.WhatsappContent)), nil
	}
	return nil, fmt.Errorf("broadcast %d is on channel %q, which has no content", b.ID, b.Channel)
}

// emailContent is the content of the Variant v of the email Broadcast b.
func emailContent(b *ent.Broadcast, v *ent.BroadcastVariant) outboundmessages.EmailContent {
	return outboundmessages.EmailContent{
		Subject:   lo.FromPtr(v.Subject),
		Body:      lo.FromPtr(v.Body),
		FromEmail: lo.FromPtr(b.FromEmail),
		FromName:  lo.FromPtr(v.FromName),
	}
}

// broadcastTest is the Test send of Broadcast b: its content, with the feed items of an issue, through the Integration a real send of
// it would use.
func broadcastTest(b *ent.Broadcast) (outboundmessages.BroadcastTest, error) {
	c, err := contentOf(b)
	if err != nil {
		return outboundmessages.BroadcastTest{}, err
	}
	return outboundmessages.BroadcastTest{Content: c, Variables: digestVariables(b), IntegrationID: b.IntegrationID}, nil
}

// recipientRequest is the Request for one recipient's message of Broadcast b, with its Variant v, on
// its Channel. Its
// Destination is the Contact's on that Channel: on email the address, which a Contact with none is
// Skipped for; a Channel of Bindings reads them when the message is sent. The recipient's wait so
// far (since its first Deferral, and the cause of its latest) is the Request's, which its message
// keeps once decided (ADR 0178).
func recipientRequest(b *ent.Broadcast, v *ent.BroadcastVariant, rec *ent.BroadcastRecipient, c *ent.Contact) (outboundmessages.Request, error) {
	msg, err := variantContent(b, v)
	if err != nil {
		return outboundmessages.Request{}, err
	}
	return outboundmessages.Request{
		Variables:     digestVariables(b),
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

// digestVariables are the merge tags of the feed items an issue of a series carries (ADR 0135), none
// for any other Broadcast.
func digestVariables(b *ent.Broadcast) map[string]any {
	if b.Digest == nil {
		return nil
	}
	return feedlist.Bindings(b.Channel, *b.Digest)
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
