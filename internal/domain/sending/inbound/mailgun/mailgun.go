// Package mailgun is the Inbound adapter of Mailgun (ADR 0254): the delivered, failed, rejected
// and complained event webhooks, signed with the account's webhook signing key, as the facts the
// core reads.
//
// The body is {"signature": {timestamp, token, signature}, "event-data": {...}}. The signature is
// the hex HMAC-SHA256 of the timestamp followed by the token, keyed with the signing key. There is
// no timestamp tolerance: Mailgun retries for hours and a replay of a genuine event is idempotent
// (it dedupes on the event id). The body is parsed under the body limit, verified, and only then is
// the event read.
//
// Mailgun events and what they become:
//
//	delivered         delivery.
//	failed permanent  hard bounce; except when the reason names a suppression list (suppress-bounce,
//	                  suppress-unsubscribe, suppress-complaint) Mailgun refused to attempt the
//	                  message: that is a drop.
//	failed temporary  delay: Mailgun keeps retrying, and the final outcome arrives as a later
//	                  permanent failure or a delivered event.
//	rejected          drop (the reason is reject.reason).
//	complained        complaint (no severity).
//
// Everything else (accepted, opened, clicked, unsubscribed) is ignored. The Sending domain is the
// domain of the From header, else the sending domain's name. The provider message id is the
// Message-ID header, which Mailgun reports without the angle brackets our SMTP send recorded it
// with, so they are put back. With PII redaction on, the recipient is not an address and the event
// is skipped.
package mailgun

import (
	"bytes"
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// Adapter reads Mailgun's webhooks.
type Adapter struct{}

// New builds the adapter.
func New() *Adapter { return &Adapter{} }

// Reporting says Mailgun reports deliveries and complaints beside bounces.
func (*Adapter) Reporting(inbound.MailgunSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

// envelope is the webhook body. The signature parts are strings, or numbers a signer wrote
// unquoted; the event is read only once the signature holds.
type envelope struct {
	Signature struct {
		Timestamp json.Number `json:"timestamp"`
		Token     string      `json:"token"`
		Signature string      `json:"signature"`
	} `json:"signature"`
	EventData json.RawMessage `json:"event-data"`
}

// Handle parses the body under the limit, verifies the signature and reads the event.
func (*Adapter) Handle(_ context.Context, in inbound.Input, s inbound.MailgunSettings) (inbound.Result, error) {
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	var env envelope
	dec := json.NewDecoder(bytes.NewReader(in.Request.Body))
	if err := dec.Decode(&env); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not a JSON object: %w", inbound.ErrMalformed, err)
	}
	if err := verify(env, s.SigningKey.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	return read(env.EventData)
}

func verify(env envelope, keys []string) error {
	if len(keys) == 0 {
		return inbound.ErrNoSecret
	}
	sig := env.Signature
	if sig.Timestamp == "" || sig.Token == "" || sig.Signature == "" {
		return errors.New("the signature is missing")
	}
	signature, err := hex.DecodeString(sig.Signature)
	if err != nil {
		return fmt.Errorf("the signature is not hex: %w", err)
	}
	content := []byte(sig.Timestamp.String() + sig.Token)
	matched := false
	for _, key := range keys {
		mac := hmac.New(sha256.New, []byte(key))
		mac.Write(content)
		matched = hmac.Equal(mac.Sum(nil), signature) || matched
	}
	if !matched {
		return errors.New("signature does not match")
	}
	return nil
}

// event is the part of an event-data object the adapter reads.
type event struct {
	Event         string         `json:"event"`
	ID            string         `json:"id"`
	Recipient     string         `json:"recipient"`
	Severity      string         `json:"severity"`
	Reason        string         `json:"reason"`
	UserVariables map[string]any `json:"user-variables"`
	Domain        struct {
		Name string `json:"name"`
	} `json:"domain"`
	Reject struct {
		Reason string `json:"reason"`
	} `json:"reject"`
	DeliveryStatus struct {
		Description string `json:"description"`
		Message     string `json:"message"`
	} `json:"delivery-status"`
	Message struct {
		Headers map[string]string `json:"headers"`
	} `json:"message"`
}

var fromDomain = regexp.MustCompile(`@([a-z0-9.-]+)>?\s*$`)

func read(raw json.RawMessage) (inbound.Result, error) {
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: event-data is not valid: %w", inbound.ErrUnreadable, err)
	}
	n := inbound.DeliveryNotice{ID: e.ID, Destination: e.Recipient, SendingDomain: e.Domain.Name}
	if m := fromDomain.FindStringSubmatch(strings.ToLower(e.Message.Headers["from"])); m != nil {
		n.SendingDomain = m[1]
	}
	if id := e.Message.Headers["message-id"]; id != "" {
		n.MessageID = "<" + id + ">"
	}
	if v, ok := e.UserVariables["sphericon-origin"].(string); ok && v == "test" {
		n.TestSend = true
	}
	why := cmp.Or(e.DeliveryStatus.Description, e.DeliveryStatus.Message, e.Reason)
	switch e.Event {
	case "complained":
		n.Kind = inbound.Complaint
	case "delivered":
		n.Kind = inbound.Delivery
	case "rejected":
		n.Kind, n.Reason = inbound.Drop, e.Reject.Reason
	case "failed":
		switch {
		case e.Severity == "permanent" && strings.HasPrefix(e.Reason, "suppress"):
			n.Kind, n.Reason = inbound.Drop, e.Reason
		case e.Severity == "permanent":
			n.Kind, n.Hard, n.Reason = inbound.Bounce, true, why
		case e.Severity == "temporary":
			n.Kind, n.Reason = inbound.Delay, why
		default:
			return inbound.Result{}, nil
		}
	default:
		return inbound.Result{}, nil
	}
	if !strings.Contains(n.Destination, "@") {
		return inbound.Result{}, nil
	}
	var b inbound.Builder
	if err := b.Notice(n); err != nil {
		return inbound.Result{}, err
	}
	return b.Result(), nil
}
