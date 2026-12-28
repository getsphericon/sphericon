package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/getsphericon/sphericon/internal/kernel/validation"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// ReasonContentTooLong fails one Telegram message whose rendered text is over the limit (ADR 0078).
const ReasonContentTooLong = messagefailure.ContentTooLong

// TelegramContent is Telegram's Message content (ADR 0078): a text in Telegram's HTML subset with
// Liquid merge tags, an optional image (the text is then its caption), link buttons, whether a
// link in the text unfolds a preview, and an optional unsubscribe button.
type TelegramContent struct {
	Text string
	// ImageURL is an https URL; "" sends a text.
	ImageURL string
	// Buttons are link buttons, one per row.
	Buttons []telegram.Button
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

func (telegramChannel) adapter(ctx context.Context, s *ent.Scoped, routes *Routing, integ *ent.Integration) (Adapter, error) {
	if routes.bots == nil {
		return nil, messaging.ErrNoProvider
	}
	bot, err := routes.bots.TelegramBot(ctx, s, integ)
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
	if contactID == 0 {
		return nil, nil
	}
	query := s.Binding().Query().
		Where(
			binding.IntegrationID(route.Integration.ID),
			binding.ContactID(contactID),
		).
		Order(binding.ByBoundAt(), binding.ByID())
	if req.Kind() == messagekind.Preference {
		query.Where(binding.DestinationEQ(req.Destination)).Limit(1)
	}
	rows, err := query.All(ctx)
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
func (c telegramChannel) render(ctx context.Context, s *ent.Scoped, in rendering, tracked bool) (any, error) {
	req, messageID := in.req, in.messageID
	if req.Kind() == messagekind.Preference {
		return c.m.renderPreferenceTelegram(ctx, s, in)
	}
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
	tr, err := c.m.linkTracker(ctx, s, in, content.Text, tracked)
	if err != nil {
		return nil, err
	}
	if err := bindUnsubscribeURL(in, tr, content.Text, vars); err != nil {
		return nil, err
	}
	text, err := telegramrender.Render(content.Text, vars)
	if err != nil {
		return nil, contentError{err}
	}
	switch n := telegramrender.VisibleLength(text); {
	case n == 0 && content.ImageURL == "":
		return nil, contentError{messagefailure.Cause(messagefailure.ContentEmpty)}
	case n > telegramrender.Limit(content.ImageURL != ""):
		return nil, contentError{messagefailure.Cause(messagefailure.ContentTooLong)}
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
		unsub, _ := vars[emailrender.UnsubscribeURLTag].(string)
		links = shortLinksOn(s, tr, messageID, unsub)
	}
	if text, err = links.text(ctx, text); err != nil {
		return nil, err
	}
	if buttons, err = links.buttons(ctx, buttons); err != nil {
		return nil, err
	}
	return telegramMessage{text: text, imageURL: content.ImageURL, buttons: buttons, noLinkPreview: content.NoLinkPreview, unsubscribeButton: content.UnsubscribeButton}, nil
}

// linkTracker is the Tracker the links of one Telegram or SMS message are built on, resolved once
// so that they all land on one host: nil when neither tracking nor the text's `unsubscribe_url`
// needs one, or the Instance has none.
func (m *Links) linkTracker(ctx context.Context, s *ent.Scoped, in rendering, text string, tracked bool) (*messagetoken.Tracker, error) {
	unsubscribes := !in.req.source().IsZero() && emailrender.UsedFooterTags(text).Unsubscribe
	if m.tracker == nil || !tracked && !unsubscribes {
		return nil, nil
	}
	return m.trackerFor(ctx, s)
}

// bindUnsubscribeURL binds `unsubscribe_url` when the text uses it: a link that opts the message's
// Destination (a Telegram user id, a phone number) out on the message's Channel only (ADR 0078): of
// the message's source on Telegram, of everything on SMS, where every opt-out is Channel-wide (ADR
// 0077). A send with no source has nothing to unsubscribe from, so the tag renders empty there, as
// it does without a Tracker (tr nil).
func bindUnsubscribeURL(in rendering, tr *messagetoken.Tracker, text string, vars map[string]any) error {
	if !emailrender.UsedFooterTags(text).Unsubscribe {
		return nil
	}
	vars[emailrender.UnsubscribeURLTag] = ""
	if in.req.source().IsZero() || tr == nil {
		return nil
	}
	url, err := linksOf(in).unsubscribeURL(tr)
	if err != nil {
		return contentError{fmt.Errorf("unsubscribe url: %w", err)}
	}
	vars[emailrender.UnsubscribeURLTag] = url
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

// classify sorts a refusal of the Bot API by whom it concerns (ADR 0079), reading the code
// and the description together. A 401 is the bot's (a Hold), a 429 the rate (a Deferral of at least
// retry_after), a deactivated user or a missing chat the chat's (the Binding goes), any other 403 the chat's too
// (it is refused for that chat only), any other 400 the message's own (it fails with Telegram's
// description). A 403 for a block is the person's opt-out (optedOutError), for the send to record.
// An account the executor refused is held like a 401. Anything else is left as it came: a Provider
// that does not answer is a Deferral on every Channel, a 5xx a retryable error.
func (telegramAdapter) classify(err error) error {
	if messaging.AccountRefused(err) {
		return fmt.Errorf("%w: %w", holdError{reason: holdreason.ProviderRefused}, err)
	}
	te, ok := errors.AsType[*messaging.TelegramError](err)
	if !ok {
		return err
	}
	switch {
	case te.Code == http.StatusUnauthorized:
		return holdError{reason: holdreason.ProviderRefused}
	case te.Code == http.StatusTooManyRequests:
		return deferError{wait: providerexecutor.Wait(te.RetryAfter), err: err}
	case te.Unreachable():
		return unreachableError{err}
	case te.Blocked():
		return optedOutError{err}
	case te.Code == http.StatusForbidden:
		return chatRefusedError{te.Reason()}
	case te.Code == http.StatusBadRequest:
		return contentError{errors.New(te.Reason())}
	default:
		return err
	}
}

// unreachable removes the Binding of a chat Telegram no longer reaches, and records telegram.unbound:
// the chat is no Destination any more.
func (c telegramChannel) unreachable(ctx context.Context, s *ent.Scoped, call *send, to target, messageID int64) (skipreason.Reason, error) {
	gone := bindings.Removal{Destination: to.dest, DedupKey: fmt.Sprintf("%s:gone:%d:%s", systemevent.TelegramUnbound, messageID, to.dest)}
	if err := c.m.chats.Remove(ctx, s, call.g.route.Integration.ID, gone); err != nil {
		return "", err
	}
	return skipreason.NoDestination, nil
}

// optedOut records that the user of the target blocked the bot: the same Channel-wide opt-out and
// telegram.unsubscribed as the update Telegram sends for it (ADR 0077), attributed to the message
// that found out.
func (c telegramChannel) optedOut(ctx context.Context, s *ent.Scoped, integrationID int64, stop stopObservation) error {
	msg, to := stop.msg, stop.to
	contactID, err := contactlock.New().Referenced(ctx, s, lo.FromPtr(msg.ContactID))
	if err != nil {
		return err
	}
	return c.m.bus.PublishIn(ctx, s, &sendingevents.TelegramStopObserved{
		WorkspaceID: s.WorkspaceID(),
		Destination: to.dest, IntegrationID: integrationID, Via: events.UnsubscribedByBlock,
		OutboundMessageID: msg.ID, ContactID: contactID, BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID),
		ObservedAt: stop.at, DedupID: fmt.Sprintf("telegram:%d:send:%d:%s", integrationID, msg.ID, to.dest),
	})
}

// TelegramPreview is a Telegram message's text rendered for a sample Contact.
type TelegramPreview struct{ Text string }

// PreviewTelegram renders text for the sample Contact of a Test send, as a send renders it, for the
// editor's Preview (ADR 0210): the text with its merge tags, filters and conditions evaluated, each
// value escaped for Telegram's HTML, and its links as written. The unsubscribe and start links are
// placeholders, which issue nothing. It stores and sends nothing. A text that does not render is
// emailrender.ErrInvalidContent on `text`.
func (m *Module) PreviewTelegram(text string) (TelegramPreview, error) {
	vars := previewVariables()
	vars[StartLinkTag] = PreviewStartLink
	rendered, err := telegramrender.Render(text, vars)
	if err != nil {
		return TelegramPreview{}, emailrender.InvalidContent("text", validation.TextOf(err))
	}
	return TelegramPreview{Text: rendered}, nil
}

// callsChunk bounds the contacts of one Binding count, so a large audience fits a statement's bind
// parameters.
const callsChunk = 1000

// CallsPerContactInput is the send CallsPerContact counts the calls of: the Channel, the Route and
// the Contacts it goes to.
type CallsPerContactInput struct {
	Channel    channels.Channel
	Route      Route
	ContactIDs []int64
}

// CallsPerContact is how many calls to the provider a send to each of in.ContactIDs makes through
// in.Route on in.Channel, in their order: the Provider limit counts calls, not messages. On email and SMS it
// is one; on Telegram one per Binding the Contact has on the routed Integration (targets). A
// Binding that turns out ineligible at send time still counts, so the estimate errs on the slow
// side. It is at least one: a Contact with no Binding left makes none, but is still paced.
func (m *Module) CallsPerContact(ctx context.Context, s *ent.Scoped, in CallsPerContactInput) ([]int, error) {
	ch, route, contactIDs := in.Channel, in.Route, in.ContactIDs
	calls := make([]int, len(contactIDs))
	for i := range calls {
		calls[i] = 1
	}
	switch ch {
	case channels.Telegram:
		if route.Integration == nil || len(contactIDs) == 0 {
			return calls, nil
		}
	case channels.Email, channels.SMS, channels.WhatsApp: // Each contact accounts for one call.
		return calls, nil
	}
	bound := make(map[int64]int, len(contactIDs))
	for chunk := range slices.Chunk(contactIDs, callsChunk) {
		var rows []struct {
			ContactID int64 `json:"contact_id"`
			Count     int   `json:"count"`
		}
		err := s.Binding().Query().
			Where(binding.IntegrationID(route.Integration.ID), binding.ContactIDIn(chunk...)).
			GroupBy(binding.FieldContactID).
			Aggregate(ent.Count()).
			Scan(ctx, &rows)
		if err != nil {
			return nil, fmt.Errorf("outbound: count bindings: %w", err)
		}
		for _, row := range rows {
			bound[row.ContactID] = row.Count
		}
	}
	for i, id := range contactIDs {
		calls[i] = max(1, bound[id])
	}
	return calls, nil
}
