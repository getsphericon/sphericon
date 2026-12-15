package ses

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// handleSNS reads the SNS form: the envelope is parsed under the body limit, verified (signature,
// trusted certificate host, the one configured topic) and only then is the SES event inside it read.
// A subscription confirmation is an action for the caller.
func (a *Adapter) handleSNS(ctx context.Context, in inbound.Input, s inbound.SESSNSForm) (inbound.Result, error) {
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	msg, err := parseEnvelope(in.Request.Body)
	if err != nil {
		return inbound.Result{}, err
	}
	if err := a.verifier.Verify(ctx, &msg, s.Topic); err != nil {
		return inbound.Result{}, err
	}
	if action := msg.ConfirmationOf(); action != nil {
		return inbound.Result{Action: action}, nil
	}
	if msg.Type != "Notification" {
		return inbound.Result{}, nil
	}
	return readEvent(msg.MessageID, []byte(msg.Message))
}

// parseEnvelope reads the body as one JSON value that is an SNS message: a body that is no JSON is
// malformed, and JSON that is no SNS message is no message of AWS's.
func parseEnvelope(body []byte) (inbound.SNSMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return inbound.SNSMessage{}, fmt.Errorf("%w: body is not JSON: %w", inbound.ErrMalformed, err)
	}
	if dec.More() {
		return inbound.SNSMessage{}, fmt.Errorf("%w: body has data after the JSON value", inbound.ErrMalformed)
	}
	var msg inbound.SNSMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return inbound.SNSMessage{}, fmt.Errorf("%w: the body is not an SNS message: %w", inbound.ErrUnauthentic, err)
	}
	return msg, nil
}
