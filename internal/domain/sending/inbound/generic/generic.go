// Package generic is the Inbound adapter of the one extension point for a provider sphericon does
// not ship (ADR 0254): a sender that posts Delivery notices and SMS Inbound messages in the app's
// own shape, one fact or an array of them, signed with Standard Webhooks. The Integration declares
// which kinds of notice the sender reports besides bounces, delays and drops (ADR 0232).
package generic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Adapter reads the app's own Delivery notices and SMS Inbound messages.
type Adapter struct{}

// New builds the adapter.
func New() *Adapter { return &Adapter{} }

// Reporting is what the Integration declared: neither complaints nor deliveries by default.
func (*Adapter) Reporting(s inbound.GenericSettings) inbound.Reporting {
	var r inbound.Reporting
	for _, d := range s.Reports {
		switch d {
		case inbound.ReportDelivery:
			r.Deliveries = true
		case inbound.ReportComplaint:
			r.Complaints = true
		}
	}
	return r
}

// Handle verifies the Standard Webhooks signature over the raw body, and only then reads it.
func (*Adapter) Handle(_ context.Context, in inbound.Input, s inbound.GenericSettings) (inbound.Result, error) {
	if err := inbound.VerifyStandardWebhooks(in.Request, s.Secret.Accepted(), in.Now); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	var raw json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(in.Request.Body))
	if err := dec.Decode(&raw); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not JSON: %w", inbound.ErrMalformed, err)
	}
	if dec.More() {
		return inbound.Result{}, fmt.Errorf("%w: body has data after the JSON value", inbound.ErrMalformed)
	}
	items := []json.RawMessage{raw}
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '[' {
		if err := json.Unmarshal(raw, &items); err != nil {
			return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrMalformed, err)
		}
	}
	if len(items) > inbound.MaxFacts {
		return inbound.Result{}, fmt.Errorf("%w: %d facts, the limit is %d", inbound.ErrUnreadable, len(items), inbound.MaxFacts)
	}
	var b inbound.Builder
	for i, item := range items {
		var header struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(item, &header); err != nil {
			return inbound.Result{}, inbound.Unreadable(i, err)
		}
		if header.Kind == inbound.KindInboundMessage {
			if !s.ReceivesReplies {
				continue
			}
			message, err := readMessage(item)
			if err != nil {
				return inbound.Result{}, inbound.Unreadable(i, err)
			}
			if err := b.Message(message); err != nil {
				return inbound.Result{}, err
			}
			continue
		}
		n, err := readNotice(item)
		if err != nil {
			return inbound.Result{}, inbound.Unreadable(i, err)
		}
		if err := b.Notice(n); err != nil {
			return inbound.Result{}, err
		}
	}
	return b.Result(), nil
}

// rawNotice is a Delivery notice as the sender writes it: the app's own shape, closed.
type rawNotice struct {
	ID            string               `json:"id"`
	Channel       *string              `json:"channel"`
	Destination   string               `json:"destination"`
	Kind          string               `json:"kind"`
	Hard          *bool                `json:"hard"`
	SendingDomain string               `json:"sending_domain"`
	MessageID     string               `json:"message_id"`
	TestSend      bool                 `json:"test_send"`
	StatusCode    string               `json:"status_code"`
	Reason        string               `json:"reason"`
	Status        string               `json:"status"`
	ErrorCode     string               `json:"error_code"`
	SMSRefusal    messaging.SMSRefusal `json:"sms_refusal"`
}

func readNotice(item json.RawMessage) (inbound.DeliveryNotice, error) {
	var r rawNotice
	dec := json.NewDecoder(bytes.NewReader(item))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return inbound.DeliveryNotice{}, err
	}
	ch := inbound.EmailChannel
	if r.Channel != nil {
		ch = inbound.Channel(*r.Channel)
	}
	kind := inbound.Kind(r.Kind)
	if ch == inbound.SMSChannel && (kind == inbound.Delivery || kind == inbound.Undelivered) && r.MessageID == "" {
		return inbound.DeliveryNotice{}, errors.New("message_id is required for an SMS delivery report")
	}
	if r.SMSRefusal != "" && (ch != inbound.SMSChannel || kind != inbound.Undelivered) {
		return inbound.DeliveryNotice{}, errors.New("sms_refusal is only accepted on undelivered SMS reports")
	}
	return inbound.DeliveryNotice{
		ID: r.ID, Channel: ch, Destination: r.Destination, Kind: kind,
		Hard: r.Hard != nil && *r.Hard, SendingDomain: r.SendingDomain, MessageID: r.MessageID,
		Reason: r.Reason, StatusCode: r.StatusCode, TestSend: r.TestSend, Status: r.Status, ErrorCode: r.ErrorCode,
		SMSRefusal: messaging.NormalizeSMSRefusal(r.SMSRefusal),
	}, nil
}
