package broadcasts

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// ContentInput is what a new Broadcast says, in the shape of its Channel (ADR 0078). Its Channel
// is the Broadcast's, fixed from then on (ADR 0080). Each Channel a Broadcast is sent on has its
// own input in this package: EmailContentInput is email's, TelegramContentInput Telegram's,
// SMSContentInput SMS's, WhatsAppContentInput WhatsApp's.
type ContentInput interface {
	Channel() channels.Channel
	// write checks the content and is what is stored of it; a refusal names its fields under at, the
	// request field that holds them, such as `variants[1]`.
	write(ctx context.Context, m *Module, s *scoped.Scoped, at string) (Written, error)
}

// Written is a checked content as it is stored: the message, and on email the From address the whole
// Broadcast has, nil for the Integration's.
type Written struct {
	seriesdef.Content

	FromEmail *emailaddress.Address
}

// ContentPatch is an edit of a draft's content, in the shape of the draft's Channel: a patch of
// another Channel's content is ErrChannelFixed. EmailContentPatch is email's.
type ContentPatch interface {
	Channel() channels.Channel
	// update checks the edit of the draft and sets it on the edit of its rows.
	update(ctx context.Context, m *Module, s *scoped.Scoped, to draftEdit) error
}

// newDraft is the rows of a new Broadcast that its content is set on.
type newDraft struct {
	broadcast *scoped.BroadcastScopedCreate
	variant   *scoped.BroadcastVariantScopedCreate
}

// set puts the content on the new rows: the columns of its Channel, every other left unset.
func (to newDraft) set(channel channels.Channel, w Written) {
	q := to.variant
	switch channel {
	case channels.Email:
		to.broadcast.SetNillableFromEmail(w.FromEmail)
		q.SetSubject(w.Subject).
			SetPreviewText(w.PreviewText).
			SetStyle(w.Style).
			SetBody(w.Body).
			SetNillableFromName(w.FromName)
		if len(w.Doc) > 0 {
			q.SetDoc(w.Doc)
		}
	case channels.Telegram:
		q.SetText(w.Text).
			SetNillableImageURL(lo.EmptyableToPtr(w.ImageURL)).
			SetButtons(w.Buttons).
			SetLinkPreview(w.LinkPreview).
			SetNillableUnsubscribeButton(lo.EmptyableToPtr(w.UnsubscribeButton))
	case channels.SMS:
		q.SetText(w.Text).SetLinkTracking(w.LinkTracking)
	case channels.WhatsApp:
		if w.WhatsApp != nil {
			q.SetWhatsappContent(w.WhatsApp)
		}
	}
}

// draftEdit is a draft as it is stored and the edit of its rows: the Broadcast's and its Variant's.
type draftEdit struct {
	cur       *ent.Broadcast
	variant   *ent.BroadcastVariant
	broadcast *scoped.BroadcastScopedUpdateOne
	content   *scoped.BroadcastVariantScopedUpdateOne
	// at is the request field of the Variant, such as `variants[1]`.
	at string
}

// unwritten is the content of no message: both link settings start on, whatever the Channel.
func unwritten() seriesdef.Content { return seriesdef.Content{LinkPreview: true, LinkTracking: true} }

// EmailContentInput is the email content of a new Broadcast. A nil field takes its default: an
// empty subject and message, the Brand kit's style and the Integration's From.
type EmailContentInput struct {
	Subject *string
	// PreviewText is the line an inbox shows after the subject; "" for none.
	PreviewText string
	// Style is the message's style; nil takes the Workspace's Brand kit (its defaults while none is
	// saved), copied into the Broadcast (ADR 0218).
	Style     *emailblocks.Style
	FromName  *string
	FromEmail *string
	// Doc is the document of Email blocks, empty while nothing is written. The body is rendered from
	// it in the same save (emailrender.Build).
	Doc json.RawMessage
}

// Channel is email.
func (EmailContentInput) Channel() channels.Channel { return channels.Email }

// write renders the body from the content (emailrender.Build), which refuses a document or style
// that does not fit the Email blocks with every reason, and refuses a From that is not on a verified
// Sending domain.
func (c EmailContentInput) write(ctx context.Context, m *Module, s *scoped.Scoped, at string) (Written, error) {
	style, err := m.kits.StyleOr(ctx, s, c.Style)
	if err != nil {
		return Written{}, err
	}
	written := emailrender.Written{Subject: c.Subject, PreviewText: c.PreviewText, Style: style, Doc: c.Doc}
	body, err := build(at, written)
	if err != nil {
		return Written{}, err
	}
	out := Written{Content: unwritten()}
	out.Subject, out.PreviewText, out.Style = lo.FromPtr(c.Subject), c.PreviewText, &style
	out.Body, out.Doc, out.FromName = body, c.Doc, c.FromName
	if lo.FromPtr(c.FromEmail) == "" {
		return out, nil
	}
	from, err := checkFrom(ctx, s, *c.FromEmail)
	if err != nil {
		return Written{}, err
	}
	out.FromEmail = &from
	return out, nil
}

// EmailContentPatch is an edit of an email draft's content: a field that keeps leaves the stored
// value, a clear drops it. Subject, PreviewText, Style and Doc cannot be cleared; a change of any of
// them renders the body again in the same save. FromName and FromEmail clear to the Integration's
// default.
type EmailContentPatch struct {
	Subject     patch.Field[string]
	PreviewText patch.Field[string]
	Style       patch.Field[emailblocks.Style]
	FromName    patch.Field[string]
	FromEmail   patch.Field[string]
	Doc         patch.Field[json.RawMessage]
}

// Channel is email.
func (EmailContentPatch) Channel() channels.Channel { return channels.Email }

// update renders the body again from the stored content with the change (emailrender.Build) and
// writes all of it, so a body always is the render of the content stored beside it; a From set to a
// new value must be on a verified Sending domain, an unchanged one is not checked again. The From is
// read trimmed, and a blank one goes back to the Integration's default (ADR 0206): the editor sends
// it as typed.
func (c EmailContentPatch) update(ctx context.Context, _ *Module, s *scoped.Scoped, to draftEdit) error {
	cur, u := to.variant, to.content
	content := emailrender.ContentPatch{Subject: c.Subject, PreviewText: c.PreviewText, Style: c.Style, Doc: c.Doc}
	if content.Changes() {
		written := content.Over(emailrender.Written{
			Subject:     cur.Subject,
			PreviewText: lo.FromPtr(cur.PreviewText),
			Style:       lo.FromPtr(cur.Style),
			Doc:         cur.Doc,
		})
		body, err := build(to.at, written)
		if err != nil {
			return err
		}
		u.SetSubject(*written.Subject).
			SetPreviewText(written.PreviewText).
			SetStyle(&written.Style).
			SetBody(body)
		if len(written.Doc) > 0 {
			u.SetDoc(written.Doc)
		}
	}
	fromName := blankToClear(c.FromName.Map(strings.TrimSpace))
	typed := blankToClear(c.FromEmail.Map(strings.TrimSpace))
	fromEmail := patch.Keep[emailaddress.Address]()
	if typed.IsClear() {
		fromEmail = patch.Clear[emailaddress.Address]()
	}
	if from, ok := typed.Get(); ok {
		var err error
		var checked emailaddress.Address
		if setsFrom(&from, to.cur.FromEmail) {
			checked, err = checkFrom(ctx, s, from)
		} else {
			checked, err = validation.ParseEmail(fromEmailField, from)
		}
		if err != nil {
			return err
		}
		fromEmail = patch.Set(checked)
	}
	fromName.Apply(u.SetFromName, u.ClearFromName)
	fromEmail.Apply(to.broadcast.SetFromEmail, to.broadcast.ClearFromEmail)
	return nil
}

// build is the body of the content (emailrender.Build), a refusal of its document or style naming
// each field under the Variant at, where a Broadcast's write holds them.
func build(at string, w emailrender.Written) (string, error) {
	body, err := emailrender.Build(w)
	refused, ok := errors.AsType[*validation.FieldsError](err)
	if !ok {
		return body, err
	}
	return "", refused.Under(at)
}

// TelegramContentInput is the Telegram content of a new Broadcast, the same Message content as a
// Telegram step (ADR 0078). A field the write leaves out takes its default: an empty text, no image,
// no buttons, the link preview on, no unsubscribe button.
type TelegramContentInput struct {
	Text              *string
	ImageURL          *string
	Buttons           *[]telegram.Button
	LinkPreview       *bool
	UnsubscribeButton *string
}

// Channel is Telegram.
func (TelegramContentInput) Channel() channels.Channel { return channels.Telegram }

// write refuses a text whose Liquid does not render, an image that is no https URL, too many buttons
// or a button without a label or an http(s) URL; the text's length is checked at Schedule, not here, so
// a draft can be written past the limit and cut down.
func (c TelegramContentInput) write(_ context.Context, _ *Module, _ *scoped.Scoped, at string) (Written, error) {
	content := outboundmessages.TelegramContent{
		Text: lo.FromPtr(c.Text), ImageURL: lo.FromPtr(c.ImageURL), Buttons: lo.FromPtr(c.Buttons), UnsubscribeButton: lo.FromPtr(c.UnsubscribeButton),
	}
	if err := checkContent(at, content, 0); err != nil {
		return Written{}, err
	}
	out := Written{Content: unwritten()}
	out.Text, out.ImageURL, out.Buttons = content.Text, strings.TrimSpace(content.ImageURL), content.Buttons
	out.LinkPreview = lo.FromPtrOr(c.LinkPreview, true)
	out.UnsubscribeButton = strings.TrimSpace(content.UnsubscribeButton)
	return out, nil
}

// TelegramContentPatch is an edit of a Telegram draft's content: a field that keeps leaves the
// stored one. The text cannot be cleared; a blank image or unsubscribe label removes it, an empty
// list of buttons removes them.
type TelegramContentPatch struct {
	Text              patch.Field[string]
	ImageURL          patch.Field[string]
	Buttons           patch.Field[[]telegram.Button]
	LinkPreview       patch.Field[bool]
	UnsubscribeButton patch.Field[string]
}

// Channel is Telegram.
func (TelegramContentPatch) Channel() channels.Channel { return channels.Telegram }

func (c TelegramContentPatch) update(_ context.Context, _ *Module, _ *scoped.Scoped, to draftEdit) error {
	u := to.content
	// The parts the edit leaves out are empty here, and an empty part is none: only what it writes
	// is checked.
	text, _ := c.Text.Get()
	image, _ := c.ImageURL.Get()
	buttons, _ := c.Buttons.Get()
	unsubscribe, _ := c.UnsubscribeButton.Get()
	content := outboundmessages.TelegramContent{Text: text, ImageURL: image, Buttons: buttons, UnsubscribeButton: unsubscribe}
	if err := checkContent(to.at, content, 0); err != nil {
		return err
	}
	c.Text.ApplySet(u.SetText)
	blankToClear(c.ImageURL.Map(strings.TrimSpace)).Apply(u.SetImageURL, u.ClearImageURL)
	c.Buttons.ApplySet(u.SetButtons)
	c.LinkPreview.ApplySet(u.SetLinkPreview)
	blankToClear(c.UnsubscribeButton.Map(strings.TrimSpace)).Apply(u.SetUnsubscribeButton, u.ClearUnsubscribeButton)
	return nil
}

// SMSContentInput is the SMS content of a new Broadcast, the same Message content as an SMS step
// (ADR 0078): one plain text with Liquid merge tags, and whether its links go out as short tracked
// links (ADR 0083). A field the write leaves out takes its default: an empty text, link tracking on.
type SMSContentInput struct {
	Text         *string
	LinkTracking *bool
}

// Channel is SMS.
func (SMSContentInput) Channel() channels.Channel { return channels.SMS }

// write refuses a text whose Liquid does not render, or longer than the provider sends; a blank one is
// refused at Schedule, not here, so a draft can be saved before it is written.
func (c SMSContentInput) write(ctx context.Context, m *Module, s *scoped.Scoped, at string) (Written, error) {
	out := Written{Content: unwritten()}
	out.Text, out.LinkTracking = lo.FromPtr(c.Text), lo.FromPtrOr(c.LinkTracking, true)
	if c.Text == nil {
		return out, nil
	}
	return out, m.checkSMS(ctx, s, at, out.Text, out.LinkTracking)
}

// SMSContentPatch is an edit of an SMS draft's content: a field that keeps leaves the stored one;
// the text cannot be cleared.
type SMSContentPatch struct {
	Text         patch.Field[string]
	LinkTracking patch.Field[bool]
}

// Channel is SMS.
func (SMSContentPatch) Channel() channels.Channel { return channels.SMS }

// update checks the text the draft will hold, the stored one when only link tracking changes:
// turning tracking off counts its links as written, which can take it over the provider's length limit.
func (c SMSContentPatch) update(ctx context.Context, m *Module, s *scoped.Scoped, to draftEdit) error {
	cur, u := to.variant, to.content
	text, textSet := c.Text.Get()
	tracked, trackingSet := c.LinkTracking.Get()
	if textSet || trackingSet {
		if !textSet {
			text = lo.FromPtr(cur.Text)
		}
		if !trackingSet {
			tracked = cur.LinkTracking
		}
		if err := m.checkSMS(ctx, s, to.at, text, tracked); err != nil {
			return err
		}
	}
	c.Text.ApplySet(u.SetText)
	c.LinkTracking.ApplySet(u.SetLinkTracking)
	return nil
}

// checkSMS refuses the text as an SMS step's save does (Content.Check): its links counted as the
// Workspace's short links when tracked, as written when not.
func (m *Module) checkSMS(ctx context.Context, s *scoped.Scoped, at, text string, tracked bool) error {
	linkLength := 0
	if tracked {
		var err error
		if linkLength, err = m.out.ShortLinkLength(ctx, s); err != nil {
			return err
		}
	}
	return checkContent(at, outboundmessages.SMSContent{Text: text, NoLinkTracking: !tracked}, linkLength)
}

// WhatsAppContentInput is the WhatsApp content of a new Broadcast, the same Message content as a
// Test send takes (ADR 0078). Nil names no template yet.
type WhatsAppContentInput struct {
	Content *outboundmessages.WhatsAppContent
}

// Channel is WhatsApp.
func (WhatsAppContentInput) Channel() channels.Channel { return channels.WhatsApp }

// write refuses a value whose Liquid does not render; a blank one and the template itself are checked
// at Schedule, so a draft can be saved before it is written.
func (c WhatsAppContentInput) write(_ context.Context, _ *Module, _ *scoped.Scoped, at string) (Written, error) {
	out := Written{Content: unwritten()}
	if c.Content == nil {
		return out, nil
	}
	out.WhatsApp = (*whatsappmessage.Content)(c.Content)
	return out, checkContent(at, *c.Content, 0)
}

// WhatsAppContentPatch is an edit of a WhatsApp draft's content, written whole: nil keeps it.
type WhatsAppContentPatch struct {
	Content *outboundmessages.WhatsAppContent
}

// Channel is WhatsApp.
func (WhatsAppContentPatch) Channel() channels.Channel { return channels.WhatsApp }

func (c WhatsAppContentPatch) update(_ context.Context, _ *Module, _ *scoped.Scoped, to draftEdit) error {
	if c.Content == nil {
		return nil
	}
	if err := checkContent(to.at, *c.Content, 0); err != nil {
		return err
	}
	to.content.SetWhatsappContent((*whatsappmessage.Content)(c.Content))
	return nil
}

// blankToClear turns a write of a blank text into a clear: an optional text column holds no blank.
func blankToClear(f patch.Field[string]) patch.Field[string] {
	if v, ok := f.Get(); ok && strings.TrimSpace(v) == "" {
		return patch.Clear[string]()
	}
	return f
}

// checkContent refuses the parts of the content its own check refuses (Content.Check), every
// refused part against its field of the Variant at in one form (validation.Fields). A bound of the
// contract is the kernel's refusal as it is; any other reason is content that cannot render
// (invalidContent).
func checkContent(at string, content outboundmessages.Content, linkLength int) error {
	parts := outboundmessages.Parts(content.Check(linkLength))
	refusals := lo.Map(parts, func(p *outboundmessages.PartError, _ int) error { return invalidContent(at, p.Field, p.Err) })
	return contentLabels(at).Fields(refusals...)
}

// contentLabels word the fields of the message content of the Variant at, a refusal of several of
// which names them.
func contentLabels(at string) validation.Labels {
	return validation.Labels{
		validation.Nested(at, fieldname.Text):              i18n.FieldsMessageText,
		validation.Nested(at, fieldname.ImageURL):          i18n.FieldsImage,
		validation.Nested(at, fieldname.Buttons):           i18n.FieldsButtons,
		validation.Nested(at, fieldname.UnsubscribeButton): i18n.FieldsUnsubscribeButton,
	}
}

// invalidContent is err, a reason the field of the content named field cannot be stored, as a
// refusal of that field within the Variant at: a bound of the contract the kernel refused against
// the field it checked, and any other reason as emailrender.ErrInvalidContent with it. Nil for nil.
func invalidContent(at, field string, err error) error {
	if err == nil {
		return nil
	}
	if bound, ok := errors.AsType[*validation.RefusalError](err); ok && bound.Field() != "" {
		return bound.On(validation.Nested(at, bound.Field()))
	}
	return emailrender.InvalidContent(validation.Nested(at, field), validation.TextOf(err))
}
