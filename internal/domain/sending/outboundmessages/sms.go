package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/liquid"
	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
	"github.com/getsphericon/sphericon/libs/sms"
)

// SMSContent is SMS's Message content (ADR 0078): one plain text with Liquid merge tags, no media,
// nothing appended. Its links go out as short tracked links (ADR 0083) unless NoLinkTracking.
type SMSContent struct {
	Text string
	// NoLinkTracking keeps the links as written. Negated so that the zero value is the default.
	NoLinkTracking bool
}

// Channel is SMS.
func (SMSContent) Channel() channels.Channel { return channels.SMS }

// PhoneSenders builds the sender an SMS or a WhatsApp Integration is, for the Integration a Send
// route resolved. *messaging.Resolver satisfies it.
type PhoneSenders interface {
	SMSSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.SMSSender, error)
	WhatsAppSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.WhatsAppSender, error)
}

// smsChannel is SMS's part of the Outbound send: the renderer of the text and the adapter over the
// Integration's account. The Contact's phone, in E.164, is its Destination.
type smsChannel struct{ m *Module }

func (smsChannel) adapter(ctx context.Context, s *ent.Scoped, routes *Routing, integ *ent.Integration) (Adapter, error) {
	if routes.phones == nil {
		return nil, messaging.ErrNoProvider
	}
	sender, err := routes.phones.SMSSender(ctx, s, integ)
	if err != nil {
		return nil, err
	}
	return smsAdapter{sender: sender, statusCallback: routes.integrations.HookURL(integ)}, nil
}

// targets is the Contact's phone: one number, which the Request carries as its Destination.
func (smsChannel) targets(_ context.Context, _ *ent.Scoped, _ Request, _ Route, dest string) ([]target, error) {
	return destinationTarget(dest), nil
}

// unreachable suppresses a number the provider reports reaches no handset, like a hard bounce: no
// send on the Channel goes to it again, and the message is Skipped as suppressed.
func (c smsChannel) unreachable(ctx context.Context, s *ent.Scoped, pub events.Publisher, call *send, to target, messageID int64) (skipreason.Reason, error) {
	// This transaction may write a destination-only Suppression if the Contact is already gone.
	if err := c.m.bus.LockIn(ctx, s, suppressions.DestinationLockKey(s, channels.SMS, to.dest)); err != nil {
		return "", err
	}
	contactID, err := contactlock.New().Referenced(ctx, s, call.req.contactID())
	if err != nil {
		return "", err
	}
	err = pub.Publish(ctx, &sendingevents.SmsDestinationUnreachable{WorkspaceID: s.WorkspaceID(), Phone: to.dest, ContactID: contactID, DedupID: fmt.Sprintf("sms-send:%d/unreachable", messageID)})
	return skipreason.Suppressed, err
}

// optedOut reports the provider's semantic verdict without attributing a prior stop to this send.
func (smsChannel) optedOut(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ int64, stop stopObservation) error {
	return pub.Publish(ctx, &sendingevents.SmsStopObserved{WorkspaceID: s.WorkspaceID(), Phone: stop.to.dest, Via: events.UnsubscribedByRefusedSend, DedupID: fmt.Sprintf("sms-send:%d/opted-out", stop.msg.ID), ObservedAt: stop.at})
}

// smsMessage is a rendered text, as the provider takes it.
type smsMessage struct {
	body           string
	hasUnsubscribe bool
}

func (r Route) needsSMSUnsubscribe() bool {
	adapter, ok := r.Sender.(smsAdapter)
	if !ok {
		return false
	}
	policy, ok := adapter.sender.(interface{ RequiresUnsubscribeLink() bool })
	return ok && policy.RequiresUnsubscribeLink()
}

// ErrSMSUnsubscribeRequired refuses marketing SMS when the sender does not receive replies
// and the text lacks an unsubscribe link.
var ErrSMSUnsubscribeRequired = validation.Refuse("outbound: SMS unsubscribe link required", i18n.ErrorsSmsUnsubscribeRequired).
	Args(map[string]any{"Tag": liquid.MergeTag(emailrender.UnsubscribeURLTag)})

// CheckSMSUnsubscribe checks content when arming a marketing send on its effective route.
func (m *Module) CheckSMSUnsubscribe(ctx context.Context, s *ent.Scoped, integrationID *int64, text string) error {
	route, err := m.Route(ctx, s, channels.SMS, integrationID)
	if err != nil {
		return err
	}
	if route.needsSMSUnsubscribe() && !liquid.HasOutput(text, emailrender.UnsubscribeURLTag) {
		return ErrSMSUnsubscribeRequired
	}
	return nil
}

func smsContentOf(content Content) (SMSContent, error) {
	c, ok := content.(SMSContent)
	if !ok {
		return SMSContent{}, fmt.Errorf("outbound: %T is no SMS content", content)
	}
	return c, nil
}

// tracks is the request's Track, unless the content keeps its links as written.
func (smsChannel) tracks(req Request) bool {
	content, ok := req.Content.(SMSContent)
	return ok && req.Track && !content.NoLinkTracking
}

// render renders the text for one recipient: Liquid with the Contact's and the Enrollment's merge
// tags, and `unsubscribe_url` when the text uses it. Then every link but the unsubscribe link
// becomes a short tracked link of the message (ADR 0083), unless the content keeps its links; a Test
// send (messageID 0) gets the Workspace's message-less short links, so it shows the same form. A
// text that does not render, or renders to nothing, is the message's own failure, the same on every
// attempt.
func (c smsChannel) render(ctx context.Context, s *ent.Scoped, in rendering, tracked bool) (any, error) {
	req, messageID := in.req, in.messageID
	content, err := smsContentOf(req.Content)
	if err != nil {
		return nil, err
	}
	vars := Bindings(req.Contact, req.Variables)
	tr, err := c.m.linkTracker(ctx, s, in, content.Text, tracked)
	if err != nil {
		return nil, err
	}
	if err := bindUnsubscribeURL(in, tr, content.Text, vars); err != nil {
		return nil, err
	}
	body, err := liquid.Render(content.Text, vars)
	if err != nil {
		return nil, contentError{err}
	}
	if body == "" {
		return nil, contentError{messagefailure.Cause(messagefailure.ContentEmpty)}
	}
	unsub, _ := vars[emailrender.UnsubscribeURLTag].(string)
	if tracked {
		links := shortLinksOn(s, tr, messageID, unsub)
		if body, err = messagelinks.Rewrite(body, func(url string) (string, error) { return links.short(ctx, url) }); err != nil {
			return nil, err
		}
	}
	return smsMessage{body: body, hasUnsubscribe: unsub != "" && slices.Contains(messagelinks.Links(body), unsub)}, nil
}

// smsAtHandOver rechecks the effective route after taking the source's fence, then
// reserves capacity on that route.
func (call *send) smsAtHandOver(ctx context.Context, s *ent.Scoped, msg smsMessage) (handOverResult, error) {
	route, err := call.m.route(ctx, s, channels.SMS, call.req.IntegrationID, true)
	if err != nil {
		return handOverResult{}, err
	}
	if route.Held() {
		return handOverResult{stopped: &Result{Outcome: Held, Hold: route.Hold}}, nil
	}
	if !call.req.source().IsZero() && route.needsSMSUnsubscribe() && !msg.hasUnsubscribe {
		return handOverResult{stopped: &Result{Outcome: Failed, Failure: messagefailure.SMSUnsubscribeRequired}}, nil
	}
	reserved, err := call.m.reserve(ctx, s, call.req, route, call.ws)
	if err != nil {
		return handOverResult{}, err
	}
	if reserved.Wait > 0 {
		return handOverResult{stopped: &Result{Outcome: Deferral, Cause: reserved.Cause, Wait: reserved.Wait}}, nil
	}
	return handOverResult{route: route, spent: reserved.Spent}, nil
}

// smsAdapter is SMS's provider adapter over the account of the routed Integration. statusCallback is
// the Integration's Ingest hook, named with every message.
type smsAdapter struct {
	sender         messaging.SMSSender
	statusCallback string
}

// DeliversOutside: an account's texts reach the carriers.
func (smsAdapter) DeliversOutside() bool { return true }

func (smsAdapter) prepare(_ context.Context, _ *ent.Scoped, content Content) (sendAs, holdreason.Reason, error) {
	if _, err := smsContentOf(content); err != nil {
		return sendAs{}, "", err
	}
	return sendAs{}, "", nil
}

// send hands the text to the provider for the number. The receipt carries the provider's id of the
// message, which a delivery report names it by. A Test send asks for no delivery
// report: there is no message for it to land on.
func (a smsAdapter) send(ctx context.Context, _ sendAs, msg any, to target, origin messaging.Origin) (messaging.Receipt, error) {
	m, ok := msg.(smsMessage)
	if !ok {
		return messaging.Receipt{}, fmt.Errorf("outbound: %T is no SMS message", msg)
	}
	callback := a.statusCallback
	if origin.Surface == messagesurface.Test {
		callback = ""
	}
	sent, err := a.sender.Send(ctx, messaging.SMSMessage{To: to.dest, Body: m.body, StatusCallback: callback})
	if err != nil {
		return messaging.Receipt{}, err
	}
	return messaging.Receipt{MessageID: sent.ID}, nil
}

// classify takes the course a refusal of the provider calls for, by whom the provider's adapter
// says it concerns (ADR 0079): the account holds the Integration (holdreason.ProviderRefused), a rate signal
// defers the send, a number that opted out at the provider is the person's stop (optedOutError, the
// send records it and Skips the message), a number that reaches no handset is suppressed, and a refusal of the number or one
// that tells nothing fails this message alone (ReasonMessageRefused), with the provider's words and
// code. A failure of the provider itself or of the network is left as it came: a retryable error.
func (smsAdapter) classify(err error) error {
	if messaging.AccountRefused(err) {
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	}
	e, ok := errors.AsType[*messaging.SMSError](err)
	if !ok {
		return err
	}
	switch e.Refusal {
	case smsrefusal.Account:
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	case smsrefusal.Rate:
		return deferError{wait: DeferralBackoff, err: err}
	case smsrefusal.OptedOut:
		return optedOutError{err}
	case smsrefusal.DeadNumber:
		return unreachableError{err}
	case smsrefusal.Content:
		return smsContentRefusalError{e}
	case smsrefusal.Destination, smsrefusal.Ambiguous:
		return chatRefusedError{description: ReasonMessageRefused + ": " + e.Reason()}
	default:
		return err
	}
}

// smsContentRefusalError is a definite provider verdict and fails the text without changing its Destination.
type smsContentRefusalError struct{ provider *messaging.SMSError }

func (e smsContentRefusalError) Error() string {
	return ReasonMessageRefused + ": " + e.provider.Reason()
}

func (m *Module) recordContentRefusal(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, refusal smsContentRefusalError) (Result, error) {
	failure := refusal.Error()
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		if err := moveOrStale(ctx, ts, msg, deliverystate.Failed, func(u *ent.OutboundMessageScopedUpdate) {
			u.SetFailure(failure)
		}); err != nil {
			return err
		}
		if err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := ts.OutboundMessage().Update().
				Where(outboundmessage.ID(msg.ID), outboundmessage.ContentRefusedAtIsNil()).
				SetContentRefusedAt(m.now()).Save(ctx)
			return n == 1, err
		}); err != nil {
			return err
		}
		if err := m.publishOutcome(ctx, ts, msg.ID, systemevent.MessageFailed, outcomeProviderRefused, ""); err != nil {
			return err
		}
		if msg.BroadcastID != nil {
			return pub.Publish(ctx, &sendingevents.SmsBroadcastContentChanged{WorkspaceID: s.WorkspaceID(), BroadcastID: *msg.BroadcastID, ObservedAt: m.now()})
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Failed, Failure: failure, MessageID: msg.ID}, nil
}

// sendSMSTest is the Test send of an SMS Broadcast's content to the number raw, which the author
// typed: a number with its country code, else ErrTestPhoneInvalid. It goes through the Send route
// of the Integration the Broadcast names (nil: the SMS default) after the Workspace freeze, either
// holding it as ErrHeld, and skips Send-eligibility: the author names the number. It is rendered
// with sample merge data and no unsubscribe link, takes no Provider limit or Send cap, records no
// Outbound message and no sms.sent, and asks for no delivery report, which would find no message to
// land on. The text goes through the route's adapter, whose refusal is read as it came, never
// classified: a refusal of a Test send holds nothing, defers nothing and suppresses no number (a typed
// number that reaches no handset stays as it is), it is the author's ErrTestRefused with the
// provider's words. A text that does not render is emailrender.ErrInvalidContent.
func (m *Module) sendSMSTest(ctx context.Context, s *ent.Scoped, content SMSContent, raw string, integrationID *int64) error {
	to, err := phone.Normalize(raw, "")
	if err != nil {
		return ErrTestPhoneInvalid
	}
	ws, err := workspace(ctx, s)
	if err != nil {
		return err
	}
	g, err := m.gate(ctx, s, ws, content, integrationID)
	if err != nil {
		return err
	}
	if g.hold != "" {
		return ErrHeld.With(HoldDetail(g.hold))
	}
	// Rendered as a Transactional message is: no unsubscribe link, since a Test send has no Sending source.
	rendered, err := smsChannel{m}.render(ctx, s, rendering{req: Request{Content: content, Variables: testVariables(testSampleEmail), Ref: TransactionalRef{}}, dest: to, ws: ws}, !content.NoLinkTracking)
	if err != nil {
		if isContentError(err) {
			return emailrender.InvalidContent("", validation.TextOf(err))
		}
		return err
	}
	if _, err := g.route.Sender.send(ctx, g.as, rendered, target{dest: to}, messaging.Origin{Surface: messagesurface.Test}); err != nil {
		if refused, ok := errors.AsType[*messaging.SMSError](err); ok {
			return ErrTestRefused.With(i18n.Raw(refused.Reason()))
		}
		if errors.Is(err, messaging.ErrAmbiguous) {
			return ErrTestRefused.With(validation.TextOf(err))
		}
		if messaging.AccountRefused(err) ||
			errors.Is(err, messaging.ErrNoProvider) || deferralBackoff(err) > 0 {
			return fmt.Errorf("%w: %w", ErrTestRefused.With(testNotTaken), err)
		}
		return fmt.Errorf("outbound: sms test send: %w", err)
	}
	return nil
}

// SMSPreview is an SMS's text rendered for a sample Contact, with the parts it is sent in.
type SMSPreview struct {
	Text  string
	Parts int
}

// sampleUnsubscribeURL stands for the source-scoped unsubscribe link of a real send, which is minted
// per recipient and so cannot be shown before one exists.
const sampleUnsubscribeURL = "https://example.com/e/u/sample"

// previewVariables are the sample merge data of an editor's Preview: a Test send's, and the
// unsubscribe link of a real send as a placeholder.
func previewVariables() map[string]any {
	vars := testVariables(testSampleEmail)
	vars[emailrender.UnsubscribeURLTag] = sampleUnsubscribeURL
	return vars
}

// PreviewSMS renders content for the sample Contact of a Test send, as a send renders it, for the
// editor's Preview (ADR 0210): the text with its merge tags, filters and conditions evaluated and
// its links as written, and the parts it takes, the links counted as short links when tracked. It
// stores and sends nothing. A text that does not render is emailrender.ErrInvalidContent on `text`.
func (m *Module) PreviewSMS(ctx context.Context, s *ent.Scoped, content SMSContent) (SMSPreview, error) {
	text, err := liquid.Render(content.Text, previewVariables())
	if err != nil {
		return SMSPreview{}, emailrender.InvalidContent("text", validation.TextOf(err))
	}
	linkLength := 0
	if !content.NoLinkTracking {
		if linkLength, err = m.ShortLinkLength(ctx, s); err != nil {
			return SMSPreview{}, err
		}
	}
	return SMSPreview{Text: text, Parts: sms.MeasureLinked(text, linkLength).Parts}, nil
}
