package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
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
	"github.com/getsphericon/sphericon/libs/liquid"
)

// WhatsAppContent is WhatsApp's Message content (ADR 0078): a reference to a template Meta keeps
// and approved, and a Liquid expression for each value the template takes. Meta keeps the text, so
// what a message says can change there.
type WhatsAppContent struct {
	TemplateName     string
	TemplateLanguage string
	// Body maps the body's variables, in the template's order, which is the order numbered values
	// are sent in.
	Body []WhatsAppVariable
	// HeaderText maps the text header's variable, nil for none.
	HeaderText *WhatsAppVariable
	// HeaderMedia is the file of a media header, nil for none.
	HeaderMedia *WhatsAppMedia
	// Buttons map the suffixes of URL buttons that take one.
	Buttons []WhatsAppButton
}

// WhatsAppVariable is the value of one variable: Placeholder is what stands between its braces in
// the template, ParameterName the name its value is sent under (empty for a numbered one) and Value
// a Liquid expression.
type WhatsAppVariable struct {
	Placeholder   string
	ParameterName string
	Value         string
}

// WhatsAppMedia is the file of a media header: its kind and a Liquid expression that renders to its
// https URL.
type WhatsAppMedia struct {
	Kind messaging.WhatsAppMediaKind
	URL  string
}

// WhatsAppButton is the suffix of the URL button at Index, its place among the template's buttons:
// a Liquid expression appended to the button's URL.
type WhatsAppButton struct {
	Index         int
	ParameterName string
	Suffix        string
}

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

// tracks is false: no link of a WhatsApp message is tracked yet.
func (whatsAppChannel) tracks(Request) bool { return false }

func whatsAppContentOf(content Content) (WhatsAppContent, error) {
	c, ok := content.(WhatsAppContent)
	if !ok {
		return WhatsAppContent{}, fmt.Errorf("outbound: %T is no WhatsApp content", content)
	}
	return c, nil
}

// render renders each value for one recipient, with the bindings and bounds of SMS. A value that
// does not render, comes to nothing, or is no https URL where one is needed is the message's own
// failure.
func (whatsAppChannel) render(_ context.Context, _ *ent.Scoped, in rendering, _ bool) (any, error) {
	content, err := whatsAppContentOf(in.req.Content)
	if err != nil {
		return nil, err
	}
	msg, err := renderWhatsApp(content, Bindings(in.req.Contact, in.req.Variables))
	if err == nil {
		err = checkRendered(content, msg)
	}
	if err != nil {
		return nil, contentError{err}
	}
	return msg, nil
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
	case messaging.WhatsAppRefusedTemplate, messaging.WhatsAppRefusedLimit,
		messaging.WhatsAppRefusedRecipient, messaging.WhatsAppRefusedContent:
		// An unavailable template fails its message like the rest until its source is held for it.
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
	rendered, err := whatsAppChannel{m}.render(ctx, s, rendering{req: Request{Content: content, Variables: testVariables(testSampleEmail), Ref: TransactionalRef{}}, dest: number, ws: ws}, false)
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
	msg, err := renderWhatsApp(content, testVariables(testSampleEmail))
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
// now. An integration that is not there, deleted or of another Channel is ErrNoWhatsAppSender; a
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
	return templates, nil
}
