package generic

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// rawMessage is a signed SMS Inbound message in the generic callback's closed shape.
type rawMessage struct {
	ID          string          `json:"id"`
	Kind        string          `json:"kind"`
	Channel     inbound.Channel `json:"channel"`
	Destination string          `json:"destination"`
	Text        *string         `json:"text"`
	MessageID   string          `json:"message_id"`
	OccurredAt  string          `json:"occurred_at"`
}

func readMessage(item json.RawMessage) (inbound.InboundMessage, error) {
	var r rawMessage
	dec := json.NewDecoder(bytes.NewReader(item))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return inbound.InboundMessage{}, err
	}
	if r.Channel != inbound.SMSChannel {
		return inbound.InboundMessage{}, errors.New("an inbound message requires channel sms")
	}
	if r.MessageID == "" || r.Text == nil {
		return inbound.InboundMessage{}, errors.New("message_id and text are required for an inbound SMS")
	}
	at, err := inbound.ParseTime(r.OccurredAt)
	if err != nil {
		return inbound.InboundMessage{}, err
	}
	return inbound.InboundMessage{
		ID: r.ID, Channel: r.Channel, Destination: r.Destination, Text: *r.Text, MessageID: r.MessageID, OccurredAt: at,
	}, nil
}
