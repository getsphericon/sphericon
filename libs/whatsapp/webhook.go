package whatsapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SignatureHeader is the header of a webhook that carries its signature.
const SignatureHeader = "X-Hub-Signature-256"

var (
	// ErrNotChallenge is a query that is not Meta's verification request.
	ErrNotChallenge = errors.New("whatsapp: not a verification request")
	// ErrVerifyToken is a verification request with another verify token.
	ErrVerifyToken = errors.New("whatsapp: wrong verify token")
)

// Challenge reads the query of the GET request by which Meta verifies a callback address. It returns
// what to answer with status 200, or ErrNotChallenge or ErrVerifyToken. An empty verifyToken
// matches nothing.
func Challenge(query url.Values, verifyToken string) (string, error) {
	if query.Get("hub.mode") != "subscribe" || !query.Has("hub.challenge") {
		return "", ErrNotChallenge
	}
	got := query.Get("hub.verify_token")
	if verifyToken == "" || subtle.ConstantTimeCompare([]byte(got), []byte(verifyToken)) != 1 {
		return "", ErrVerifyToken
	}
	return query.Get("hub.challenge"), nil
}

// VerifySignature reports whether header, the value of SignatureHeader, signs body with the app
// secret. Pass the body as it arrived, before any parsing.
func VerifySignature(body []byte, header, appSecret string) bool {
	digest, ok := strings.CutPrefix(header, "sha256=")
	got, err := hex.DecodeString(digest)
	if !ok || err != nil || appSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// Webhook is the body of a webhook. Meta batches up to 1000 updates and delivers some again, so
// deduplicate by message id and status.
type Webhook struct {
	Object string
	// Changes is empty for an object other than ObjectBusinessAccount.
	Changes []Change
}

// Change is one change of one field. A field other than FieldMessages and FieldUserPreferences has
// only BusinessAccountID and Field set.
type Change struct {
	BusinessAccountID string
	Field             string
	// Err says which parts of the change could not be read. The rest of it is set.
	Err error
	// Number is the business phone number the change is about.
	Number      Metadata
	Contacts    []Contact
	Statuses    []Status
	Messages    []Message
	Preferences []UserPreference
}

// Metadata names a business phone number.
type Metadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

// Contact is the person a change is about. WaID, their phone number without "+", is absent for a
// person whose number Meta withholds; UserID, their business-scoped user id, then identifies them.
type Contact struct {
	WaID         string  `json:"wa_id"`
	UserID       string  `json:"user_id"`
	ParentUserID string  `json:"parent_user_id"`
	Profile      Profile `json:"profile"`
}

// Profile is how a person appears in WhatsApp.
type Profile struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

// Timestamp is a time Meta writes as Unix seconds, in a string or in a number.
type Timestamp struct{ time.Time }

// UnmarshalJSON implements json.Unmarshaler.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		text = string(data)
	}
	seconds, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fmt.Errorf("timestamp: %w", err)
	}
	t.Time = time.Unix(seconds, 0).UTC()
	return nil
}

// The values of Status.Status. Meta may add values.
const (
	MessageSent      = "sent"
	MessageDelivered = "delivered"
	MessageRead      = "read"
	MessagePlayed    = "played"
	MessageFailed    = "failed"
)

// Status is what became of a sent message.
type Status struct {
	// ID is the message id SendTemplate returned.
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	Timestamp Timestamp `json:"timestamp"`
	// RecipientID is the phone number without "+".
	RecipientID string `json:"recipient_id"`
	// RecipientUserID is absent on a failed status of a message sent to a phone number.
	RecipientUserID       string        `json:"recipient_user_id"`
	RecipientParentUserID string        `json:"recipient_parent_user_id"`
	Errors                []StatusError `json:"errors"`
}

// StatusError is why a message failed. Its codes are those of APIError.
type StatusError struct {
	Code    int       `json:"code"`
	Title   string    `json:"title"`
	Message string    `json:"message"`
	Data    ErrorData `json:"error_data"`
}

// ErrorData holds the particulars of a StatusError.
type ErrorData struct {
	Details string `json:"details"`
}

// The values of Message.Type that have a payload here. Meta has more.
const (
	MessageText   = "text"
	MessageButton = "button"
	MessageSystem = "system"
)

// Message is a message a person sent, or a system message about them. The member that Type names is
// set; a message of another type has none.
type Message struct {
	ID string `json:"id"`
	// From is the phone number without "+", absent when Meta withholds it.
	From             string    `json:"from"`
	FromUserID       string    `json:"from_user_id"`
	FromParentUserID string    `json:"from_parent_user_id"`
	Timestamp        Timestamp `json:"timestamp"`
	Type             string    `json:"type"`

	Text   *Text        `json:"text"`
	Button *ButtonReply `json:"button"`
	System *System      `json:"system"`
	// Context is the message this one answers.
	Context *MessageContext `json:"context"`
}

// Text is the body of a text message.
type Text struct {
	Body string `json:"body"`
}

// ButtonReply is a press of a template's quick-reply button.
type ButtonReply struct {
	Payload string `json:"payload"`
	Text    string `json:"text"`
}

// MessageContext names the message that is answered.
type MessageContext struct {
	From string `json:"from"`
	ID   string `json:"id"`
}

// The values of System.Type.
const (
	// UserChangedNumber is a new phone number and, with it, a new user id.
	UserChangedNumber = "user_changed_number"
	// UserChangedUserID is a new user id with no phone number.
	UserChangedUserID = "user_changed_user_id"
)

// System is a change of a person's identifiers.
type System struct {
	Type string `json:"type"`
	Body string `json:"body"`
	// WaID is the new phone number of UserChangedNumber. The old one is the message's From.
	WaID                 string `json:"wa_id"`
	UserID               string `json:"user_id"`
	ParentUserID         string `json:"parent_user_id"`
	PreviousUserID       string `json:"previous_user_id"`
	PreviousParentUserID string `json:"previous_parent_user_id"`
}

// The values of a UserPreference.
const (
	CategoryMarketingMessages = "marketing_messages"
	PreferenceStop            = "stop"
	PreferenceResume          = "resume"
)

// UserPreference is a person's choice in WhatsApp to stop or resume marketing messages.
type UserPreference struct {
	WaID         string    `json:"wa_id"`
	UserID       string    `json:"user_id"`
	ParentUserID string    `json:"parent_user_id"`
	Detail       string    `json:"detail"`
	Category     string    `json:"category"`
	Value        string    `json:"value"`
	Timestamp    Timestamp `json:"timestamp"`
}

type value struct {
	Metadata    json.RawMessage   `json:"metadata"`
	Contacts    []json.RawMessage `json:"contacts"`
	Statuses    []json.RawMessage `json:"statuses"`
	Messages    []json.RawMessage `json:"messages"`
	Preferences []json.RawMessage `json:"user_preferences"`
}

// readItems reads each item on its own, so one that cannot be read does not cost the others.
func readItems[T any](member string, raw []json.RawMessage) ([]T, error) {
	var items []T
	var errs []error
	for i, data := range raw {
		var item T
		if err := json.Unmarshal(data, &item); err != nil {
			errs = append(errs, fmt.Errorf("whatsapp: webhook: %s[%d]: %w", member, i, err))
			continue
		}
		items = append(items, item)
	}
	return items, errors.Join(errs...)
}

// read sets the members of the change from its value and records in Err what could not be read.
func (c *Change) read(data json.RawMessage) {
	var v value
	if err := json.Unmarshal(data, &v); err != nil {
		c.Err = fmt.Errorf("whatsapp: webhook: field %s: %w", c.Field, err)
		return
	}
	var number, contacts, statuses, messages, preferences error
	if len(v.Metadata) > 0 {
		if err := json.Unmarshal(v.Metadata, &c.Number); err != nil {
			number = fmt.Errorf("whatsapp: webhook: metadata: %w", err)
		}
	}
	c.Contacts, contacts = readItems[Contact]("contacts", v.Contacts)
	c.Statuses, statuses = readItems[Status]("statuses", v.Statuses)
	c.Messages, messages = readItems[Message]("messages", v.Messages)
	c.Preferences, preferences = readItems[UserPreference]("user_preferences", v.Preferences)
	c.Err = errors.Join(number, contacts, statuses, messages, preferences)
}

// ParseWebhook reads the body of a webhook. Check its signature first (VerifySignature). Members,
// fields, objects and message types it does not know are not errors. It fails only when the body is
// not Meta's envelope: Meta delivers a refused webhook again for days, with everything in it, so a
// part that cannot be read is reported by its Change.Err beside what could.
func ParseWebhook(body []byte) (Webhook, error) {
	var envelope struct {
		Object string          `json:"object"`
		Entry  json.RawMessage `json:"entry"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return Webhook{}, fmt.Errorf("whatsapp: webhook: %w", err)
	}
	webhook := Webhook{Object: envelope.Object}
	if envelope.Object != ObjectBusinessAccount || len(envelope.Entry) == 0 {
		return webhook, nil
	}
	var entries []struct {
		ID      string `json:"id"`
		Changes []struct {
			Field string          `json:"field"`
			Value json.RawMessage `json:"value"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(envelope.Entry, &entries); err != nil {
		return Webhook{}, fmt.Errorf("whatsapp: webhook: %w", err)
	}
	for _, entry := range entries {
		for _, raw := range entry.Changes {
			change := Change{BusinessAccountID: entry.ID, Field: raw.Field}
			if raw.Field == FieldMessages || raw.Field == FieldUserPreferences {
				change.read(raw.Value)
			}
			webhook.Changes = append(webhook.Changes, change)
		}
	}
	return webhook, nil
}
