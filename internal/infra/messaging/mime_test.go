package messaging_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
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
	require.Error(t, err)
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

// A Test send carries the origin in the form the provider behind the relay echoes back in its
// notification: Postmark's metadata header, Mailgun's variables and SES's message tag.
func TestBuildMIMETestSendOriginByCallbackSource(t *testing.T) {
	for source, want := range map[inboundadapter.Adapter]string{
		inboundadapter.Postmark: "X-PM-Metadata-Sphericon-Origin: test",
		inboundadapter.Mailgun:  `X-Mailgun-Variables: {"sphericon-origin":"test"}`,
		inboundadapter.SNS:      "X-SES-MESSAGE-TAGS: sphericon-origin=test",
	} {
		t.Run(string(source), func(t *testing.T) {
			raw := render(t, messaging.EmailMessage{
				From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
				Origin: &messaging.Origin{Surface: messagesurface.Test}, FeedbackAdapter: source,
			})
			require.Contains(t, raw, "X-Sphericon-Origin: test")
			require.Contains(t, raw, want)
		})
	}
	t.Run("none", func(t *testing.T) {
		raw := render(t, messaging.EmailMessage{
			From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
			Origin: &messaging.Origin{Surface: messagesurface.Test},
		})
		require.Contains(t, raw, "X-Sphericon-Origin: test")
		require.NotContains(t, raw, "Metadata")
		require.NotContains(t, raw, "Mailgun")
		require.NotContains(t, raw, "Message-Tags")
	})
}

func TestBuildMIMEAddsPostmarkCorrelationMetadata(t *testing.T) {
	raw := render(t, messaging.EmailMessage{
		From: "sender@example.com", To: "rcpt@example.com", Subject: "s", Text: "hi",
		Origin: &messaging.Origin{OutboundMessageID: 42}, FeedbackAdapter: inboundadapter.Postmark,
	})
	require.Contains(t, raw, "Message-ID: <om-42@example.com>")
	require.Contains(t, raw, "X-PM-Metadata-Sphericon-Message-Id: <om-42@example.com>")
}
