// Package telegram is the Inbound adapter of a Telegram bot (ADR 0254, ADR 0076): the updates the
// bot's webhook posts, authenticated by the secret token sphericon generated and registered with
// setWebhook, as the facts the core reads. A text message in a private chat and a press on a button
// under one of the bot's messages are Inbound messages; the bot being blocked or unblocked in a
// private chat is a Reachability change. Groups, channels and every other update kind yield nothing.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// secretHeader is the header Telegram sends the setWebhook secret_token back in with every update
// (Bot API, setWebhook).
const secretHeader = "X-Telegram-Bot-Api-Secret-Token"

// Adapter reads a Telegram bot's updates.
type Adapter struct{}

// New builds the adapter.
func New() *Adapter { return &Adapter{} }

// Reporting says Telegram reports no deliveries or complaints.
func (*Adapter) Reporting(inbound.TelegramSettings) inbound.Reporting { return inbound.Reporting{} }

// Handle verifies the secret token before anything is read, then reads the update.
func (*Adapter) Handle(_ context.Context, in inbound.Input, s inbound.TelegramSettings) (inbound.Result, error) {
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	if err := verifyToken(in.Request, s.Secret.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	update, err := parse(in.Request.Body)
	if err != nil {
		return inbound.Result{}, err
	}
	id, err := updateID(update)
	if err != nil {
		return inbound.Result{}, err
	}
	var b inbound.Builder
	if m, ok := message(id, update); ok {
		if err := b.Message(m); err != nil {
			return inbound.Result{}, err
		}
	}
	if m, ok := button(id, update); ok {
		if err := b.Message(m); err != nil {
			return inbound.Result{}, err
		}
	}
	if c, ok := membership(id, update); ok {
		if err := b.Reachability(c); err != nil {
			return inbound.Result{}, err
		}
	}
	return b.Result(), nil
}

// verifyToken checks the secret token the request carries against the ones the bot is registered
// with, in constant time.
func verifyToken(req inbound.Request, secrets []string) error {
	if len(secrets) == 0 {
		return inbound.ErrNoSecret
	}
	token := req.Header.Get(secretHeader)
	if token == "" {
		return fmt.Errorf("header %s is missing", secretHeader)
	}
	if !inbound.AnyEqual(secrets, token) {
		return errors.New("token does not match")
	}
	return nil
}

type object = map[string]any

// parse reads the body as one JSON object; integers survive exactly.
func parse(body []byte) (object, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("%w: body is not JSON: %w", inbound.ErrMalformed, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: body has data after the JSON value", inbound.ErrMalformed)
	}
	update, ok := v.(object)
	if !ok {
		return nil, fmt.Errorf("%w: telegram update is not an object", inbound.ErrMalformed)
	}
	return update, nil
}

// updateID is the update's identity, checked before any fact is made of it so that a missing id
// never becomes a made-up one: a nonnegative integer.
func updateID(update object) (string, error) {
	number, ok := update["update_id"].(json.Number)
	if !ok {
		return "", fmt.Errorf("%w: telegram update_id is not an integer", inbound.ErrMalformed)
	}
	id, err := number.Int64()
	if err != nil || id < 0 {
		return "", fmt.Errorf("%w: telegram update_id is not a nonnegative integer", inbound.ErrMalformed)
	}
	return strconv.FormatInt(id, 10), nil
}

// message is a text a person wrote to the bot in a private chat. The Destination is the sender's
// user id; the chat id is kept apart, since a private chat's id is not promised to equal it.
func message(id string, update object) (inbound.InboundMessage, bool) {
	m, ok := update["message"].(object)
	if !ok || !private(m["chat"]) {
		return inbound.InboundMessage{}, false
	}
	text, ok := m["text"].(string)
	from := sender(m["from"])
	if !ok || from == "" {
		return inbound.InboundMessage{}, false
	}
	return inbound.InboundMessage{
		ID: id, Channel: inbound.Channel("telegram"), Destination: from, ChatID: idOf(chatOf(m)["id"]),
		MessageID: idOf(m["message_id"]), Text: text, OccurredAt: seconds(m["date"]),
	}, true
}

// button is a press on a button under one of the bot's messages: the payload is the button's data,
// the message id the one pressed on and the callback id the query to answer. It has no time of its
// own (the message's date is when the pressed message was sent), so it is ordered by when it was
// received (ADR 0154).
func button(id string, update object) (inbound.InboundMessage, bool) {
	q, ok := update["callback_query"].(object)
	if !ok {
		return inbound.InboundMessage{}, false
	}
	m, ok := q["message"].(object)
	data, isText := q["data"].(string)
	from, callback := sender(q["from"]), idOf(q["id"])
	if !ok || !private(m["chat"]) || !isText || from == "" || callback == "" {
		return inbound.InboundMessage{}, false
	}
	return inbound.InboundMessage{
		ID: id, Channel: inbound.Channel("telegram"), Destination: from, ChatID: idOf(chatOf(m)["id"]),
		MessageID: idOf(m["message_id"]), Payload: data, CallbackID: callback,
	}, true
}

// membership is the bot's status in a private chat changing: `member` means the person started or
// unblocked the bot, `kicked` or `left` that they blocked it.
func membership(id string, update object) (inbound.ReachabilityChange, bool) {
	c, ok := update["my_chat_member"].(object)
	if !ok || !private(c["chat"]) {
		return inbound.ReachabilityChange{}, false
	}
	from := sender(c["from"])
	next, _ := c["new_chat_member"].(object)
	status, _ := next["status"].(string)
	if from == "" || (status != "member" && status != "kicked" && status != "left") {
		return inbound.ReachabilityChange{}, false
	}
	change := inbound.ReachabilityChange{ID: id, Destination: from, Reachable: status == "member", OccurredAt: seconds(c["date"])}
	if !change.Reachable {
		change.Reason = inbound.Blocked
	}
	return change, true
}

func chatOf(m object) object {
	chat, _ := m["chat"].(object)
	return chat
}

func private(chat any) bool {
	c, _ := chat.(object)
	kind, _ := c["type"].(string)
	return kind == "private"
}

// sender is the user id of a `from`, "" when it names none.
func sender(from any) string {
	f, _ := from.(object)
	return idOf(f["id"])
}

// idOf is a provider id as the string it is kept as: Telegram sends numbers, and a string is taken
// as it is. Anything else names no id.
func idOf(v any) string {
	switch v := v.(type) {
	case json.Number:
		return v.String()
	case string:
		return v
	}
	return ""
}

// seconds is a Unix time in seconds as a time, zero when the update has none.
func seconds(v any) time.Time {
	n, ok := v.(json.Number)
	if !ok {
		return time.Time{}
	}
	f, err := n.Float64()
	if err != nil || f < 0 || f > 1<<40 {
		return time.Time{}
	}
	return time.Unix(int64(f), 0).UTC()
}
