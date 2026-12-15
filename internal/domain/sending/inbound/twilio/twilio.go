// Package twilio is the Inbound adapter of Twilio (ADR 0254): the message status callbacks and the
// inbound messages of a Twilio Integration's sender, signed with the account's Auth Token. It is
// fixed to the Twilio provider: an Integration of any other takes no `twilio` adapter, and a Twilio
// Integration takes no other.
package twilio

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/twilio/twilio-go/client"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Adapter reads Twilio's callbacks.
type Adapter struct{}

// New builds the adapter.
func New() *Adapter { return &Adapter{} }

// Reporting says Twilio reports SMS statuses, not the email deliveries and complaints a rate is read from.
func (*Adapter) Reporting(inbound.TwilioSettings) inbound.Reporting { return inbound.Reporting{} }

// The statuses of a message Twilio posts that are a final report of it (Twilio's "Outbound Message
// Status in Status Callbacks"). The statuses on the way (queued, accepted, sending, sent, ...) and
// canceled, a scheduled message we never send, report no result.
const (
	statusDelivered   = "delivered"
	statusUndelivered = "undelivered"
	statusFailed      = "failed"
)

// Handle verifies the request against the Auth Token and the full URL it was posted to, then reads
// the form: a callback that carries MessageStatus is the status of a message we sent, one that
// carries a Body is a message a person sent. Nothing is read from a body before it is verified.
func (*Adapter) Handle(_ context.Context, in inbound.Input, s inbound.TwilioSettings) (inbound.Result, error) {
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	// The signature covers the parameters, so the body is parsed to check it; a body that is no
	// form has none to cover.
	form, err := url.ParseQuery(string(in.Request.Body))
	if err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not form-encoded: %w", inbound.ErrMalformed, err)
	}
	if err := verify(in.Request, s.AuthToken.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	return read(form)
}

// verify checks Twilio's signature with twilio-go's validator, under each Auth Token accepted today.
func verify(req inbound.Request, authTokens []string) error {
	if len(authTokens) == 0 {
		return inbound.ErrNoSecret
	}
	if req.URL == "" {
		return errors.New("the request URL is unknown")
	}
	signature := req.Header.Get(client.SignatureHeader)
	if signature == "" {
		return fmt.Errorf("header %s is missing", client.SignatureHeader)
	}
	for _, token := range authTokens {
		validator := client.NewRequestValidator(token)
		if validator.ValidateBody(req.URL, req.Body, signature) {
			return nil
		}
	}
	return errors.New("signature does not match")
}

// read maps a verified callback to its fact: the one a message status or a person's message makes,
// none for anything else (a voice callback, a status on the way).
func read(form url.Values) (inbound.Result, error) {
	var b inbound.Builder
	sid := single(form, "MessageSid")
	if sid == "" {
		return b.Result(), nil
	}
	if status, isStatus := form["MessageStatus"]; isStatus {
		return readStatus(&b, form, sid, status)
	}
	// A message a person sent: its Body may be empty (a picture), its sender is its From.
	from := single(form, "From")
	body, hasBody := form["Body"]
	if !hasBody || len(body) != 1 || from == "" {
		return b.Result(), nil
	}
	err := b.Message(inbound.InboundMessage{
		ID: sid, Channel: inbound.Channel(channels.SMS), Destination: from, Country: single(form, "FromCountry"),
		MessageID: sid, Text: body[0],
	})
	return b.Result(), err
}

// readStatus is a status callback of a message we sent, to the number it went To, keyed by the
// message SID and the status (Twilio posts several statuses for one message): a final report is a
// Delivery notice with Twilio's status and error code as they came.
func readStatus(b *inbound.Builder, form url.Values, sid string, statuses []string) (inbound.Result, error) {
	if len(statuses) != 1 {
		return b.Result(), nil
	}
	status, to := statuses[0], single(form, "To")
	var kind inbound.Kind
	switch status {
	case statusDelivered:
		kind = inbound.Delivery
	case statusUndelivered, statusFailed:
		kind = inbound.Undelivered
	default:
		return b.Result(), nil
	}
	if to == "" {
		return b.Result(), nil
	}
	err := b.Notice(inbound.DeliveryNotice{
		ID: sid + "/" + status, Channel: inbound.Channel(channels.SMS), Destination: to, Kind: kind,
		MessageID: sid, Status: status, ErrorCode: single(form, "ErrorCode"),
	})
	return b.Result(), err
}

// single is the value of a parameter that is given once, "" when it is absent or repeated: a
// repeated parameter is not read.
func single(form url.Values, name string) string {
	if v := form[name]; len(v) == 1 {
		return v[0]
	}
	return ""
}
