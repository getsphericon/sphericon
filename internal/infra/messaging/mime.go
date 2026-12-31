package messaging

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/textproto"
	"slices"
	"strings"

	"github.com/emersion/go-msgauth/dkim"
	"github.com/wneessen/go-mail"

	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// BuildMIME turns an EmailMessage into an unsigned go-mail *mail.Msg. It is the single
// MIME builder shared by every email provider (external senders use
// BuildSignedMessage; the Test inbox keeps it unsigned), so message structure —
// multipart/alternative, headers, encoding — is identical across providers.
//
// From/FromName must already be resolved (msg-level value or provider default)
// by the caller. When both HTML and Text are present the message is
// multipart/alternative with text/plain first and text/html as the richer
// alternative (clients render the last part they understand). A single body is
// sent as-is.
func BuildMIME(msg EmailMessage) (*mail.Msg, error) {
	m := mail.NewMsg()

	if msg.FromName != "" {
		if err := m.FromFormat(msg.FromName, msg.From.String()); err != nil {
			return nil, fmt.Errorf("messaging: invalid from address: %w: %w", ErrSenderConfiguration, err)
		}
	} else if err := m.From(msg.From.String()); err != nil {
		return nil, fmt.Errorf("messaging: invalid from address: %w: %w", ErrSenderConfiguration, err)
	}

	if err := m.To(msg.To); err != nil {
		return nil, fmt.Errorf("messaging: invalid to address: %w", err)
	}
	// An empty list sets no header.
	if len(msg.Cc) > 0 {
		if err := m.Cc(msg.Cc...); err != nil {
			return nil, fmt.Errorf("messaging: invalid cc address: %w", err)
		}
	}
	if len(msg.Bcc) > 0 {
		if err := m.Bcc(msg.Bcc...); err != nil {
			return nil, fmt.Errorf("messaging: invalid bcc address: %w", err)
		}
	}
	if msg.ReplyTo != "" {
		if err := m.ReplyTo(msg.ReplyTo); err != nil {
			return nil, fmt.Errorf("messaging: invalid reply-to address: %w: %w", ErrSenderConfiguration, err)
		}
	}
	m.Subject(msg.Subject)
	// A message of an Outbound message carries its Message-ID on every attempt (ADR 0245), so a
	// mailbox provider that receives it twice can tell. Any other message draws a fresh one.
	if msg.feedbackID != "" {
		m.SetGenHeader("Feedback-ID", msg.feedbackID)
	}
	if msg.Origin != nil && msg.Origin.OutboundMessageID != 0 {
		m.SetMessageIDWithValue(fmt.Sprintf("om-%d@%s", msg.Origin.OutboundMessageID, msg.From.Domain()))
	} else {
		m.SetMessageID()
	}
	// A Provider whose callbacks echo a header names it in its manifest (ADR 0319): the app only sets it.
	for _, h := range msg.Echo.MessageID {
		m.SetGenHeader(mail.Header(h.Name), strings.ReplaceAll(h.Value, "{message_id}", m.GetMessageID()))
	}
	if msg.Origin != nil && msg.Origin.Surface == messagesurface.Test {
		m.SetGenHeader("X-Sphericon-Origin", string(messagesurface.Test))
		for _, h := range msg.Echo.Origin {
			m.SetGenHeader(mail.Header(h.Name), strings.ReplaceAll(h.Value, "{origin}", string(messagesurface.Test)))
		}
	}

	switch {
	case msg.HTML != "" && msg.Text != "":
		m.SetBodyString(mail.TypeTextPlain, msg.Text)
		m.AddAlternativeString(mail.TypeTextHTML, msg.HTML)
	case msg.HTML != "":
		m.SetBodyString(mail.TypeTextHTML, msg.HTML)
	default:
		m.SetBodyString(mail.TypeTextPlain, msg.Text)
	}

	for _, a := range msg.Attachments {
		var opts []mail.FileOption
		if a.ContentType != "" {
			opts = append(opts, mail.WithFileContentType(mail.ContentType(a.ContentType)))
		}
		m.AttachReadSeeker(a.Filename, bytes.NewReader(a.Content), opts...)
	}

	// RFC 8058 one-click unsubscribe (ADR 0012): the HTTPS URI plus the One-Click
	// POST directive. Set only on marketing sends; BuildSignedMessage lists both
	// headers in h= so they ride within the signature. One-click takes an https URI
	// only: an Instance served over http sends neither header, and the footer's
	// unsubscribe link stays the way out.
	if msg.ListUnsubscribeURL != "" {
		if err := m.SetListUnsubscribeOneClick(msg.ListUnsubscribeURL); err != nil && !errors.Is(err, mail.ErrNoHTTPSUnsubURL) {
			return nil, fmt.Errorf("list-unsubscribe: %w", err)
		}
	}

	return m, nil
}

// signedHeaders are the header fields the DKIM signature covers on every signed message.
var signedHeaders = []string{"From", "To", "Subject", "Date", "Message-ID", "Content-Type", "MIME-Version"}

// carriedHeaders are the header fields the signature covers when the message carries them (RFC 6376
// §5.4.1): who else it went to and where a reply goes.
var carriedHeaders = []string{"Cc", "Reply-To", "Feedback-ID"}

// oneClickHeaders are the RFC 8058 one-click unsubscribe headers. RFC 8058 §5 (ADR 0012):
// they must be inside the signed set (h=), or Gmail/Yahoo ignore one-click.
var oneClickHeaders = []string{string(mail.HeaderListUnsubscribe), string(mail.HeaderListUnsubscribePost)}

// Wire is a built message as a provider sends it.
type Wire struct {
	// Bytes is the serialized message, DKIM-signed when it was built with keys.
	Bytes []byte
	// MessageID is the value of its Message-ID header.
	MessageID string
	// Sender and Recipients are the parsed envelope mailboxes. The adapter formats
	// them for its transport.
	Sender     string
	Recipients []string
}

// BuildSignedMessage builds the message via BuildMIME, serializes it and DKIM-signs
// the bytes with the key of msg.From's verified sending domain (ADR 0010). Every
// provider sends the bytes it returns, so a message is signed the same way whatever
// carries it.
//
// The signature uses relaxed canonicalization for header and body, so it survives an
// intermediate MTA refolding a header. A marketing message (ListUnsubscribeURL set)
// also signs its one-click headers.
//
// Only Instance mail is explicitly unsigned. Workspace mail must carry the key of its From.
func BuildSignedMessage(msg EmailMessage) (Wire, error) {
	m, err := BuildMIME(msg)
	if err != nil {
		return Wire{}, err
	}
	from, to := m.GetFrom(), m.GetTo()
	if len(from) != 1 || len(to) == 0 {
		return Wire{}, fmt.Errorf("messaging: missing envelope address: %w", ErrSenderConfiguration)
	}
	wire := Wire{MessageID: m.GetMessageID(), Sender: from[0].Address}
	for _, recipient := range slices.Concat(to, m.GetCc(), m.GetBcc()) {
		wire.Recipients = append(wire.Recipients, recipient.Address)
	}

	var unsigned bytes.Buffer
	if _, err := m.WriteTo(&unsigned); err != nil {
		return Wire{}, fmt.Errorf("messaging: serialize message: %w", err)
	}
	if msg.Unsigned {
		wire.Bytes = unsigned.Bytes()
		return wire, nil
	}
	key := msg.DKIMKey
	if key == nil || key.Domain != msg.From.Domain() {
		return Wire{}, fmt.Errorf("%w: %s", ErrUnverifiedSendingDomain, msg.From)
	}

	// The one-click headers are signed when the message carries them, which BuildMIME decided
	// (an http Instance sends none); go-mail keeps them where its getters do not read.
	head, err := textproto.NewReader(bufio.NewReader(bytes.NewReader(unsigned.Bytes()))).ReadMIMEHeader()
	if err != nil {
		return Wire{}, fmt.Errorf("messaging: read the built headers: %w", err)
	}
	headers := slices.Clone(signedHeaders)
	for _, name := range carriedHeaders {
		if head.Get(name) != "" {
			headers = append(headers, name)
		}
	}
	if head.Get(string(mail.HeaderListUnsubscribe)) != "" {
		headers = append(headers, oneClickHeaders...)
	}
	var signed bytes.Buffer
	if err := dkim.Sign(&signed, &unsigned, &dkim.SignOptions{
		Domain:                 key.Domain,
		Selector:               key.Selector,
		Signer:                 key.Signer,
		HeaderCanonicalization: dkim.CanonicalizationRelaxed,
		BodyCanonicalization:   dkim.CanonicalizationRelaxed,
		HeaderKeys:             headers,
	}); err != nil {
		return Wire{}, fmt.Errorf("messaging: dkim sign: %w", err)
	}
	wire.Bytes = signed.Bytes()
	return wire, nil
}
