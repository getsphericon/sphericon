package outboundmessages

import (
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The Request constructors are the only code that derives a Ref (and with it the Kind and the mode
// of Send-eligibility) and an idempotency key. The key formats are stored on every Outbound message, so they
// must not change while a send recorded under one may still be retried.

func broadcastRecipientKey(recipientID int64) string {
	return fmt.Sprintf("broadcast:%d", recipientID)
}

// BroadcastContent is the Message content of a Broadcast, in the shape of its Channel (ADR 0078,
// 0080): on email its subject, body and From, on Telegram its text, image, buttons, link preview and
// unsubscribe button, on SMS its text and whether its links are tracked.
func BroadcastContent(b *ent.Broadcast) (Content, error) {
	switch b.Channel {
	case channels.Email:
		return EmailContent{
			Subject:   lo.FromPtr(b.Subject),
			Body:      lo.FromPtr(b.Body),
			FromEmail: lo.FromPtr(b.FromEmail),
			FromName:  lo.FromPtr(b.FromName),
		}, nil
	case channels.Telegram:
		return TelegramContent{
			Text:              lo.FromPtr(b.Text),
			ImageURL:          lo.FromPtr(b.ImageURL),
			Buttons:           b.Buttons,
			NoLinkPreview:     !b.LinkPreview,
			UnsubscribeButton: lo.FromPtr(b.UnsubscribeButton),
		}, nil
	case channels.SMS:
		return SMSContent{Text: lo.FromPtr(b.Text), NoLinkTracking: !b.LinkTracking}, nil
	}
	return nil, fmt.Errorf("outbound: broadcast %d is on channel %q, which has no content", b.ID, b.Channel)
}

// BroadcastRecipient is the Request for one Broadcast recipient's message on the Broadcast's
// Channel. Its Destination is the Contact's on that Channel: on email the address, which a Contact
// with none is Skipped for; a Channel of Bindings reads them when the message is sent. The
// recipient's wait so far (since its first Deferral, and the cause of its latest) is the Request's,
// which its message keeps once decided (ADR 0178).
func BroadcastRecipient(b *ent.Broadcast, rec *ent.BroadcastRecipient, c *ent.Contact) (Request, error) {
	content, err := BroadcastContent(b)
	if err != nil {
		return Request{}, err
	}
	return Request{
		Key:           broadcastRecipientKey(rec.ID),
		Destination:   contactDestination(content.Channel(), c),
		Contact:       c,
		Content:       content,
		Track:         true,
		Ref:           BroadcastRef{BroadcastID: b.ID, RecipientID: rec.ID, TopicID: eligibility.BroadcastTopic(b.Channel, lo.FromPtr(b.TopicID))},
		IntegrationID: b.IntegrationID,
		Waited:        recipientWaited(rec),
	}, nil
}

// recipientWaited is how a Broadcast recipient has waited so far: since its first Deferral, for
// the cause of its latest.
func recipientWaited(rec *ent.BroadcastRecipient) Waited {
	return Waited{Since: lo.FromPtr(rec.DeferredSince), Cause: lo.FromPtr(rec.DeferralCause)}
}

// Waited is how a send has waited at its place before this attempt (ADR 0178): since when, the
// moment of its first Deferral there, and why, the cause of its latest. The zero value is a send
// that has not waited. The Outbound message keeps it once decided.
type Waited struct {
	Since time.Time
	Cause deferralcause.Cause
}

// stamp writes the wait onto a new claim: none for a send that has not waited.
func (w Waited) stamp(c *ent.OutboundMessageScopedCreate) {
	if w.Since.IsZero() {
		return
	}
	c.SetDeferredSince(w.Since).SetDeferralCause(w.Cause)
}

// restamp writes the wait onto a claim an attempt takes over: the Request's, which may have waited
// since the claim was made.
func (w Waited) restamp(u *ent.OutboundMessageScopedUpdate) {
	if w.Since.IsZero() {
		u.ClearDeferredSince().ClearDeferralCause()
		return
	}
	u.SetDeferredSince(w.Since).SetDeferralCause(w.Cause)
}

// AutomationStep is the Request for the send Step stepID of the version an Automation run stands
// on: its content, on the content's Channel, through the Integration the step names (nil: that
// Channel's default, ADR 0081). The Destination is the Contact's on that Channel; a Contact with
// none is Skipped with skipreason.NoDestination, recorded for the step like any other skip. Each
// Automation is its own unsubscribe Sending source; the unsubscribe click exits the enrollment (ADR
// 0001); under the Automation's Topic when it has one and the message is an email, which is then the
// message's Sending source (ADR 0276). The message binds the Event the run began on as `event` (#752), and what the run kept by
// the names of its Steps: the Events its Wait for event Steps arrived on as `awaited` (ADR 0136) and
// the responses of its HTTP steps as `http` (ADR 0161). Its key names the run
// and the Step id, which every version keeps, so a Step inserted above it never changes the key
// (ADR 0122). waited is how the send has waited at the Step so far (the zero Waited: not at all),
// which its message keeps.
func AutomationStep(a *ent.Automation, run *ent.AutomationRun, version int, kept Kept, stepID automationstep.ID, integrationID *int64, c *ent.Contact, content Content, waited Waited) Request {
	// Only an email is sent under a Topic: an SMS stays Channel-wide (ADR 0179) and a Telegram opt-out
	// takes no Topic (ADR 0276).
	var topicID int64
	switch content.Channel() {
	case channels.Email:
		topicID = lo.FromPtr(a.TopicID)
	case channels.SMS, channels.Telegram:
	}
	return Request{
		Key:         fmt.Sprintf("automation:%d:%s", run.ID, stepID),
		Destination: contactDestination(content.Channel(), c),
		Contact:     c,
		Content:     content,
		Track:       true,
		Ref: AutomationRef{
			AutomationID: a.ID, TopicID: topicID, RunID: run.ID,
			Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: run.VersionID, StepID: stepID}, Version: version},
		},
		IntegrationID: integrationID,
		Variables:     EnrollmentVariables(run, kept),
		Waited:        waited,
	}
}

// contactDestination is the Contact's Destination on the Channel, "" when it has none: on email its
// address, on SMS its phone (stored in E.164, ADR 0075).
func contactDestination(ch channels.Channel, c *ent.Contact) string {
	switch ch {
	case channels.Email:
		return lo.FromPtr(c.Email).String()
	case channels.SMS:
		return lo.FromPtr(c.Phone)
	case channels.Telegram:
		// A Telegram Destination is a Binding's user id, which the Contact's row does not hold.
	}
	return ""
}

// TransactionalMessage is what a Transactional send is made of. A send of an operation (the row of
// the client's Idempotency-Key, ADR 0245) is that operation's one message, found again by a retry;
// one without is its own every time.
type TransactionalMessage struct {
	// OperationID is the id of the Idempotency-Key row the request runs under, zero for a request
	// without a key. The message is keyed by it, never by a value of the client's (ADR 0215).
	OperationID int64
	Destination string
	ContactID   int64
	TemplateID  int64
	// Content is the Template's current content.
	Content   EmailContent
	Variables map[string]any
	// Track opts the send into open and click tracking; it stays Transactional (ADR 0053).
	Track bool
}

// Transactional is the Request for a Transactional message (no unsubscribe Sending source).
func Transactional(m TransactionalMessage) Request {
	key := "transactional:auto:" + ulid.Make().String()
	if m.OperationID != 0 {
		key = fmt.Sprintf("transactional:%d", m.OperationID)
	}
	return Request{
		Key:         key,
		Destination: m.Destination,
		ContactID:   m.ContactID,
		Content:     m.Content,
		Variables:   m.Variables,
		Track:       m.Track,
		Ref:         TransactionalRef{TemplateID: m.TemplateID},
	}
}

// destination is raw in the form a Destination is kept in: an address in its Email case, any other
// Destination (a phone number) trimmed and lower-cased.
func destination(raw string) string {
	if address, err := emailaddress.Parse(raw); err == nil {
		return address.String()
	}
	return strings.ToLower(strings.TrimSpace(raw))
}
