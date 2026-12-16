package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EmailContent is email's Message content (ADR 0078): a subject and a body of email-ready HTML,
// both with Liquid merge tags, and the From that overrides the Integration's configured sender.
type EmailContent struct {
	Subject string
	// Body is HTML.
	Body string
	// FromEmail and FromName override the Integration's configured sender; empty, it sends from
	// that one.
	FromEmail emailaddress.Address
	FromName  string
}

// Channel is email.
func (EmailContent) Channel() channels.Channel { return channels.Email }

// EmailFrom is the From address an email goes out with through the Integration integrationID names,
// else the email Channel's default, enabled or not (integrations.Routes.Through): own when the message names
// one, else the Integration's configured From (messaging.EffectiveFrom). It is "" when there is none
// to read: no such Integration, one whose sender cannot be built from its configuration
// (messaging.ErrUnusableConfig: it sends nothing, and the send says so), or one whose messages never
// leave sphericon (a Test inbox), whose default From reaches no one. The email lint reads it as the
// message's sender (ADR 0188), and a configuration the lint cannot read never fails the save it runs
// in; any other failure to build the sender is the error.
func (m *Module) EmailFrom(ctx context.Context, s *ent.Scoped, integrationID *int64, own emailaddress.Address) (emailaddress.Address, error) {
	if own != "" {
		return own, nil
	}
	integ, err := integrations.NewRoutes().Through(ctx, s, channels.Email, integrationID)
	if errors.Is(err, messaging.ErrNoProvider) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("outbound: load integration: %w", err)
	}
	sender, err := m.senders.EmailSender(ctx, s, integ)
	if errors.Is(err, messaging.ErrUnusableConfig) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("outbound: build sender: %w", err)
	}
	if !messaging.DeliversOutside(sender) {
		return "", nil
	}
	from, _ := messaging.EffectiveFrom(sender, "", "")
	return from, nil
}

// LintEmail is the lint of an email as it goes out (ADR 0040, ADR 0188): its subject and body
// with the Workspace's Brand kit (the colors of text and the footer, ADR 0218), with the From it goes out with through the Integration
// integrationID names (EmailFrom: its own, else the Integration's) checked as its sender. A Broadcast
// and an Automation's email step are linted by it; a message that cannot render is the report's
// Error.
func (m *Module) LintEmail(ctx context.Context, s *ent.Scoped, content EmailContent, integrationID *int64) (emailrender.Report, error) {
	from, err := m.EmailFrom(ctx, s, integrationID, content.FromEmail)
	if err != nil {
		return emailrender.Report{}, err
	}
	kit, err := brandkits.New().Get(ctx, s)
	if err != nil {
		return emailrender.Report{}, err
	}
	return emailrender.Lint(emailrender.Message{Subject: content.Subject, Body: content.Body, From: from, Brand: kit.Brand()}), nil
}

// emailChannel is email's part of the Outbound send: the renderer that supplies the footer a body lacks,
// the List-Unsubscribe URL, the open pixel and the tracked links, and the adapter over the
// Integration's EmailSender, which holds the Sending-domain gate and DKIM signing (ADR 0010, 0015).
type emailChannel struct{ m *Module }

func (c emailChannel) adapter(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (Adapter, error) {
	sender, err := c.m.senders.EmailSender(ctx, s, integ)
	if err != nil {
		return nil, err
	}
	return emailAdapter{sender: sender, domains: c.m.sendingDomains}, nil
}

// targets is the Request's Destination, the one address the message goes to; none for a Contact
// with no email.
func (emailChannel) targets(_ context.Context, _ *ent.Scoped, _ Request, _ Route, dest string) ([]target, error) {
	return destinationTarget(dest), nil
}

// destinationTarget is the one target of a Channel that sends to the Request's Destination, none
// when it has no Destination.
func destinationTarget(dest string) []target {
	if dest == "" {
		return nil
	}
	return []target{{dest: dest}}
}

// unreachable: an email address is no Binding, and no email adapter reports one gone.
func (emailChannel) unreachable(context.Context, *ent.Scoped, events.Publisher, *ent.Integration, Request, target, int64) (skipreason.Reason, error) {
	return "", nil
}

// optedOut: no email adapter reports a person's stop at send time; a complaint or an unsubscribe
// reaches the Workspace by its own path.
func (emailChannel) optedOut(context.Context, *ent.Scoped, events.Publisher, *ent.Integration, *ent.OutboundMessage, target, time.Time) error {
	return nil
}

// tracks is the request's Track: always for a Broadcast or an Automation email, as the request
// asks for a Transactional one.
func (emailChannel) tracks(req Request) bool { return req.Track }

func (c emailChannel) render(ctx context.Context, s *ent.Scoped, req Request, messageID int64, dest string, ws *ent.Workspace, tracked bool) (any, error) {
	return c.m.renderEmail(ctx, s, req, messageID, dest, ws, tracked, liveLinks{req: req, messageID: messageID, dest: dest, ws: ws})
}

// linkMint mints the tokens of an email's links: its unsubscribe link and the open and click
// tracking of its body (keep names links to leave unwrapped).
type linkMint interface {
	unsubscribeURL(tr *messagetoken.Tracker) (string, error)
	instrument(tr *messagetoken.Tracker, html string, keep ...string) (string, error)
}

// liveLinks mints the tokens of a message that is sent: they name its Outbound message.
type liveLinks struct {
	req       Request
	messageID int64
	dest      string
	ws        *ent.Workspace
}

func (l liveLinks) unsubscribeURL(tr *messagetoken.Tracker) (string, error) {
	// The link names this message, so the unsubscribe Event is about it.
	return tr.UnsubscribeURL(linktarget.UnsubscribeOf(channels.Email, l.req.source(), l.dest, l.ws.ID, l.req.contactID(), l.req.broadcastID(), l.messageID))
}

func (l liveLinks) instrument(tr *messagetoken.Tracker, html string, keep ...string) (string, error) {
	return tr.Instrument(html, messagetoken.Message{WorkspaceID: l.ws.ID, ID: l.messageID}, keep...)
}

// inertLinks mints the tokens of a message that is no send (ADR 0256): a Test send's or a Preview's
// has no Outbound message, no Contact and no recipient row, so its tokens name only the Workspace.
type inertLinks struct{ ws *ent.Workspace }

func (l inertLinks) unsubscribeURL(tr *messagetoken.Tracker) (string, error) {
	return tr.InertUnsubscribeURL(l.ws.ID)
}

func (l inertLinks) instrument(tr *messagetoken.Tracker, html string, keep ...string) (string, error) {
	return tr.InertInstrument(html, l.ws.ID, keep...)
}

// emailContentOf is content as email's: a Request whose content is another Channel's never
// reaches email's parts, so this is a programming error, never a recipient's failure.
func emailContentOf(content Content) (EmailContent, error) {
	email, ok := content.(EmailContent)
	if !ok {
		return EmailContent{}, fmt.Errorf("outbound: %T is no email content", content)
	}
	return email, nil
}

// renderEmail renders the content for one recipient and, for a marketing send, layers on the
// unsubscribe footer and the one-click header, and the open/click tracking when tracked. A
// contentError is deterministic for this message, so the caller records it as Failed; any other
// error is not the message's and is returned to be retried. From and To are the adapter's.
// links mints the tokens of the message's links, live or inert (ADR 0256).
func (m *Module) renderEmail(ctx context.Context, s *ent.Scoped, req Request, messageID int64, dest string, ws *ent.Workspace, tracked bool, links linkMint) (messaging.EmailMessage, error) {
	switch req.Kind() {
	case outboundmessage.KindPreference:
		return m.renderPreferenceEmail(ctx, s, req, dest)
	case outboundmessage.KindConfirmation:
		// A confirmation email is its own frame around the Workspace's text, never a template.
		return m.renderConfirmation(ctx, s, req, dest, ws)
	case outboundmessage.KindBroadcast, outboundmessage.KindAutomation, outboundmessage.KindTransactional:
	}
	content, err := emailContentOf(req.Content)
	if err != nil {
		return messaging.EmailMessage{}, err
	}
	bindings := Bindings(req.Contact, req.Variables)
	start, err := m.startLinkBinding(ctx, s, req, messageID, content.Subject, content.Body)
	if err != nil {
		return messaging.EmailMessage{}, err
	}
	maps.Copy(bindings, start)
	used := emailrender.UsedFooterTags(content.Body)
	address := workspaces.PostalAddress(ws)
	// A message with no Sending source (a Transactional send) has no footer to bind: its tags
	// render empty, and its Template refuses them.
	marketing := !req.source().IsZero()
	// One choice per message: every link and the List-Unsubscribe URL share one host.
	var tr *messagetoken.Tracker
	if marketing || tracked {
		if tr, err = m.trackerFor(ctx, s); err != nil {
			return messaging.EmailMessage{}, err
		}
	}
	var unsubscribeURL string
	if marketing {
		if unsubscribeURL, err = links.unsubscribeURL(tr); err != nil {
			return messaging.EmailMessage{}, contentError{fmt.Errorf("unsubscribe url: %w", err)}
		}
	}
	if used.Unsubscribe || emailrender.UsedFooterTags(content.Subject).Unsubscribe {
		bindings[emailrender.UnsubscribeURLTag] = unsubscribeURL
	}
	if used.Address {
		bindings[emailrender.PostalAddressTag] = ""
		if marketing {
			bindings[emailrender.PostalAddressTag] = addressBinding(address)
		}
	}
	email, err := emailrender.RenderEmail(content.Subject, content.Body, bindings)
	if err != nil {
		return messaging.EmailMessage{}, contentError{err}
	}
	out := messaging.EmailMessage{Subject: email.Subject, HTML: email.HTML}
	if !marketing {
		if !tracked {
			// Transactional, untracked: no unsubscribe, no tracking; the text part is the rendered
			// HTML's, its preheader left out.
			out.Text = emailrender.HTMLToText(out.HTML)
			return out, nil
		}
		// A tracked Transactional send: pixel and rewritten links, no footer, no header (ADR 0053).
		html, err := links.instrument(tr, out.HTML)
		if err != nil {
			return messaging.EmailMessage{}, contentError{fmt.Errorf("tracking rewrite: %w", err)}
		}
		out.HTML = html
		out.Text = emailrender.FinalHTMLToText(out.HTML)
		return out, nil
	}
	if tracked {
		// Click/open tracking is layered on after rendering so re-parsing the HTML cannot mangle
		// the pixel or links. The author's unsubscribe link is the Preference page's own: it is
		// no click to count.
		html, err := links.instrument(tr, out.HTML, unsubscribeURL)
		if err != nil {
			return messaging.EmailMessage{}, contentError{fmt.Errorf("tracking rewrite: %w", err)}
		}
		out.HTML = html
	}
	out.HTML = withMissingFooter(out.HTML, used, unsubscribeURL, address)
	// RFC 8058 one-click header: the same source-scoped token the footer carries (ADR 0012); the
	// provider adapter covers it with the DKIM signature.
	out.ListUnsubscribeURL = unsubscribeURL
	// The text part says what the HTML says, tracked links and footer included (ADR 0056).
	out.Text = emailrender.FinalHTMLToText(out.HTML)
	return out, nil
}

// trackerFor is the Tracker a message's links are built on: the Workspace's serving Tracking domain
// when it has one (ADR 0038), else the Instance's own host.
func (m *Module) trackerFor(ctx context.Context, s *ent.Scoped) (*messagetoken.Tracker, error) {
	host, err := m.trackingDomains.ServingHost(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("tracking host: %w", err)
	}
	if host == "" {
		return m.tracker, nil
	}
	return m.tracker.OnHost(host), nil
}

// emailAdapter is email's provider adapter over the EmailSender built for the Integration: SMTP and
// SES in production, a Test inbox, an in-memory one in tests.
type emailAdapter struct {
	sender  messaging.EmailSender
	domains *sendingdomains.Module
}

// DeliversOutside is the EmailSender's own word (messaging.DeliversOutside).
func (a emailAdapter) DeliversOutside() bool { return messaging.DeliversOutside(a.sender) }

// prepare finds the effective From: the content's, else the Integration's configured one, the
// address that really goes on the wire, so the Sending-domain gate and stamp agree with the DKIM
// signer. Only a sender that delivers outside needs it on a verified Sending domain: nothing a
// sender that keeps its mail sends can reach anyone under a domain the Workspace does not own
// (ADR 0058).
func (a emailAdapter) prepare(ctx context.Context, s *ent.Scoped, content Content) (sendAs, holdreason.Reason, error) {
	email, err := emailContentOf(content)
	if err != nil {
		return sendAs{}, "", err
	}
	from, name := messaging.EffectiveFrom(a.sender, email.FromEmail, email.FromName)
	as := sendAs{address: from, name: name, sendingDomain: from.Domain()}
	// The Reply-To a message carries, in order (ADR 0257): its own, which send leaves be; Reply
	// handling's token address (ADR 0131), when it is built and on for the domain: not yet, so
	// nothing is read for it here; the Sending domain's default; none. The Test inbox reads the
	// default too, so its capture shows what a real send carries.
	replyTo, err := a.domains.DefaultReplyTo(ctx, s, from)
	if err != nil {
		return sendAs{}, "", fmt.Errorf("outbound: check sending domain: %w", err)
	}
	as.replyTo = replyTo
	if a.DeliversOutside() {
		key, err := a.domains.DKIMKey(ctx, s, from)
		if err != nil {
			return sendAs{}, "", fmt.Errorf("outbound: check sending domain: %w", err)
		}
		if key == nil {
			// The From stays in the answer: the arming check names it (RequireVerifiedFrom).
			return as, holdreason.UnverifiedDomain, nil
		}
		as.key = key
	}
	return as, "", nil
}

// send signs the message with as's DKIM key, when it has one, and sends it from as to the target.
func (a emailAdapter) send(ctx context.Context, as sendAs, msg any, to target, origin messaging.Origin) (messaging.Receipt, error) {
	email, ok := msg.(messaging.EmailMessage)
	if !ok {
		return messaging.Receipt{}, fmt.Errorf("outbound: %T is no email message", msg)
	}
	email.DKIMKey = as.key
	email.From, email.FromName, email.To, email.Origin = as.address, as.name, to.dest, &origin
	if email.ReplyTo == "" {
		email.ReplyTo = as.replyTo.String()
	}
	return a.sender.Send(ctx, email)
}

// classify is classifyEmail.
func (emailAdapter) classify(err error) error { return classifyEmail(err) }

// classifyEmail takes the course a refusal of the provider calls for, by whom it concerns (ADR
// 0079), as classifySMS does: a From on a Sending domain the signer found unverified holds the send
// (holdreason.UnverifiedDomain), a refusal of the account holds the Integration
// (holdreason.ProviderRefused) until a person saves it again, and a refusal of the message fails it
// alone (ReasonMessageRefused), with the provider's words. Any other error is left as it came.
func classifyEmail(err error) error {
	switch {
	case errors.Is(err, messaging.ErrUnverifiedSendingDomain):
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.UnverifiedDomain}, err)
	case errors.Is(err, messaging.ErrRefused):
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	case errors.Is(err, messaging.ErrMessageRefused):
		return chatRefusedError{description: ReasonMessageRefused + ": " + err.Error()}
	default:
		return err
	}
}

// publishSent publishes email.sent and, for a provider that confirmed delivery on acceptance (a
// Test inbox), email.delivered: the Event a Delivery notice yields.
func (a emailAdapter) publishSent(ctx context.Context, pub events.Publisher, f sentFact) error {
	if err := pub.Publish(ctx, &sendingevents.EmailEngagement{
		Action:            systemevent.EmailSent,
		WorkspaceID:       f.workspaceID,
		ContactID:         f.contactID,
		Email:             f.dest,
		BroadcastID:       f.req.broadcastID(),
		DedupID:           fmt.Sprintf("email.sent:%d", f.messageID),
		Surface:           string(f.req.Kind()),
		SendingSource:     f.req.source().Kind(),
		SendingDomain:     f.as.sendingDomain,
		AutomationID:      f.req.automationID(),
		OutboundMessageID: f.messageID,
		ProviderMessageID: f.receipt.MessageID,
		Captured:          f.captured,
	}); err != nil {
		return err
	}
	if !f.receipt.DeliveryConfirmed {
		return nil
	}
	return pub.Publish(ctx, &sendingevents.EmailDelivery{
		ObservedAt:        f.observedAt,
		Action:            systemevent.EmailDelivered,
		WorkspaceID:       f.workspaceID,
		ContactID:         f.contactID,
		Email:             f.dest,
		ProviderMessageID: f.receipt.MessageID,
		SendingDomain:     f.as.sendingDomain,
		DedupID:           fmt.Sprintf("%s:%d/%s", systemevent.EmailDelivered, f.messageID, f.dest),
		OutboundMessageID: f.messageID,
		Surface:           string(f.req.Kind()),
		SendingSource:     f.req.source().Kind(),
		BroadcastID:       f.req.broadcastID(),
		AutomationID:      f.req.automationID(),
		Captured:          f.captured,
	})
}
