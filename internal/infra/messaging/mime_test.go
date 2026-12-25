package messaging_test

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// render serializes a built message to its raw MIME wire form for assertion.
func render(t *testing.T, msg messaging.EmailMessage) string {
	t.Helper()
	m, err := messaging.BuildMIME(msg)
	require.NoError(t, err)
	var buf bytes.Buffer
	_, err = m.WriteTo(&buf)
	require.NoError(t, err)
	return buf.String()
}

func TestBuildMIMEMultipartAlternative(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From:     "sender@example.com",
		FromName: "Sender",
		To:       "rcpt@example.com",
		Subject:  "Hello",
		HTML:     "<p>hi</p>",
		Text:     "hi",
	})

	require.Contains(t, raw, "multipart/alternative")
	require.Contains(t, raw, "text/plain")
	require.Contains(t, raw, "text/html")
	require.Contains(t, raw, `From: "Sender" <sender@example.com>`)
	require.Contains(t, raw, "To: <rcpt@example.com>")
	require.Contains(t, raw, "Subject: Hello")

	// text/plain must come before text/html so clients render HTML as the richer part.
	require.Less(t, strings.Index(raw, "text/plain"), strings.Index(raw, "text/html"))
}

func TestBuildMIMEHTMLOnly(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", HTML: "<p>hi</p>",
	})
	require.Contains(t, raw, "text/html")
	require.NotContains(t, raw, "multipart/alternative")
}

// A rendered body is unformatted: a whole email can be one line of HTML. The parts are
// quoted-printable, so no line on the wire exceeds the 998 octets of RFC 5322.
func TestBuildMIMEKeepsEveryLineWithinTheLimitForOneLineHTML(t *testing.T) {
	html := "<table><tr><td>" + strings.Repeat(`<p style="margin:0">word</p>`, 200) + "</td></tr></table>"
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", HTML: html, Text: "word",
	})

	require.Contains(t, raw, "Content-Transfer-Encoding: quoted-printable")
	overLimit := lo.Filter(strings.Split(raw, "\r\n"), func(line string, _ int) bool { return len(line) > 998 })
	require.Empty(t, overLimit, "a line on the wire is over RFC 5322's limit")
}

func TestBuildMIMETextOnly(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
	})
	require.Contains(t, raw, "text/plain")
	require.NotContains(t, raw, "multipart/alternative")
}

func TestBuildMIMEInvalidFrom(t *testing.T) {
	_, err := messaging.BuildMIME(messaging.EmailMessage{From: "not-an-address", To: "rcpt@example.com"})
	require.ErrorContains(t, err, "invalid from address")
}

// RFC 8058 one-click (ADR 0012): ListUnsubscribeURL emits both headers, the URI
// angle-bracketed and the One-Click POST directive.
func TestBuildMIMEListUnsubscribe(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", HTML: "<p>hi</p>",
		ListUnsubscribeURL: "https://sphericon.test/e/u/tok",
	})
	require.Contains(t, raw, "List-Unsubscribe: <https://sphericon.test/e/u/tok>")
	require.Contains(t, raw, "List-Unsubscribe-Post: List-Unsubscribe=One-Click")
}

// RFC 8058 one-click takes an https URI: an Instance served over http sends no one-click headers,
// and its footer's unsubscribe link stays the way out.
func TestBuildMIMENoListUnsubscribeOverHTTP(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", HTML: "<p>hi</p>",
		ListUnsubscribeURL: "http://localhost:3000/e/u/tok",
	})
	require.NotContains(t, raw, "List-Unsubscribe")
}

// Transactional/default sends carry no one-click header.
func TestBuildMIMENoListUnsubscribeByDefault(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
	})
	require.NotContains(t, raw, "List-Unsubscribe")
}

func TestBuildMIMEReplyTo(t *testing.T) {
	msg := messaging.EmailMessage{From: "sender@example.com", To: "rcpt@example.com", Subject: "Hi", Text: "hi"}

	withoutReplyTo := render(t, msg)
	require.NotContains(t, withoutReplyTo, "Reply-To:", "no Reply-To unless one is set")

	msg.ReplyTo = "replies@example.com"
	withReplyTo := render(t, msg)
	require.Contains(t, withReplyTo, "Reply-To: <replies@example.com>")

	msg.ReplyTo = "not an address"
	_, err := messaging.BuildMIME(msg)
	require.ErrorContains(t, err, "reply-to")
}

// A copy is in the envelope, and only a visible one is in a header.
func TestBuildSignedMessageSendsToTheCopies(t *testing.T) {
	wire, err := messaging.BuildSignedMessage(messaging.EmailMessage{
		Unsigned: true, From: "sender@example.com", To: "rcpt@example.com", Subject: "Hi", Text: "hi",
		Cc: []string{"books@example.com"}, Bcc: []string{"audit@example.com"},
	})
	require.NoError(t, err)

	raw := string(wire.Bytes)
	assert.Equal(t, []string{"rcpt@example.com", "books@example.com", "audit@example.com"}, wire.Recipients)
	assert.Contains(t, raw, "Cc: <books@example.com>")
	assert.NotContains(t, raw, "audit@example.com")
}

// A file follows the body with its name; the media type is the given one, else its extension's.
func TestBuildMIMEAttachments(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "Hi", Text: "hi", HTML: "<p>hi</p>",
		Attachments: []messaging.Attachment{
			{Filename: "invite.data", ContentType: "text/calendar", Content: []byte("BEGIN:VCALENDAR")},
			{Filename: "receipt.pdf", Content: []byte("%PDF-1.7")},
		},
	})

	assert.Contains(t, raw, "multipart/mixed")
	assert.Contains(t, raw, "multipart/alternative")
	assert.Regexp(t, `Content-Type: text/calendar;\s+name="invite.data"`, raw)
	assert.Regexp(t, `Content-Type: application/pdf;\s+name="receipt.pdf"`, raw)
	assert.Contains(t, raw, base64.StdEncoding.EncodeToString([]byte("%PDF-1.7")))
}

// A Test send carries the origin in the headers its Inbound adapter's manifest names for the callbacks
// to echo, and a message with no such headers carries none (ADR 0319).
func TestBuildMIMETestSendOriginHeadersComeFromTheEcho(t *testing.T) {
	echo := messaging.EchoHeaders{Origin: []messaging.Header{
		{Name: "X-Echo-Tag", Value: "origin={origin}"},
		{Name: "X-Echo-Json", Value: `{"origin":"{origin}"}`},
	}}
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
		Origin: &messaging.Origin{Surface: messagesurface.Test}, Echo: echo,
	})
	require.Contains(t, raw, "X-Sphericon-Origin: test")
	require.Contains(t, raw, "X-Echo-Tag: origin=test")
	require.Contains(t, raw, `X-Echo-Json: {"origin":"test"}`)

	t.Run("none", func(t *testing.T) {
		raw := render(t, messaging.EmailMessage{
			From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
			Origin: &messaging.Origin{Surface: messagesurface.Test},
		})
		require.Contains(t, raw, "X-Sphericon-Origin: test")
		require.NotContains(t, raw, "X-Echo")
	})
	t.Run("not a Test send", func(t *testing.T) {
		raw := render(t, messaging.EmailMessage{
			From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi", Echo: echo,
		})
		require.NotContains(t, raw, "X-Echo")
	})
}

func TestBuildMIMEEchoesTheMessageID(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
		Origin: &messaging.Origin{OutboundMessageID: 42},
		Echo:   messaging.EchoHeaders{MessageID: []messaging.Header{{Name: "X-Echo-Message-Id", Value: "{message_id}"}}},
	})
	require.Contains(t, raw, "Message-ID: <om-42@example.com>")
	require.Contains(t, raw, "X-Echo-Message-Id: <om-42@example.com>")
}
