package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
)

// ReasonContentTooLong fails one Telegram message whose rendered text is over the limit (ADR 0078).
const ReasonContentTooLong = "content_too_long"

// reasonContentEmpty fails a Telegram message whose text renders to nothing, which Telegram refuses.
const reasonContentEmpty = "content_empty"

// TelegramContent is Telegram's Message content (ADR 0078): a text in Telegram's HTML subset with
// Liquid merge tags, an optional image (the text is then its caption), link buttons, whether a
// link in the text unfolds a preview, and an optional unsubscribe button.
type TelegramContent struct {
	Text string
	// ImageURL is an https URL; "" sends a text.
	ImageURL string
	// Buttons are link buttons, one per row.
	Buttons []telegramrender.Button
	// NoLinkPreview turns the link preview off. Negated so that the zero value is the default.
	NoLinkPreview bool
	// UnsubscribeButton is the label of the callback button that is the opt-out, added as the
	// last row after the link buttons; "" adds none.
	UnsubscribeButton string
}

// Channel is Telegram.
func (TelegramContent) Channel() channels.Channel { return channels.Telegram }

// TelegramBots builds the bot a Telegram Integration is, for the Integration a Send route resolved.
// *messaging.Resolver satisfies it.
type TelegramBots interface {
	TelegramBot(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.TelegramBot, error)
}

// telegramChannel is Telegram's part of the Outbound send: the renderer of the text and the adapter
// over the Integration's bot. The Contact's Bindings on the routed Integration are its Destinations.
type telegramChannel struct{ m *Module }

func (c telegramChannel) adapter(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (Adapter, error) {
	if c.m.bots == nil || integ == nil {
		return nil, messaging.ErrNoProvider
	}
	bot, err := c.m.bots.TelegramBot(ctx, s, integ)
	if err != nil {
		return nil, err
	}
	return telegramAdapter{bot: bot}, nil
}

// targets are the Bindings the Contact has on the routed Integration, oldest first: the message goes
// to each chat, each passing Send-eligibility on its own. A Visitor's Binding is no Contact's
// (ADR 0171).
func (telegramChannel) targets(ctx context.Context, s *ent.Scoped, req Request, route Route, _ string) ([]target, error) {
	contactID := req.contactID()
	if contactID == 0 || route.Integration == nil {
		return nil, nil
	}
	rows, err := s.Binding().Query().
		Where(
			binding.IntegrationID(route.Integration.ID),
			binding.ContactID(contactID),
		).
		Order(binding.ByBoundAt(), binding.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("outbound: list bindings: %w", err)
	}
	out := make([]target, len(rows))
	for i, b := range rows {
		// A Telegram Binding always has its chat.
		out[i] = target{dest: b.Destination, chat: lo.FromPtr(b.ChatID)}
	}
	return out, nil
}

// telegramMessage is a rendered Telegram message, as the Bot API takes it.
type telegramMessage struct {
	text              string
	imageURL          string
	buttons           []messaging.TelegramButton
	noLinkPreview     bool
	unsubscribeButton string
}

func telegramContentOf(content Content) (TelegramContent, error) {
	c, ok := content.(TelegramContent)
	if !ok {
		return TelegramContent{}, fmt.Errorf("outbound: %T is no Telegram content", content)
	}
	return c, nil
}

// tracks is the request's Track: a Telegram message's links are always Short tracked links when
// its recipients consent.
func (telegramChannel) tracks(req Request) bool { return req.Track }

// render renders the text for one recipient. A text that does not render, renders to nothing or is
// over the limit once rendered (1024 with an image, 4096 without) is the message's own failure, the
// same on every attempt.
func (c telegramChannel) render(ctx context.Context, s *ent.Scoped, req Request, messageID int64, dest string, ws *ent.Workspace, tracked bool) (any, error) {
	content, err := telegramContentOf(req.Content)
	if err != nil {
		return nil, err
	}
	vars := Bindings(req.Contact, req.Variables)
	start, err := c.m.startLinkBinding(ctx, s, req, messageID, content.Text)
	if err != nil {
		return nil, err
	}
	maps.Copy(vars, start)
	if err := c.m.bindUnsubscribeURL(ctx, s, req, messageID, dest, ws, content.Text, vars); err != nil {
		return nil, err
	}
	text, err := telegramrender.Render(content.Text, vars)
	if err != nil {
		return nil, contentError{err}
	}
	switch n := telegramrender.VisibleLength(text); {
	case n == 0 && content.ImageURL == "":
		return nil, contentError{errors.New(reasonContentEmpty)}
	case n > telegramrender.Limit(content.ImageURL != ""):
		return nil, contentError{errors.New(ReasonContentTooLong)}
	}
	buttons := make([]messaging.TelegramButton, len(content.Buttons))
	for i, b := range content.Buttons {
		buttons[i] = messaging.TelegramButton{Label: b.Label, URL: b.URL}
	}
	// Every link of the text and every button URL becomes a short tracked link (ADR 0083) when the
	// message is tracked; untracked, a nil set keeps them as written (ADR 0120). It runs last, so
	// the lengths above are those of what the person reads: a link's href counts for none.
	var links *shortLinks
	if tracked {
		unsub, _ := vars[unsubscribeURLTag].(string)
		if links, err = c.m.shortLinksFor(ctx, s, messageID, unsub); err != nil {
			return nil, err
		}
	}
	if text, err = links.text(ctx, text); err != nil {
		return nil, err
	}
	if buttons, err = links.buttons(ctx, buttons); err != nil {
		return nil, err
	}
	return telegramMessage{text: text, imageURL: content.ImageURL, buttons: buttons, noLinkPreview: content.NoLinkPreview, unsubscribeButton: content.UnsubscribeButton}, nil
}

// unsubscribeURLTag is the merge tag that renders the message's source-scoped unsubscribe link.
const unsubscribeURLTag = "unsubscribe_url"

// bindUnsubscribeURL binds `unsubscribe_url` when the text uses it: a link that opts the message's
// Destination (a Telegram user id, a phone number) out on the message's Channel only (ADR 0078): of
// the message's source on Telegram, of everything on SMS, where every opt-out is Channel-wide (ADR
// 0077). A send with no source has nothing to unsubscribe from, so the tag renders empty there.
func (m *Module) bindUnsubscribeURL(ctx context.Context, s *ent.Scoped, req Request, messageID int64, dest string, ws *ent.Workspace, text string, vars map[string]any) error {
	if !strings.Contains(text, unsubscribeURLTag) {
		return nil
	}
	vars[unsubscribeURLTag] = ""
	if req.source().IsZero() || m.tracker == nil {
		return nil
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return err
	}
	source, onChannel := req.source(), req.Channel()
	switch onChannel {
	case channels.SMS:
		source = sendingsource.Everything()
	case channels.Email, channels.Telegram: // Keep the sending source for the link.
	}
	url, err := tr.UnsubscribeURL(linktarget.Unsubscribe{
		Channel:           onChannel,
		Source:            source,
		Destination:       dest,
		WorkspaceID:       ws.ID,
		ContactID:         req.contactID(),
		BroadcastID:       req.broadcastID(),
		OutboundMessageID: messageID,
	})
	if err != nil {
		return contentError{fmt.Errorf("unsubscribe url: %w", err)}
	}
	vars[unsubscribeURLTag] = url
	return nil
}

// telegramAdapter is Telegram's provider adapter over the bot of the routed Integration.
type telegramAdapter struct{ bot messaging.TelegramBot }

// DeliversOutside: a bot's messages reach Telegram.
func (telegramAdapter) DeliversOutside() bool { return true }

func (telegramAdapter) prepare(_ context.Context, _ *ent.Scoped, content Content) (sendAs, holdreason.Reason, error) {
	if _, err := telegramContentOf(content); err != nil {
		return sendAs{}, "", err
	}
	return sendAs{}, "", nil
}

// send calls sendPhoto (an image) or sendMessage for the target's chat. The receipt carries the id Telegram gave the
// message in that chat, which is how a press on its unsubscribe button finds the message again.
func (a telegramAdapter) send(ctx context.Context, _ sendAs, msg any, to target, _ messaging.Origin) (messaging.Receipt, error) {
	m, ok := msg.(telegramMessage)
	if !ok {
		return messaging.Receipt{}, fmt.Errorf("outbound: %T is no Telegram message", msg)
	}
	sent, err := a.bot.SendMessage(ctx, messaging.TelegramMessage{
		ChatID: to.chat, Text: m.text, ImageURL: m.imageURL, Buttons: m.buttons, NoLinkPreview: m.noLinkPreview,
		UnsubscribeButton: m.unsubscribeButton,
	})
	if err != nil {
		return messaging.Receipt{}, err
	}
	return messaging.Receipt{MessageID: strconv.FormatInt(sent.MessageID, 10)}, nil
}

// classify is classifyTelegram.
func (telegramAdapter) classify(err error) error { return classifyTelegram(err) }

// classifyTelegram sorts a refusal of the Bot API by whom it concerns (ADR 0079), reading the code
// and the description together. A 401 is the bot's (a Hold), a 429 the rate (a Deferral of at least
// retry_after), a deactivated user or a missing chat the chat's (the Binding goes), any other 403 the chat's too
// (it is refused for that chat only), any other 400 the message's own (it fails with Telegram's
// description). A 403 for a block is the person's opt-out (optedOutError), for the send to record.
// Anything else, a network error or a 5xx included, is left as it came: a retryable error.
func classifyTelegram(err error) error {
	te, ok := errors.AsType[*messaging.TelegramError](err)
	if !ok {
		return err
	}
	desc := strings.ToLower(te.Description)
	switch {
	case te.Code == http.StatusUnauthorized:
		return holdError{reason: holdreason.ProviderRefused}
	case te.Code == http.StatusTooManyRequests:
		return deferError{wait: max(te.RetryAfter, DeferralBackoff), err: err}
	case te.Code == http.StatusForbidden && strings.Contains(desc, "user is deactivated"),
		te.Code == http.StatusBadRequest && strings.Contains(desc, "chat not found"):
		return unreachableError{err}
	case te.Blocked():
		return optedOutError{err}
	case te.Code == http.StatusForbidden:
		return chatRefusedError{te.Description}
	case te.Code == http.StatusBadRequest:
		return contentError{errors.New(te.Description)}
	default:
		return err
	}
}

// unreachable removes the Binding of a chat Telegram no longer reaches, and records telegram.unbound:
// the chat is no Destination any more.
func (c telegramChannel) unreachable(ctx context.Context, s *ent.Scoped, _ events.Publisher, integ *ent.Integration, _ Request, to target, messageID int64) (skipreason.Reason, error) {
	gone := bindings.Removal{Destination: to.dest, DedupKey: fmt.Sprintf("%s:gone:%d:%s", systemevent.TelegramUnbound, messageID, to.dest)}
	if err := c.m.chats.Remove(ctx, s, integ.ID, gone); err != nil {
		return "", err
	}
	return skipreason.NoDestination, nil
}

// optedOut records that the user of the target blocked the bot: the same Channel-wide opt-out and
// telegram.unsubscribed as the update Telegram sends for it (ADR 0077), attributed to the message
// that found out.
func (telegramChannel) optedOut(ctx context.Context, s *ent.Scoped, pub events.Publisher, integ *ent.Integration, msg *ent.OutboundMessage, to target, now time.Time) error {
	var integrationID int64
	if integ != nil {
		integrationID = integ.ID
	}
	contactID, err := contactlock.New().Referenced(ctx, s, lo.FromPtr(msg.ContactID))
	if err != nil {
		return err
	}
	return pub.Publish(ctx, &events.TelegramStopObserved{
		WorkspaceID: s.WorkspaceID(),
		Destination: to.dest, IntegrationID: integrationID, Via: events.UnsubscribedByBlock,
		OutboundMessageID: msg.ID, ContactID: contactID, BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID),
		ObservedAt: now, DedupID: fmt.Sprintf("telegram:%d:send:%d:%s", integrationID, msg.ID, to.dest),
	})
}

// publishSent publishes telegram.sent, with the Broadcast or Automation the message came from.
func (telegramAdapter) publishSent(ctx context.Context, pub events.Publisher, f sentFact) error {
	e := &events.TelegramSent{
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
		DedupID:           fmt.Sprintf("%s:%d", systemevent.TelegramSent, f.messageID),
	}
	return pub.Publish(ctx, e)
}

// TelegramPreview is a Telegram message's text rendered for a sample Contact.
type TelegramPreview struct{ Text string }

// PreviewTelegram renders text for the sample Contact of a Test send, as a send renders it, for the
// editor's Preview (ADR 0210): the text with its merge tags, filters and conditions evaluated, each
// value escaped for Telegram's HTML, and its links as written. The unsubscribe and start links are
// placeholders, which issue nothing. It stores and sends nothing. A text that does not render is
// emailrender.ErrInvalidContent on `text`.
func (m *Module) PreviewTelegram(text string) (TelegramPreview, error) {
	vars := testVariables(testSampleEmail)
	vars[unsubscribeURLTag] = sampleUnsubscribeURL
	vars[StartLinkTag] = PreviewStartLink
	rendered, err := telegramrender.Render(text, vars)
	if err != nil {
		return TelegramPreview{}, emailrender.InvalidContent("text", err.Error())
	}
	return TelegramPreview{Text: rendered}, nil
}
