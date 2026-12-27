// Package deliverynotice decides what a Delivery notice means (ADR 0312): the bounce kind and the
// RFC 3463 status parts, the sender and recipient status, the Event action of a fact's kind, the SMS
// refusal of a provider's failure kind and the safe delivery code. It decides from its inputs alone;
// the callback interpretation (internal/domain/sending/callbackinterpretation) keeps the ingest, the
// writes and the events.
package deliverynotice

import (
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// BounceKind is the kind of a bounce, decided once for every Inbound adapter (ADR 0267): a code
// that says the receiving side refused the sender or the message, not the address, makes it a
// Sender rejection whatever its class digit and whatever the adapter's verdict; any other code, and
// no code, keeps the adapter's hard or soft.
func BounceKind(hard bool, code string) systemevent.BounceKind {
	if SenderStatus(code) {
		return systemevent.BounceKindSender
	}
	if hard {
		return systemevent.BounceKindHard
	}
	return systemevent.BounceKindSoft
}

// statusParts splits an RFC 3463 code, class.subject.detail, into its subject and detail; ok is false
// for a text that is no code of three parts.
func statusParts(code string) (subject, detail string, ok bool) {
	_, rest, _ := strings.Cut(code, ".")
	return strings.Cut(rest, ".")
}

// SenderStatus recognizes the codes of a Sender rejection: subject 7 (security and policy), subject 6
// (content), and x.3.4 and x.2.3 (the message is too large), x.1.7 and x.1.8 (the sender's address is bad).
func SenderStatus(code string) bool {
	subject, detail, ok := statusParts(code)
	if !ok {
		return false
	}
	switch subject {
	case "6", "7":
		return true
	case "3":
		return detail == "4"
	case "2":
		return detail == "3"
	case "1":
		return detail == "7" || detail == "8"
	}
	return false
}

// RecipientStatus recognizes the address and mailbox subjects of an RFC 3463 code.
func RecipientStatus(code string) bool {
	subject, _, ok := statusParts(code)
	return ok && (subject == "1" || subject == "2")
}

// Action is the Event action a Delivery notice kind becomes.
func Action(k inboundfacts.Kind) string {
	switch k {
	case inboundfacts.Delivery:
		return systemevent.MessageDelivered
	case inboundfacts.Delay:
		return systemevent.EmailDelayed
	case inboundfacts.Drop:
		return systemevent.EmailDropped
	case inboundfacts.Complaint:
		return systemevent.EmailComplained
	case inboundfacts.Read:
		return systemevent.WhatsappRead
	case inboundfacts.Bounce, inboundfacts.Undelivered:
		return systemevent.EmailBounced
	}
	return systemevent.EmailBounced
}

// FailureKind is why a provider says an SMS failed, as the shell maps it from the provider's own
// enum (the stateless package imports no generated code).
type FailureKind int

const (
	// FailureOther is any kind the policy does not tell apart.
	FailureOther FailureKind = iota
	FailureDeadNumber
	FailureContent
)

// Refusal is the SMS refusal a provider's failure kind names: only a dead number and a refused
// content are told apart, any other kind is no refusal ("").
func Refusal(kind FailureKind) smsrefusal.Refusal {
	switch kind {
	case FailureDeadNumber:
		return smsrefusal.DeadNumber
	case FailureContent:
		return smsrefusal.Content
	case FailureOther:
		return ""
	}
	return ""
}

// SafeCode is a provider's delivery code when it is up to 32 digits, "" otherwise: a code is stored
// and shown, so a free text never gets through.
func SafeCode(code string) string {
	if len(code) <= 32 && !strings.ContainsFunc(code, func(r rune) bool { return r < '0' || r > '9' }) {
		return code
	}
	return ""
}

// StoppedAt is when the stop a failed status reports was observed, given when the status was read
// and when the refused message was handed over, nil when unknown. The status carries no time of its
// own, and Meta redelivers it for days, so it counts from the hand-over: a START the person texted
// since is newer and stands.
func StoppedAt(read time.Time, handedOver *time.Time) time.Time {
	if handedOver == nil || handedOver.After(read) {
		return read
	}
	return *handedOver
}
