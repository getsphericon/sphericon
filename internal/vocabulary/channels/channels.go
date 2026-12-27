// Package channels names the delivery media (GLOSSARY: Channel): the one list a Broadcast, an
// Integration, a Suppression, an outbound message, an Unsubscribe and a Confirmation store and the
// contract's channel enums carry. It is a leaf, so the ent schema types those columns with it.
package channels

import (
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Channel identifies a delivery medium.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md). A new Channel is added by adding
// its constant, then following the lint errors, which name each switch and map that does not handle
// it (rank below among them), and those of `mise run generate`, where goverter maps a Channel to the
// contract's enums.
type Channel string

const (
	// Email reaches a person at their email address.
	Email Channel = "email"
	// SMS reaches a person at their phone number through a Workspace's own SMS provider account.
	SMS Channel = "sms"
	// Telegram reaches a person through a Workspace's own Telegram bot.
	Telegram Channel = "telegram"
	// WhatsApp reaches a person at their phone number through a business phone number of a
	// Workspace's own Meta app.
	WhatsApp Channel = "whatsapp"
)

// rank is every Channel with its place in the order the columns list them.
var rank = closedset.Order[Channel]{Email: 0, Telegram: 1, SMS: 2, WhatsApp: 3}

// All is every Channel, in the order the columns list them.
func All() []Channel { return rank.Members() }

// Values is every Channel as a string, for the ent enum columns typed with it.
func (Channel) Values() []string { return rank.Values() }

// Valid reports whether c is a Channel: one a stored or signed value may name.
func (c Channel) Valid() bool { return rank.Has(c) }

// TakesCountry reports whether rules of the Channel may be set for a country, by the number's
// country: only on a phone Channel (ADR 0134, ADR 0137).
func (c Channel) TakesCountry() bool {
	switch c {
	case SMS, WhatsApp:
		return true
	case Email, Telegram:
		return false
	}
	return false
}

// PhoneKeyed is the Channels whose Destination is a phone number: what is kept of a number is kept
// on each of them.
func PhoneKeyed() []Channel {
	phone := make([]Channel, 0, len(rank.Members()))
	for _, c := range rank.Members() {
		if c.TakesCountry() {
			phone = append(phone, c)
		}
	}
	return phone
}

// SetsUpSMSAccount reports whether a sender of the Channel is an SMS number of a Provider account:
// one whose exclusive number is claimed and whose delivery callbacks the Provider may register.
func (c Channel) SetsUpSMSAccount() bool {
	switch c {
	case SMS:
		return true
	case Email, Telegram, WhatsApp:
		return false
	}
	return false
}

// KeepsCallbackSetup reports whether a sender of the Channel is a phone number whose callbacks the
// app points at its hook one number at a time, and keeps what came of it, the Callback setup (ADR
// 0308).
func (c Channel) KeepsCallbackSetup() bool {
	switch c {
	case SMS, WhatsApp:
		return true
	case Email, Telegram:
		return false
	}
	return false
}

// HasSendingWindow reports whether marketing messages on the Channel wait for a Sending window
// (ADR 0134): those of a phone Channel (TakesCountry), whose number says which zones its recipient
// may be in. Email and Telegram, which no law restricts by the hour, do not.
func (c Channel) HasSendingWindow() bool { return c.TakesCountry() }

// Parse reads s as a Channel, the one way a stored or received string becomes one: ok is false for
// a value that names none.
func Parse(s string) (Channel, bool) { return rank.Parse(s) }
