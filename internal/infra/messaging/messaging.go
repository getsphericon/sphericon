// Package messaging builds channel-specific senders over the Provider executor and the local
// Test inbox. A Resolver turns a Workspace's stored Integration and Connection into a sender.
package messaging

import (
	"cmp"
	"context"
	"crypto"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// EmailMessage is the channel-specific payload for email sends. HTML is used
// when set, otherwise Text (the provider libraries take a single body).
type EmailMessage struct {
	// DKIMKey signs mail sent from a verified Sending domain.
	DKIMKey *DKIMKey `json:"-"`
	// Unsigned is set only for mail from the Instance itself.
	Unsigned bool
	From     emailaddress.Address
	FromName string
	To       string
	Subject  string
	HTML     string
	Text     string
	// ReplyTo, when set, is the address a reply goes to instead of From. A provider fills it
	// from its configured default when the message carries none.
	ReplyTo string
	// Cc and Bcc are the addresses that get a copy in the same handoff to the provider. Bcc is in the
	// envelope alone, never in a header.
	Cc, Bcc []string
	// Attachments are the files the message carries after its body.
	Attachments []Attachment
	// ListUnsubscribeURL, when set, emits the RFC 8058 one-click unsubscribe
	// headers (List-Unsubscribe + List-Unsubscribe-Post). Set only on marketing
	// surfaces (Broadcast, Automation); never on Transactional (ADR 0012).
	ListUnsubscribeURL string
	// Origin says which send the message belongs to. A relay uses it for Feedback-ID,
	// and the Test inbox records it on the Captured message. Nil for a message with no send behind it.
	Origin *Origin
	// Echo is what the Inbound adapter that receives this message’s delivery reports needs the
	// message to carry, for those reports to name where it came from.
	Echo       EchoHeaders
	feedbackID string
}

// Attachment is a file an email carries.
type Attachment struct {
	Filename string
	// ContentType is the file's media type, "" for the one its name's extension says.
	ContentType string
	Content     []byte
}

// EchoHeaders are the header templates of an Inbound adapter's manifest entry: MessageID headers go on
// every message, their value with {message_id} set to its Message-ID; Origin headers go on a Test send,
// their value with {origin} set to its surface.
type EchoHeaders struct {
	MessageID []Header
	Origin    []Header
}

// Origin is where a message came from: the Outbound message of its send (zero for a
// Test send, which records none), the surface that asked for it and, for a marketing
// send, its Sending source. An Instance Notice has no Origin.
type Origin struct {
	WorkspaceID int64
	// OriginID is the Broadcast or Automation behind the send, even when it has a Topic.
	OriginID          int64
	OutboundMessageID int64
	Surface           messagesurface.Surface
	Source            sendingsource.Source
}

// EmailSender is implemented by every email provider (smtp, ses, …).
type EmailSender interface {
	Send(ctx context.Context, msg EmailMessage) (Receipt, error)
}

// Receipt is what a provider returns for a message it accepted.
type Receipt struct {
	// MessageID is the provider's id for the accepted message (SES MessageID, or the
	// MIME Message-ID for SMTP). Recorded on the Outbound message for correlation.
	MessageID string
	// DeliveryConfirmed is set by a provider that confirmed delivery when it accepted the
	// message (a Test inbox keeps it, so nothing later reports it). Recording the send then
	// stamps the delivery result. SMTP and SES never set it: their Delivery notices arrive
	// later from the provider.
	DeliveryConfirmed bool
}

// DefaultFromer is implemented by senders that fall back to the integration's
// configured From when a message carries none. Outbound send reads it to know the
// effective From domain before sending, so the verified-domain gate and the
// Sending-domain stamp use the address that will really go on the wire.
type DefaultFromer interface {
	DefaultFrom() (addr emailaddress.Address, name string)
}

// DefaultFromSender is an EmailSender that is also a DefaultFromer: the shape of a provider that
// has a configured From. Nothing in the app asks for the pair at once (the send path reads
// DefaultFromer by assertion, since a decorator may hide it); it is here so that moq (`generate:mocks`)
// can generate one mock with both methods, for the tests whose sender answers a From.
type DefaultFromSender interface {
	EmailSender
	DefaultFromer
}

// EffectiveFrom is the From a message goes out with through sender: the given one, else the
// sender's configured default (DefaultFromer). Outbound send stamps and gates by it, and the Live
// use of a Sending domain (ADR 0099) finds the domain a send goes out from by it.
func EffectiveFrom(sender EmailSender, from emailaddress.Address, name string) (address emailaddress.Address, displayName string) {
	if d, ok := providerAs[DefaultFromer](sender); ok {
		df, dn := d.DefaultFrom()
		return cmp.Or(from, df), cmp.Or(name, dn)
	}
	return from, name
}

// OutsideDeliverer is implemented by a sender that says whether its provider delivers
// outside sphericon. A sender that does not implement it delivers outside (SMTP, SES).
// Outbound send reads it through DeliversOutside, never by the provider's name: the
// Sending-domain gate and DKIM signing apply only to a sender that delivers outside.
type OutsideDeliverer interface {
	DeliversOutside() bool
}

// OutsideDeliveringSender is an EmailSender that is also an OutsideDeliverer: like DefaultFromSender,
// it exists so that moq can generate a mock with both methods.
type OutsideDeliveringSender interface {
	EmailSender
	OutsideDeliverer
}

// DeliversOutside reports whether sender's provider delivers outside, looking through the
// metrics decorator every sender of a Resolver is built in. A sender that says nothing
// delivers outside.
func DeliversOutside(sender EmailSender) bool {
	d, ok := providerAs[OutsideDeliverer](sender)
	return !ok || d.DeliversOutside()
}

// DKIMKey is a verified Sending domain's DKIM identity: the signing domain (d=), the
// selector its public key is published under (s=) and the private key.
type DKIMKey struct {
	Domain   string
	Selector string
	Signer   crypto.Signer
}
