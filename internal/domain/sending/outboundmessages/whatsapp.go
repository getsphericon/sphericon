package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/whatsapptemplate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/liquid"
	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
)

// WhatsAppContent is WhatsApp's Message content (ADR 0078): a reference to a template Meta keeps
// and approved, and a Liquid expression for each value the template takes. Meta keeps the text, so
// what a message says can change there.
type WhatsAppContent whatsappmessage.Content

// WhatsAppVariable, WhatsAppMedia and WhatsAppButton are the values of a WhatsAppContent.
type (
	WhatsAppVariable = whatsappmessage.Variable
	WhatsAppMedia    = whatsappmessage.Media
	WhatsAppButton   = whatsappmessage.Button
)

// Channel is WhatsApp.
func (WhatsAppContent) Channel() channels.Channel { return channels.WhatsApp }

// whatsAppExpression is one Liquid expression of the content and the field of the request it is in.
type whatsAppExpression struct {
	field, label, source string
}

func (c WhatsAppContent) expressions() []whatsAppExpression {
	var out []whatsAppExpression
	if c.HeaderText != nil {
		out = append(out, whatsAppExpression{fieldname.HeaderText, "header {{" + c.HeaderText.Placeholder + "}}", c.HeaderText.Value})
	}
	for _, v := range c.Body {
		out = append(out, whatsAppExpression{fieldname.Body, "{{" + v.Placeholder + "}}", v.Value})
	}
	for _, b := range c.Buttons {
		out = append(out, whatsAppExpression{fieldname.Buttons, fmt.Sprintf("button %d", b.Index+1), b.Suffix})
	}
	if c.HeaderMedia != nil {
		out = append(out, whatsAppExpression{fieldname.HeaderMedia, "header media URL", c.HeaderMedia.URL})
	}
	return out
}

// Check refuses an expression whose Liquid does not render.
func (c WhatsAppContent) Check(int) error {
	var errs []error
	for _, e := range c.expressions() {
		if _, err := liquid.Render(e.source, map[string]any{}); err != nil {
			errs = append(errs, part(e.field, err))
		}
	}
	return errors.Join(errs...)
}

// CheckWritten refuses content that names no template or leaves a value blank.
func (c WhatsAppContent) CheckWritten() error {
	if c.TemplateName == "" || c.TemplateLanguage == "" {
		return ErrNothingToSend
	}
	for _, e := range c.expressions() {
		if strings.TrimSpace(e.source) == "" {
			return ErrNothingToSend
		}
	}
	return nil
}

// Hosts is the links the values carry and the media URL.
func (c WhatsAppContent) Hosts() contenthosts.Message {
	var values []string
	for _, e := range c.expressions() {
		if e.field != fieldname.HeaderMedia {
			values = append(values, e.source)
		}
	}
	out := contenthosts.Message{Channel: c.Channel(), Text: strings.Join(values, "\n")}
	if c.HeaderMedia != nil {
		out.ImageURL = c.HeaderMedia.URL
	}
	return out
}

// renderExpression renders one expression for the variables of one recipient.
func renderExpression(e whatsAppExpression, vars map[string]any) (string, error) {
	out, err := liquid.Render(e.source, vars)
	if err != nil {
		return "", fmt.Errorf("%s: %w", e.label, err)
	}
	return strings.TrimSpace(out), nil
}

// renderWhatsApp renders every value of content for vars, as the message carries them, none of
// them checked: an editor's preview shows what a value comes to, an empty one included.
func renderWhatsApp(content WhatsAppContent, vars map[string]any) (messaging.WhatsAppMessage, error) {
	msg := messaging.WhatsAppMessage{Template: content.TemplateName, Language: content.TemplateLanguage}
	var err error
	value := func(label, source string) string {
		out, renderErr := renderExpression(whatsAppExpression{label: label, source: source}, vars)
		err = errors.Join(err, renderErr)
		return out
	}
	if h := content.HeaderText; h != nil {
		msg.HeaderText = &messaging.WhatsAppParameter{Name: h.ParameterName, Text: value("header {{"+h.Placeholder+"}}", h.Value)}
	}
	for _, v := range content.Body {
		msg.Body = append(msg.Body, messaging.WhatsAppParameter{Name: v.ParameterName, Text: value("{{"+v.Placeholder+"}}", v.Value)})
	}
	for _, b := range content.Buttons {
		msg.Buttons = append(msg.Buttons, messaging.WhatsAppURLButton{Index: b.Index, Name: b.ParameterName, Suffix: value(fmt.Sprintf("button %d", b.Index+1), b.Suffix)})
	}
	if m := content.HeaderMedia; m != nil {
		msg.HeaderMedia = &messaging.WhatsAppMedia{Kind: m.Kind, Link: value("header media URL", m.URL)}
	}
	return msg, err
}

// checkRendered refuses a rendered message Meta would not take: a value that came to nothing, or a
// media URL that is no https URL.
func checkRendered(content WhatsAppContent, msg messaging.WhatsAppMessage) error {
	var errs []error
	empty := func(label, value string) {
		if value == "" {
			errs = append(errs, fmt.Errorf("%s is empty", label))
		}
	}
	if msg.HeaderText != nil {
		empty("header {{"+content.HeaderText.Placeholder+"}}", msg.HeaderText.Text)
	}
	for i, p := range msg.Body {
		empty("{{"+content.Body[i].Placeholder+"}}", p.Text)
	}
	for _, b := range msg.Buttons {
		empty(fmt.Sprintf("button %d", b.Index+1), b.Suffix)
	}
	if m := msg.HeaderMedia; m != nil {
		if u, err := url.Parse(m.Link); err != nil || u.Scheme != "https" || u.Host == "" {
			errs = append(errs, errors.New("the header media URL is no https URL"))
		}
	}
	return errors.Join(errs...)
}

// whatsAppChannel is WhatsApp's part of the Outbound send: the renderer of the template's values
// and the adapter over the Integration's business phone number. The Contact's phone, in E.164, is
// its Destination.
type whatsAppChannel struct{ m *Module }

func (whatsAppChannel) adapter(ctx context.Context, s *ent.Scoped, routes *Routing, integ *ent.Integration) (Adapter, error) {
	if routes.phones == nil {
		return nil, messaging.ErrNoProvider
	}
	sender, err := routes.phones.WhatsAppSender(ctx, s, integ)
	if err != nil {
		return nil, err
	}
	return whatsAppAdapter{sender: sender}, nil
}

func (whatsAppChannel) targets(_ context.Context, _ *ent.Scoped, _ Request, _ Route, dest string) ([]target, error) {
	return destinationTarget(dest), nil
}

// unreachable is never reached: Meta's refusals of a number are ambiguous and suppress nothing
// (ADR 0077).
func (whatsAppChannel) unreachable(context.Context, *ent.Scoped, events.Publisher, *send, target, int64) (skipreason.Reason, error) {
	return "", errors.New("outbound: whatsapp suppresses no number")
}

// HoldRefusedWhatsApp holds what a failed status of a message sent through integ concerns, as the
// same refusal of a send holds it: the Connection for a refusal of the account, the Integration
// alone for one of the number (ADR 0079, ADR 0403). Every other refusal holds nothing. integ is read
// with its provider state and its Connection's.
func (m *Module) HoldRefusedWhatsApp(ctx context.Context, s *ent.Scoped, integ *ent.Integration, refusal messaging.WhatsAppRefusal) error {
	err := whatsAppAdapter{}.classify(&messaging.WhatsAppError{Refusal: refusal})
	switch {
	case heldBy(err) != holdreason.ProviderRefused:
		return nil
	case refusedSenderOnly(err):
		return m.refuseSender(ctx, s, integ)
	}
	return m.refuse(ctx, s, integ)
}

// optedOut records the Channel-wide opt-out of a person Meta says stopped marketing messages.
func (whatsAppChannel) optedOut(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ int64, stop stopObservation) error {
	return pub.Publish(ctx, &sendingevents.WhatsAppStopObserved{WorkspaceID: s.WorkspaceID(), Phone: stop.to.dest, Via: events.UnsubscribedByRefusedSend, DedupID: fmt.Sprintf("whatsapp-send:%d/opted-out", stop.msg.ID), ObservedAt: stop.at})
}

// tracks is the request's Track: WhatsApp content has no switch of its own (ADR 0083).
func (whatsAppChannel) tracks(req Request) bool { return req.Track }

func whatsAppContentOf(content Content) (WhatsAppContent, error) {
	c, ok := content.(WhatsAppContent)
	if !ok {
		return WhatsAppContent{}, fmt.Errorf("outbound: %T is no WhatsApp content", content)
	}
	return c, nil
}

// render renders each value for one recipient, with the bindings and bounds of SMS, and puts short
// tracked links in place of the links they carry (shortenLinks). A value that does not render,
// comes to nothing, or is no https URL where one is needed is the message's own failure.
func (c whatsAppChannel) render(ctx context.Context, s *ent.Scoped, in rendering, tracked bool) (any, error) {
	content, err := whatsAppContentOf(in.req.Content)
	if err != nil {
		return nil, err
	}
	vars := Bindings(in.req.Contact, in.req.Variables)
	unsubscribe, err := c.bindUnsubscribe(ctx, s, in, content, vars)
	if err != nil {
		return nil, err
	}
	msg, err := renderWhatsApp(content, vars)
	if err == nil {
		err = checkRendered(content, msg)
	}
	if err != nil {
		return nil, contentError{err}
	}
	if err := c.shortenLinks(ctx, s, whatsAppLinks{messageID: in.messageID, buttons: content.Buttons, unsubscribe: unsubscribe, tracked: tracked}, &msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// bindUnsubscribe binds `unsubscribe_url` in vars when a value uses it, and answers the link, "" for
// none. On a send it opts the number out of the message's source alone (ADR 0121), as on SMS. A Test
// send has no source: its link is the inert one, which unsubscribes no one, since Meta takes no
// empty value.
func (c whatsAppChannel) bindUnsubscribe(ctx context.Context, s *ent.Scoped, in rendering, content WhatsAppContent, vars map[string]any) (string, error) {
	sources := lo.Map(content.expressions(), func(e whatsAppExpression, _ int) string { return e.source })
	text := strings.Join(sources, "\n")
	if !emailrender.UsedFooterTags(text).Unsubscribe {
		return "", nil
	}
	if in.req.inert {
		if c.m.tracker == nil {
			return "", nil
		}
		tr, err := c.m.trackerFor(ctx, s)
		if err != nil {
			return "", err
		}
		link, err := tr.InertUnsubscribeURL(in.ws.ID)
		if err != nil {
			return "", fmt.Errorf("unsubscribe url: %w", err)
		}
		vars[emailrender.UnsubscribeURLTag] = link
		return link, nil
	}
	tr, err := c.m.linkTracker(ctx, s, in, text, false)
	if err != nil {
		return "", err
	}
	if err := bindUnsubscribeURL(in, tr, text, vars); err != nil {
		return "", err
	}
	link, _ := vars[emailrender.UnsubscribeURLTag].(string)
	return link, nil
}

// whatsAppLinks is what decides the links of one message: its id, the buttons of its content, the
// unsubscribe link its values hold ("" for none) and whether its links are tracked.
type whatsAppLinks struct {
	messageID   int64
	buttons     []WhatsAppButton
	unsubscribe string
	tracked     bool
}

// shortenLinks puts short links (ADR 0083) in place of the links of msg's values, rendered from
// content. The template's own text and fixed links are Meta's and are never touched. In the header
// and the body a link is rewritten when the message is tracked. A button's suffix is a link's
// destination only where the template's URL lets a short link go out through it (trackedPrefix);
// elsewhere it goes out as written. Where it does, an untracked message needs the short link too:
// Meta appends the suffix to the template's URL, so nothing else would open the destination. Its
// click records nothing, as the message is not tracked.
func (c whatsAppChannel) shortenLinks(ctx context.Context, s *ent.Scoped, of whatsAppLinks, msg *messaging.WhatsAppMessage) error {
	if c.m.tracker == nil || !of.tracked && len(msg.Buttons) == 0 {
		return nil
	}
	tr, err := c.m.trackerFor(ctx, s)
	if err != nil {
		return err
	}
	// The unsubscribe link is the app's own and is never shortened.
	links := shortLinksOn(s, tr, of.messageID, of.unsubscribe)
	short := func(url string) (string, error) { return links.short(ctx, url) }
	if of.tracked {
		if h := msg.HeaderText; h != nil {
			if h.Text, err = messagelinks.Rewrite(h.Text, short); err != nil {
				return err
			}
		}
		for i := range msg.Body {
			if msg.Body[i].Text, err = messagelinks.Rewrite(msg.Body[i].Text, short); err != nil {
				return err
			}
		}
	}
	for i, b := range msg.Buttons {
		// The unsubscribe link goes out as it is, or, where the template's URL already holds how it
		// begins, as the rest of it.
		if of.unsubscribe != "" && b.Suffix == of.unsubscribe {
			if opens, _ := whatsapptemplate.UnsubscribeFit(of.buttons[i].URL, of.unsubscribe); opens {
				before, _, _ := strings.Cut(of.buttons[i].URL, "{{")
				msg.Buttons[i].Suffix = strings.TrimPrefix(of.unsubscribe, before)
			}
			continue
		}
		prefix, ok := trackedPrefix(tr, of.buttons[i].URL)
		if !ok || !messagetoken.Trackable(b.Suffix) {
			continue
		}
		link, err := short(b.Suffix)
		if err != nil {
			return err
		}
		msg.Buttons[i].Suffix = strings.TrimPrefix(link, prefix)
	}
	return nil
}

// trackedPrefix is what a template's button URL puts before its suffix, when a short link of tr's
// host begins with it, so that the rest of the short link is a suffix that opens it: the URL is on
// the Workspace's Tracking domain (the Instance's host when it has none).
func trackedPrefix(tr *messagetoken.Tracker, buttonURL string) (string, bool) {
	prefix, _, hasVariable := strings.Cut(buttonURL, "{{")
	parsed, err := url.Parse(prefix)
	// A path, "/" at least, ends the host: a prefix that stops inside a host name is another host's.
	if !hasVariable || err != nil || parsed.Path == "" {
		return "", false
	}
	return prefix, strings.HasPrefix(tr.ShortURL(strings.Repeat("x", ShortTokenLength)), prefix)
}

// whatsAppAdapter is WhatsApp's provider adapter over the routed Integration's number.
type whatsAppAdapter struct{ sender messaging.WhatsAppSender }

// DeliversOutside: a number's messages reach WhatsApp.
func (whatsAppAdapter) DeliversOutside() bool { return true }

func (whatsAppAdapter) prepare(_ context.Context, _ *ent.Scoped, content Content) (sendAs, holdreason.Reason, error) {
	_, err := whatsAppContentOf(content)
	return sendAs{}, "", err
}

func (a whatsAppAdapter) send(ctx context.Context, _ sendAs, msg any, to target, _ messaging.Origin) (messaging.Receipt, error) {
	m, ok := msg.(messaging.WhatsAppMessage)
	if !ok {
		return messaging.Receipt{}, fmt.Errorf("outbound: %T is no WhatsApp message", msg)
	}
	m.To = to.dest
	sent, err := a.sender.Send(ctx, m)
	if err != nil {
		return messaging.Receipt{}, err
	}
	return messaging.Receipt{MessageID: sent.ID}, nil
}

// classify takes the course a refusal of Meta calls for, by whom it concerns (ADR 0079, ADR 0403):
// the app's token holds the Connection, a refusal of the number holds that Integration alone, a
// person who stopped marketing is opted out, and anything about one number or one message fails
// that message alone, never retried. A rate signal comes as a capacity sentinel, which defers the
// send.
func (whatsAppAdapter) classify(err error) error {
	if messaging.AccountRefused(err) {
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	}
	e, ok := errors.AsType[*messaging.WhatsAppError](err)
	if !ok {
		return err
	}
	switch e.Refusal {
	case messaging.WhatsAppRefusedAccount:
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	case messaging.WhatsAppRefusedNumber:
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused, sender: true}, err)
	case messaging.WhatsAppRefusedMarketingStopped:
		return optedOutError{err}
	case messaging.WhatsAppRefusedTemplate:
		// The source is held, not the message failed (ADR 0079).
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.TemplateUnavailable}, err)
	case messaging.WhatsAppRefusedLimit, messaging.WhatsAppRefusedRecipient, messaging.WhatsAppRefusedContent:
		return chatRefusedError{description: ReasonMessageRefused + ": " + e.Reason()}
	}
	return err
}

var (
	// ErrNoWhatsAppSender: the Integration is not there, deleted or of another Channel.
	ErrNoWhatsAppSender = validation.NotFound("outbound: no such whatsapp integration", i18n.ErrorsWhatsappSenderNotFound)
	// ErrTemplatesUnread: Meta did not give the number's templates; the reason says why.
	ErrTemplatesUnread = validation.Refuse("outbound: the whatsapp templates were not read", i18n.ErrorsWhatsappTemplatesUnread)
)

// whatsAppSender is the WhatsApp Integration id as it is kept.
func whatsAppSender(ctx context.Context, s *ent.Scoped, id int64) (*ent.Integration, error) {
	integ, err := s.Integration().Query().
		Where(integration.ID(id), integration.ChannelEQ(channels.WhatsApp), integration.DiscardedAtIsNil()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNoWhatsAppSender
	}
	if err != nil {
		return nil, fmt.Errorf("outbound: load integration: %w", err)
	}
	return integ, nil
}

// SendWhatsAppTestInput is the Test send of a WhatsApp message.
type SendWhatsAppTestInput struct {
	Content WhatsAppContent
	// Phone is the number the author typed.
	Phone string
	// IntegrationID is the Integration it goes through, nil for the WhatsApp default.
	IntegrationID *int64
	// EmailOnly is set when the Test send is asked through an Agent connection without mcp:send
	// (ADR 0132): no phone receives it, so it is ErrTestOtherPhone.
	EmailOnly bool
}

// SendWhatsAppTest sends the content to the number the author typed, with sample merge data. It skips
// Send-eligibility, records no Outbound message and nothing on a Contact, and holds nothing: a
// refusal of Meta, an unavailable template among them, is the author's ErrTestRefused with the
// reason.
func (m *Module) SendWhatsAppTest(ctx context.Context, s *ent.Scoped, in SendWhatsAppTestInput) error {
	content, integrationID := in.Content, in.IntegrationID
	if in.EmailOnly {
		return ErrTestOtherPhone
	}
	number, err := phone.Normalize(in.Phone, "")
	if err != nil {
		return ErrTestPhoneInvalid
	}
	if integrationID != nil {
		if _, err := whatsAppSender(ctx, s, *integrationID); err != nil {
			return err
		}
	}
	if err := content.CheckWritten(); err != nil {
		return emailrender.InvalidContent("", validation.TextOf(err))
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
	rendered, err := whatsAppChannel{m}.render(ctx, s, rendering{req: Request{inert: true, Content: content, Variables: testVariables(testSampleEmail), Ref: TransactionalRef{}}, dest: number, ws: ws}, true)
	if err != nil {
		if isContentError(err) {
			return emailrender.InvalidContent("", validation.TextOf(err))
		}
		return err
	}
	if _, err := g.route.Sender.send(ctx, g.as, rendered, target{dest: number}, messaging.Origin{Surface: messagesurface.Test}); err != nil {
		if refused, ok := errors.AsType[*messaging.WhatsAppError](err); ok {
			return ErrTestRefused.With(i18n.Raw(refused.Reason()))
		}
		if errors.Is(err, messaging.ErrAmbiguous) {
			return ErrTestRefused.With(validation.TextOf(err))
		}
		if messaging.AccountRefused(err) || errors.Is(err, messaging.ErrNoProvider) || deferralBackoff(err) > 0 {
			return fmt.Errorf("%w: %w", ErrTestRefused.With(testNotTaken), err)
		}
		return fmt.Errorf("outbound: whatsapp test send: %w", err)
	}
	return nil
}

// WhatsAppPreview is the values of WhatsApp content rendered for a sample Contact, as a message
// would carry them; the editor writes them into the template's text.
type WhatsAppPreview struct {
	Body []string
	// HeaderText is the header's value, empty for none.
	HeaderText string
	// Buttons are the suffixes, in the content's order.
	Buttons []string
	// HeaderMediaURL is the media header's URL, empty for none.
	HeaderMediaURL string
}

// PreviewWhatsApp renders content for the sample Contact of a Test send. It stores and sends
// nothing. A value that does not render is emailrender.ErrInvalidContent.
func (m *Module) PreviewWhatsApp(content WhatsAppContent) (WhatsAppPreview, error) {
	msg, err := renderWhatsApp(content, previewVariables())
	if err != nil {
		return WhatsAppPreview{}, emailrender.InvalidContent("", validation.TextOf(err))
	}
	out := WhatsAppPreview{Body: []string{}, Buttons: []string{}}
	for _, p := range msg.Body {
		out.Body = append(out.Body, p.Text)
	}
	for _, b := range msg.Buttons {
		out.Buttons = append(out.Buttons, b.Suffix)
	}
	if msg.HeaderText != nil {
		out.HeaderText = msg.HeaderText.Text
	}
	if msg.HeaderMedia != nil {
		out.HeaderMediaURL = msg.HeaderMedia.Link
	}
	return out, nil
}

// WhatsAppTemplates is every template of the WhatsApp Integration integrationID, read from Meta
// now, each button marked with whether it unsubscribes and whether a link in its suffix is tracked. An integration that is not there, deleted or of another Channel is ErrNoWhatsAppSender; a
// refusal of Meta is ErrTemplatesUnread with the reason.
func (m *Module) WhatsAppTemplates(ctx context.Context, s *ent.Scoped, integrationID int64) ([]messaging.WhatsAppTemplate, error) {
	integ, err := whatsAppSender(ctx, s, integrationID)
	if err != nil {
		return nil, err
	}
	if m.phones == nil {
		return nil, fmt.Errorf("%w: %w", ErrTemplatesUnread, messaging.ErrNoProvider)
	}
	sender, err := m.phones.WhatsAppSender(ctx, s, integ)
	if err != nil {
		return nil, fmt.Errorf("outbound: resolve sender: %w", err)
	}
	templates, err := sender.Templates(ctx)
	if err != nil {
		if refused, ok := errors.AsType[*messaging.WhatsAppError](err); ok {
			return nil, ErrTemplatesUnread.With(i18n.Raw(refused.Reason()))
		}
		if messaging.AccountRefused(err) || errors.Is(err, messaging.ErrNoProvider) || deferralBackoff(err) > 0 {
			return nil, fmt.Errorf("%w: %w", ErrTemplatesUnread.With(testNotTaken), err)
		}
		return nil, fmt.Errorf("outbound: list whatsapp templates: %w", err)
	}
	markOptOutButtons(templates)
	if err := m.markTrackedSuffixes(ctx, s, templates); err != nil {
		return nil, err
	}
	return templates, nil
}

// OfferedWhatsAppTemplates is the templates of WhatsAppTemplates that a new message can be written
// with (messaging.WhatsAppTemplate.Offered).
func (m *Module) OfferedWhatsAppTemplates(ctx context.Context, s *ent.Scoped, integrationID int64) ([]messaging.WhatsAppTemplate, error) {
	templates, err := m.WhatsAppTemplates(ctx, s, integrationID)
	if err != nil {
		return nil, err
	}
	return lo.Filter(templates, func(t messaging.WhatsAppTemplate, _ int) bool { return t.Offered() }), nil
}

// markOptOutButtons sets OptOut on the quick replies of templates whose label a tap is read by
// (channelstop.IsOptOutButton).
func markOptOutButtons(templates []messaging.WhatsAppTemplate) {
	for i := range templates {
		buttons := templates[i].Buttons
		for j := range buttons {
			buttons[j].OptOut = buttons[j].Kind == messaging.WhatsAppButtonQuickReply && channelstop.IsOptOutButton(buttons[j].Text)
		}
	}
}

// markTrackedSuffixes sets TracksSuffix on the buttons of templates, and what each does with the
// unsubscribe link, by the rules a send follows (trackedPrefix, whatsapptemplate.UnsubscribeFit).
func (m *Module) markTrackedSuffixes(ctx context.Context, s *ent.Scoped, templates []messaging.WhatsAppTemplate) error {
	if m.tracker == nil {
		return nil
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return err
	}
	link, err := m.sampleUnsubscribeLink(ctx, s)
	if err != nil {
		return err
	}
	for i := range templates {
		buttons := templates[i].Buttons
		for j := range buttons {
			_, buttons[j].TracksSuffix = trackedPrefix(tr, buttons[j].URL)
			buttons[j].OpensUnsubscribeLink, buttons[j].BreaksUnsubscribeLink = whatsapptemplate.UnsubscribeFit(buttons[j].URL, link)
		}
	}
	return nil
}
