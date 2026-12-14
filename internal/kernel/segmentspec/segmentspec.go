// Package segmentspec reads a message of the Segment spec (https://segment.com/docs/connections/spec/),
// the one format Segment and RudderStack both send: `track`, `identify`, `page`, `screen`, `group`
// and `alias`, with `userId`, `anonymousId`, `messageId`, `traits` and `properties` (ADR 0236). It
// holds what the platforms share; what differs between them is the Event source's platform handler's
// (internal/api/sources).
package segmentspec

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The call types of the spec.
const (
	TypeTrack    = "track"
	TypeIdentify = "identify"
	TypePage     = "page"
	TypeScreen   = "screen"
	TypeGroup    = "group"
	TypeAlias    = "alias"
)

// ErrInvalid is a message that can never be valid; the refusal says why, in words for the sender.
var ErrInvalid = validation.Refuse("segmentspec: invalid message", i18n.ErrorsEventRejected)

func refuse(reason string) error { return ErrInvalid.With(reason) }

// Message is one message of the spec. Fields a call type does not use are empty.
type Message struct {
	// Type is the call type, lower-cased ("" is never returned: a message without one is refused).
	Type string
	// MessageID is the platform's id of the message, the Event's client event id.
	MessageID string
	// UserID and AnonymousID name who the message is about; at least one is present.
	UserID, AnonymousID string
	// Event is the action name of a `track`; Name is the name of a `page` or a `screen`.
	Event, Name string
	// Properties and Traits are the message's own, as sent; an identify's Traits are its `traits`
	// when non-empty, else its `context.traits` (ADR 0258).
	Properties, Traits map[string]any
	// Email and Phone are context.traits.email and context.traits.phone, the snapshot of a
	// message's sender.
	Email, Phone string
	// Timestamp is the platform's corrected time, OriginalTimestamp the device's (zero when absent).
	Timestamp, OriginalTimestamp time.Time
	// Raw is the whole body as decoded, numbers kept as json.Number.
	Raw map[string]any
}

// At is the time the message says it happened: its timestamp, else its originalTimestamp, else
// zero (the receipt time, which the caller knows).
func (m Message) At() time.Time {
	if !m.Timestamp.IsZero() {
		return m.Timestamp
	}
	return m.OriginalTimestamp
}

// Parse reads one message. A body that is not a JSON object, a batch, a message without a type and
// one that names no one (neither `userId` nor `anonymousId`) are ErrInvalid.
func Parse(body []byte) (Message, error) {
	var raw map[string]any
	if !json.Valid(body) {
		return Message{}, refuse("the body is not valid JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil || raw == nil {
		return Message{}, refuse("the body is not a JSON object")
	}
	if _, batch := raw["batch"]; batch || text(raw["type"]) == "batch" {
		return Message{}, refuse("a batch body is not accepted: send one message per request")
	}
	m := Message{
		Type:        strings.ToLower(strings.TrimSpace(text(raw["type"]))),
		MessageID:   strings.TrimSpace(text(raw["messageId"])),
		UserID:      strings.TrimSpace(text(raw["userId"])),
		AnonymousID: strings.TrimSpace(text(raw["anonymousId"])),
		Event:       text(raw["event"]),
		Name:        text(raw["name"]),
		Properties:  object(raw["properties"]),
		Traits:      object(raw["traits"]),
		Raw:         raw,
	}
	if m.Type == "" {
		return Message{}, refuse("the message has no type")
	}
	if m.UserID == "" && m.AnonymousID == "" {
		return Message{}, refuse("the message names no one: it needs a userId or an anonymousId")
	}
	contextTraits := object(object(raw["context"])["traits"])
	m.Email, m.Phone = text(contextTraits["email"]), text(contextTraits["phone"])
	if m.Type == TypeIdentify && len(m.Traits) == 0 {
		// ADR 0258: an Identify's traits are its `traits` when non-empty, else its `context.traits`,
		// whole and never merged: RudderStack's SDKs send them only there.
		m.Traits = contextTraits
	}
	var err error
	if m.Timestamp, err = moment(raw, "timestamp"); err != nil {
		return Message{}, err
	}
	if m.OriginalTimestamp, err = moment(raw, "originalTimestamp"); err != nil {
		return Message{}, err
	}
	return m, nil
}

// text is v as the string a JSON string or number says, "" for anything else.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	}
	return ""
}

func object(v any) map[string]any {
	o, _ := v.(map[string]any)
	return o
}

func moment(raw map[string]any, key string) (time.Time, error) {
	s := text(raw[key])
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, refuse(key + " is not an RFC 3339 time")
	}
	return t.UTC(), nil
}

// The actions of a page and a screen view. `page.view` is the one the tracker records for a page
// (packages/analytics trackPageView); `screen.view` is its twin for an app screen.
const (
	ActionPageView   = "page.view"
	ActionScreenView = "screen.view"
)

// Action is the action a message is recorded and shown with: a track's event, ActionPageView for a
// page, ActionScreenView for a screen, and none for the other calls.
func (m Message) Action() string {
	switch m.Type {
	case TypePage:
		return ActionPageView
	case TypeScreen:
		return ActionScreenView
	case TypeTrack:
		return m.Event
	}
	return ""
}
