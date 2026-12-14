package broadcasts

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// ContentInput is what a new Broadcast says, in the shape of its Channel (ADR 0078). Its Channel
// is the Broadcast's, fixed from then on (ADR 0080). Each Channel a Broadcast is sent on has its
// own input in this package: EmailContentInput is email's, TelegramContentInput Telegram's,
// SMSContentInput SMS's.
type ContentInput interface {
	Channel() channels.Channel
	// create checks the content and sets it on the new Broadcast q.
	create(ctx context.Context, m *Module, s *ent.Scoped, q *ent.BroadcastScopedCreate) error
}

// ContentPatch is an edit of a draft's content, in the shape of the draft's Channel: a patch of
// another Channel's content is ErrChannelFixed. EmailContentPatch is email's.
type ContentPatch interface {
	Channel() channels.Channel
	// update checks the edit of the draft cur and sets it on u.
	update(ctx context.Context, m *Module, s *ent.Scoped, cur *ent.Broadcast, u *ent.BroadcastScopedUpdateOne) error
}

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

// create renders the body from the content (emailrender.Build), which refuses a document or style
// that does not fit the Email blocks with every reason, stores both and refuses a From that is not
// on a verified Sending domain.
func (c EmailContentInput) create(ctx context.Context, m *Module, s *ent.Scoped, q *ent.BroadcastScopedCreate) error {
	style, err := m.kits.StyleOr(ctx, s, c.Style)
	if err != nil {
		return err
	}
	written := emailrender.Written{Subject: c.Subject, PreviewText: c.PreviewText, Style: style, Doc: c.Doc}
	body, err := build(written)
	if err != nil {
		return err
	}
	var fromEmail *emailaddress.Address
	if setsFrom(c.FromEmail, nil) {
		from, err := checkFrom(ctx, s, *c.FromEmail)
		if err != nil {
			return err
		}
		fromEmail = &from
	}
	// An email Broadcast reads neither link setting: both stay on, as a Telegram or SMS draft starts.
	q.SetLinkPreview(true).SetLinkTracking(true)
	q.SetSubject(lo.FromPtr(c.Subject)).
		SetPreviewText(c.PreviewText).
		SetStyle(&style).
		SetBody(body).
		SetNillableFromName(c.FromName).
		SetNillableFromEmail(fromEmail)
	if len(c.Doc) > 0 {
		q.SetDoc(c.Doc)
	}
	return nil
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
func (c EmailContentPatch) update(ctx context.Context, _ *Module, s *ent.Scoped, cur *ent.Broadcast, u *ent.BroadcastScopedUpdateOne) error {
	content := emailrender.ContentPatch{Subject: c.Subject, PreviewText: c.PreviewText, Style: c.Style, Doc: c.Doc}
	if content.Changes() {
		written := content.Over(emailrender.Written{
			Subject:     cur.Subject,
			PreviewText: lo.FromPtr(cur.PreviewText),
			Style:       lo.FromPtr(cur.Style),
			Doc:         cur.Doc,
		})
		body, err := build(written)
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
		if setsFrom(&from, cur.FromEmail) {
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
	fromEmail.Apply(u.SetFromEmail, u.ClearFromEmail)
	return nil
}

// build is the body of the content (emailrender.Build), a refusal of its document or style naming
// each field under the request's `content`, where a Broadcast's write holds them.
func build(w emailrender.Written) (string, error) {
	body, err := emailrender.Build(w)
	refused, ok := errors.AsType[*validation.FieldsError](err)
	if !ok {
		return body, err
	}
	return "", refused.Under(fieldname.Content)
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

// create stores the content. A text whose Liquid does not render, an image that is no https URL,
// too many buttons or a button without a label or an http(s) URL are refused; the text's length is
// checked at Schedule, not here, so a draft can be written past the limit and cut down.
func (c TelegramContentInput) create(_ context.Context, _ *Module, _ *ent.Scoped, q *ent.BroadcastScopedCreate) error {
	content := outboundmessages.TelegramContent{
		Text: lo.FromPtr(c.Text), ImageURL: lo.FromPtr(c.ImageURL), Buttons: lo.FromPtr(c.Buttons), UnsubscribeButton: lo.FromPtr(c.UnsubscribeButton),
	}
	if err := checkContent(content, 0); err != nil {
		return err
	}
	q.SetText(lo.FromPtr(c.Text))
	if image := strings.TrimSpace(lo.FromPtr(c.ImageURL)); image != "" {
		q.SetImageURL(image)
	}
	q.SetButtons(lo.FromPtr(c.Buttons))
	q.SetLinkPreview(lo.FromPtrOr(c.LinkPreview, true)).SetLinkTracking(true) // a Telegram Broadcast reads no link tracking
	if label := strings.TrimSpace(lo.FromPtr(c.UnsubscribeButton)); label != "" {
		q.SetUnsubscribeButton(label)
	}
	return nil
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

func (c TelegramContentPatch) update(_ context.Context, _ *Module, _ *ent.Scoped, _ *ent.Broadcast, u *ent.BroadcastScopedUpdateOne) error {
	// The parts the edit leaves out are empty here, and an empty part is none: only what it writes
	// is checked.
	text, _ := c.Text.Get()
	image, _ := c.ImageURL.Get()
	buttons, _ := c.Buttons.Get()
	unsubscribe, _ := c.UnsubscribeButton.Get()
	content := outboundmessages.TelegramContent{Text: text, ImageURL: image, Buttons: buttons, UnsubscribeButton: unsubscribe}
	if err := checkContent(content, 0); err != nil {
		return err
	}
	c.Text.ApplySet(u.SetText)
	blankToClear(c.ImageURL).Apply(func(v string) *ent.BroadcastScopedUpdateOne { return u.SetImageURL(strings.TrimSpace(v)) }, u.ClearImageURL)
	c.Buttons.ApplySet(u.SetButtons)
	c.LinkPreview.ApplySet(u.SetLinkPreview)
	blankToClear(c.UnsubscribeButton).Apply(func(v string) *ent.BroadcastScopedUpdateOne { return u.SetUnsubscribeButton(strings.TrimSpace(v)) }, u.ClearUnsubscribeButton)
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

// create stores the content. A text whose Liquid does not render, or longer than the provider sends, is
// refused; a blank one is refused at Schedule, not here, so a draft can be saved before it is
// written.
func (c SMSContentInput) create(ctx context.Context, m *Module, s *ent.Scoped, q *ent.BroadcastScopedCreate) error {
	tracked := lo.FromPtrOr(c.LinkTracking, true)
	if c.Text != nil {
		if err := m.checkSMS(ctx, s, *c.Text, tracked); err != nil {
			return err
		}
	}
	q.SetText(lo.FromPtr(c.Text)).SetLinkTracking(tracked).SetLinkPreview(true) // an SMS Broadcast reads no link preview
	return nil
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
func (c SMSContentPatch) update(ctx context.Context, m *Module, s *ent.Scoped, cur *ent.Broadcast, u *ent.BroadcastScopedUpdateOne) error {
	text, textSet := c.Text.Get()
	tracked, trackingSet := c.LinkTracking.Get()
	if textSet || trackingSet {
		if !textSet {
			text = lo.FromPtr(cur.Text)
		}
		if !trackingSet {
			tracked = cur.LinkTracking
		}
		if err := m.checkSMS(ctx, s, text, tracked); err != nil {
			return err
		}
	}
	c.Text.ApplySet(u.SetText)
	c.LinkTracking.ApplySet(u.SetLinkTracking)
	return nil
}

// checkSMS refuses the text as an SMS step's save does (Content.Check): its links counted as the
// Workspace's short links when tracked, as written when not.
func (m *Module) checkSMS(ctx context.Context, s *ent.Scoped, text string, tracked bool) error {
	linkLength := 0
	if tracked {
		var err error
		if linkLength, err = m.out.ShortLinkLength(ctx, s); err != nil {
			return err
		}
	}
	return checkContent(outboundmessages.SMSContent{Text: text, NoLinkTracking: !tracked}, linkLength)
}

// blankToClear turns a write of a blank text into a clear: an optional text column holds no blank.
func blankToClear(f patch.Field[string]) patch.Field[string] {
	if v, ok := f.Get(); ok && strings.TrimSpace(v) == "" {
		return patch.Clear[string]()
	}
	return f
}

// checkContent refuses the parts of the content its own check refuses (Content.Check), every
// refused part against its field in one form (validation.Fields). A bound of the contract is the
// kernel's refusal as it is; any other reason is content that cannot render (invalidContent).
func checkContent(content outboundmessages.Content, linkLength int) error {
	parts := outboundmessages.Parts(content.Check(linkLength))
	refusals := lo.Map(parts, func(p *outboundmessages.PartError, _ int) error { return invalidContent(p.Field, p.Err) })
	return contentLabels.Fields(refusals...)
}

// contentLabels word the fields of a message's content, a refusal of several of which names them.
var contentLabels = validation.Labels{
	validation.Nested(fieldname.Content, fieldname.Text):              i18n.FieldsMessageText,
	validation.Nested(fieldname.Content, fieldname.ImageURL):          i18n.FieldsImage,
	validation.Nested(fieldname.Content, fieldname.Buttons):           i18n.FieldsButtons,
	validation.Nested(fieldname.Content, fieldname.UnsubscribeButton): i18n.FieldsUnsubscribeButton,
}

// invalidContent is err, a reason the field of the content named field cannot be stored, as a
// refusal of that field within the request's `content`: a bound of the contract the kernel refused
// against the field it checked, and any other reason as emailrender.ErrInvalidContent with it. Nil
// for nil.
func invalidContent(field string, err error) error {
	if err == nil {
		return nil
	}
	if bound, ok := errors.AsType[*validation.RefusalError](err); ok && bound.Field() != "" {
		return bound.On(validation.Nested(fieldname.Content, bound.Field()))
	}
	return emailrender.InvalidContent(validation.Nested(fieldname.Content, field), err.Error())
}
