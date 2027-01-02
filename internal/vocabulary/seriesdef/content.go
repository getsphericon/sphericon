package seriesdef

import (
	"bytes"
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Content is the message of a series, as a Broadcast's Variant holds it (ent's BroadcastVariant, whose
// columns are documented there): the fields of its Channel are set, every other is at its default.
type Content struct {
	Subject           string                   `json:"subject,omitempty"`
	PreviewText       string                   `json:"previewText,omitempty"`
	Style             *emailblocks.Style       `json:"style,omitempty"`
	FromName          *string                  `json:"fromName,omitempty"`
	Body              string                   `json:"body,omitempty"`
	Doc               json.RawMessage          `json:"doc,omitempty"`
	Text              string                   `json:"text,omitempty"`
	ImageURL          string                   `json:"imageUrl,omitempty"`
	Buttons           []telegram.Button        `json:"buttons,omitempty"`
	LinkPreview       bool                     `json:"linkPreview"`
	UnsubscribeButton string                   `json:"unsubscribeButton,omitempty"`
	LinkTracking      bool                     `json:"linkTracking"`
	WhatsApp          *whatsappmessage.Content `json:"whatsapp,omitempty"`
}

// Equal reports whether the two are one message, compared in the form they are stored.
func (c Content) Equal(other Content) (bool, error) {
	mine, err := stored(c)
	if err != nil {
		return false, err
	}
	theirs, err := stored(other)
	return bytes.Equal(mine, theirs), err
}

// stored is the content as the database returns it: jsonb keeps no order of keys.
func stored(c Content) ([]byte, error) {
	written, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	var read any
	if err := json.Unmarshal(written, &read); err != nil {
		return nil, err
	}
	return json.Marshal(read)
}
