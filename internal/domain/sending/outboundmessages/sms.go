package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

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
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/smsrender"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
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

// SMSSenders builds the sender an SMS Integration is, for the Integration a Send route resolved.
// *messaging.Resolver satisfies it.
type SMSSenders interface {
	SMSSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.SMSSender, error)
}

// smsChannel is SMS's part of the Outbound send: the renderer of the text and the adapter over the
// Integration's account. The Contact's phone, in E.164, is its Destination.
type smsChannel struct{ m *Module }

func (c smsChannel) adapter(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (Adapter, error) {
	if c.m.sms == nil || integ == nil {
		return nil, messaging.ErrNoProvider
	}
	sender, err := c.m.sms.SMSSender(ctx, s, integ)
	if err != nil {
		return nil, err
	}
	return smsAdapter{sender: sender, statusCallback: c.m.integrations.HookURL(integ)}, nil
}

// targets is the Contact's phone: one number, which the Request carries as its Destination.
func (smsChannel) targets(_ context.Context, _ *ent.Scoped, _ Request, _ Route, dest string) ([]target, error) {
	return destinationTarget(dest), nil
}

// unreachable suppresses a number the provider reports reaches no handset, like a hard bounce: no
// send on the Channel goes to it again, and the message is Skipped as suppressed.
func (c smsChannel) unreachable(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ *ent.Integration, req Request, to target, messageID int64) (skipreason.Reason, error) {
	// This transaction may write a destination-only Suppression if the Contact is already gone.
	if err := c.m.bus.LockIn(ctx, s, suppressions.DestinationLockKey(s, channels.SMS, to.dest)); err != nil {
		return "", err
	}
	contactID, err := contactlock.New().Referenced(ctx, s, req.contactID())
	if err != nil {
		return "", err
	}
	err = pub.Publish(ctx, &sendingevents.SmsDestinationUnreachable{WorkspaceID: s.WorkspaceID(), Phone: to.dest, ContactID: contactID, DedupID: fmt.Sprintf("sms-send:%d/unreachable", messageID)})
	return skipreason.Suppressed, err
}

// optedOut reports the provider's semantic verdict without attributing a prior stop to this send.
func (smsChannel) optedOut(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ *ent.Integration, msg *ent.OutboundMessage, to target, at time.Time) error {
	return pub.Publish(ctx, &sendingevents.SmsStopObserved{WorkspaceID: s.WorkspaceID(), Phone: to.dest, Via: events.UnsubscribedByRefusedSend, DedupID: fmt.Sprintf("sms-send:%d/opted-out", msg.ID), ObservedAt: at})
}

// smsMessage is a rendered text, as the provider takes it.
type smsMessage struct {
	body             string
	hasUnsubscribe   bool
	latestDeliveryAt *time.Time
}

// ErrSMSUnsubscribeRequired refuses marketing SMS when the translator does not receive replies
// and the text lacks an unsubscribe link.
var ErrSMSUnsubscribeRequired = validation.Refuse("outbound: SMS unsubscribe link required", i18n.ErrorsSmsUnsubscribeRequired).
	Args(map[string]any{"Tag": "{{ " + emailrender.UnsubscribeURLTag + " }}"})

// CheckSMSUnsubscribe checks content when arming a marketing send on its effective route.
func (m *Module) CheckSMSUnsubscribe(ctx context.Context, s *ent.Scoped, integrationID *int64, text string) error {
	route, err := m.Route(ctx, s, channels.SMS, integrationID)
	if err != nil {
		return err
	}
	if route.sms.NeedsUnsubscribe && !hasSMSUnsubscribeTag(text) {
		return ErrSMSUnsubscribeRequired
	}
	return nil
}

func hasSMSUnsubscribeTag(text string) bool {
	var closing string
	for _, span := range liquid.Spans(text) {
		tag := text[span[0]:span[1]]
		expression := strings.TrimSpace(strings.Trim(strings.TrimSpace(tag[2:len(tag)-2]), "-"))
		if strings.HasPrefix(tag, "{%") {
			switch {
			case closing != "" && expression == closing:
				closing = ""
			case closing == "" && (expression == "raw" || expression == "comment"):
				closing = "end" + expression
			}
			continue
		}
		if closing == "" && expression == emailrender.UnsubscribeURLTag {
			return true
		}
	}
	return false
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
func (c smsChannel) render(ctx context.Context, s *ent.Scoped, req Request, messageID int64, dest string, ws *ent.Workspace, tracked bool) (any, error) {
	content, ok := req.Content.(SMSContent)
	if !ok {
		return nil, fmt.Errorf("outbound: %T is no SMS content", req.Content)
	}
	vars := Bindings(req.Contact, req.Variables)
	if err := c.m.bindUnsubscribeURL(ctx, s, req, messageID, dest, ws, content.Text, vars); err != nil {
		return nil, err
	}
	body, err := smsrender.Render(content.Text, vars)
	if err != nil {
		return nil, contentError{err}
	}
	if body == "" {
		return nil, contentError{errors.New(reasonContentEmpty)}
	}
	unsub, _ := vars[emailrender.UnsubscribeURLTag].(string)
	if !tracked {
		return smsMessage{body: body, hasUnsubscribe: unsub != "" && slices.Contains(smsrender.Links(body), unsub)}, nil
	}
	links, err := c.m.smsShortLinks(ctx, s, messageID, unsub)
	if err != nil {
		return nil, err
	}
	if body, err = smsrender.RewriteLinks(body, func(url string) (string, error) { return links.short(ctx, url) }); err != nil {
		return nil, err
	}
	return smsMessage{body: body, hasUnsubscribe: unsub != "" && slices.Contains(smsrender.Links(body), unsub)}, nil
}

// smsAtHandOver rechecks the effective route after taking the source's fence, then
// reserves capacity and reads the window against the clock after any bucket contention.
func (m *Module) smsAtHandOver(ctx context.Context, s *ent.Scoped, req Request, ws *ent.Workspace, g *gateResult, eligible []target, sms *smsMessage) (*Result, error) {
	route, err := m.route(ctx, s, channels.SMS, req.IntegrationID, true)
	if err != nil {
		return nil, err
	}
	if route.Held() {
		return &Result{Outcome: Held, Hold: route.Hold}, nil
	}
	g.route = route
	if !req.source().IsZero() && route.sms.NeedsUnsubscribe && !sms.hasUnsubscribe {
		return &Result{Outcome: Failed, Failure: validation.Message(ErrSMSUnsubscribeRequired)}, nil
	}
	short, err := m.reserve(ctx, s, req, route, ws)
	if err != nil {
		return nil, err
	}
	if short.Wait > 0 {
		return &Result{Outcome: Deferral, Cause: short.Cause, Wait: short.Wait}, nil
	}
	if !route.sms.DeliveryDeadline {
		return nil, nil
	}
	judged, err := m.judgeWindow(ctx, s, req, eligible, m.now())
	switch {
	case err != nil:
		return nil, err
	case judged.NoLocalTime:
		return &Result{Outcome: Skipped, SkippedReason: skipreason.NoLocalTime}, nil
	case !judged.Open:
		return &Result{Outcome: Deferral, Cause: deferralcause.SendingWindow, Until: judged.Opens}, nil
	}
	sms.latestDeliveryAt = judged.Closes
	return nil, nil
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
	if _, ok := content.(SMSContent); !ok {
		return sendAs{}, "", fmt.Errorf("outbound: %T is no SMS content", content)
	}
	return sendAs{}, "", nil
}

// send hands the text to the provider for the number. The receipt carries the provider's id of the
// message (Twilio's SID), which a delivery report names it by. A Test send asks for no delivery
// report: there is no message for it to land on.
func (a smsAdapter) send(ctx context.Context, _ sendAs, msg any, to target, origin messaging.Origin) (messaging.Receipt, error) {
	m, ok := msg.(smsMessage)
	if !ok {
		return messaging.Receipt{}, fmt.Errorf("outbound: %T is no SMS message", msg)
	}
	callback := a.statusCallback
	if origin.Surface == messaging.SurfaceTest {
		callback = ""
	}
	sent, err := a.sender.Send(ctx, messaging.SMSMessage{To: to.dest, Body: m.body, StatusCallback: callback, OutboundMessageID: origin.OutboundMessageID, LatestDeliveryAt: m.latestDeliveryAt})
	if err != nil {
		return messaging.Receipt{}, err
	}
	return messaging.Receipt{MessageID: sent.ID}, nil
}

// classify is classifySMS.
func (smsAdapter) classify(err error) error { return classifySMS(err) }

// classifySMS takes the course a refusal of the provider calls for, by whom the provider's adapter
// says it concerns (ADR 0079): the account holds the Integration (holdreason.ProviderRefused), a rate signal
// defers the send, a number that opted out at the provider is the person's stop (optedOutError, the
// send records it and Skips the message), a number that reaches no handset is suppressed, and a refusal of the number or one
// that tells nothing fails this message alone (ReasonMessageRefused), with the provider's words and
// code. A failure of the provider itself or of the network is left as it came: a retryable error.
func classifySMS(err error) error {
	if errors.Is(err, messaging.ErrSMSUnavailable) {
		return chatRefusedError{description: ReasonMessageRefused + ": " + err.Error()}
	}
	e, ok := errors.AsType[*messaging.SMSError](err)
	if !ok {
		return err
	}
	switch e.Refusal {
	case messaging.SMSRefusalAccount:
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	case messaging.SMSRefusalRate:
		return deferError{wait: DeferralBackoff, err: err}
	case messaging.SMSRefusalOptedOut:
		return optedOutError{err}
	case messaging.SMSRefusalDeadNumber:
		return unreachableError{err}
	case messaging.SMSRefusalContent:
		return smsContentRefusalError{e}
	case messaging.SMSRefusalDestination, messaging.SMSRefusalAmbiguous:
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
		if err := moveOrStale(ctx, ts, msg, outboundmessage.DeliveryStateFailed, func(u *ent.OutboundMessageScopedUpdate) {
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

// publishSent publishes sms.sent, with the Broadcast or Automation the message came from.
func (smsAdapter) publishSent(ctx context.Context, pub events.Publisher, f sentFact) error {
	e := &sendingevents.SmsSent{
		WorkspaceID:       f.workspaceID,
		ContactID:         f.contactID,
		Destination:       f.dest,
		Email:             f.req.contactEmail(),
		IntegrationID:     f.integrationID,
		BroadcastID:       f.req.broadcastID(),
		AutomationID:      f.req.automationID(),
		OutboundMessageID: f.messageID,
		Surface:           string(f.req.Kind()),
		SendingSource:     f.req.source().Kind(),
		DedupID:           fmt.Sprintf("%s:%d", systemevent.SmsSent, f.messageID),
	}
	return pub.Publish(ctx, e)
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
func (m *Module) sendSMSTest(ctx context.Context, s *ent.Scoped, content SMSContent, raw string, integrationID *int64) (Result, error) {
	to, err := phone.Normalize(raw, "")
	if err != nil {
		return Result{}, ErrTestPhoneInvalid
	}
	ws, err := m.workspace(ctx, s)
	if err != nil {
		return Result{}, err
	}
	g, err := m.gate(ctx, s, ws, content, integrationID)
	if err != nil {
		return Result{}, err
	}
	if g.hold != "" {
		return Result{}, ErrHeld.With(HoldDetail(g.hold))
	}
	// Rendered as a Transactional message is: no unsubscribe link, since a Test send has no Sending source.
	rendered, err := smsChannel{m}.render(ctx, s, Request{Content: content, Variables: testVariables(testSampleEmail), Ref: TransactionalRef{}}, 0, to, ws, !content.NoLinkTracking)
	if err != nil {
		if isContentError(err) {
			return Result{}, emailrender.InvalidContent("", err.Error())
		}
		return Result{}, err
	}
	if _, err := g.route.Sender.send(ctx, g.as, rendered, target{dest: to}, messaging.Origin{Surface: messaging.SurfaceTest}); err != nil {
		if refused, ok := errors.AsType[*messaging.SMSError](err); ok {
			return Result{}, ErrTestRefused.With(refused.Reason())
		}
		if errors.Is(err, messaging.ErrSMSUnavailable) || errors.Is(err, messaging.ErrAmbiguous) {
			return Result{}, ErrTestRefused.With(err.Error())
		}
		return Result{}, fmt.Errorf("outbound: sms test send: %w", err)
	}
	return Result{Outcome: Sent}, nil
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
	text, err := smsrender.Render(content.Text, previewVariables())
	if err != nil {
		return SMSPreview{}, emailrender.InvalidContent("text", err.Error())
	}
	linkLength := 0
	if !content.NoLinkTracking {
		if linkLength, err = m.ShortLinkLength(ctx, s); err != nil {
			return SMSPreview{}, err
		}
	}
	return SMSPreview{Text: text, Parts: smsrender.MeasureLinked(text, linkLength).Parts}, nil
}
