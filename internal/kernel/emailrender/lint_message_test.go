package emailrender_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// A From whose local part is a no-reply word refuses the replies that tell mailbox providers a
// message is wanted (ADR 0188); a word that only starts like one, or no From at all, is not.
func TestLintWarnsOnANoReplySender(t *testing.T) {
	for from, want := range map[string][]string{
		"no-reply@acme.com":     {"no-reply@acme.com"},
		"noreply@acme.com":      {"noreply@acme.com"},
		"DoNotReply@acme.com":   {"donotreply@acme.com"},
		"do-not-reply@acme.com": {"do-not-reply@acme.com"},
		"reply@acme.com":        {},
		"noreplies@acme.com":    {},
		"hello@no-reply.com":    {},
		"":                      {},
	} {
		t.Run(from, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: "<p>Hello</p>", From: sender(from)})
			require.NoError(t, report.Error)
			assert.Equal(t, want, details(report, emailrender.CodeNoReplySender))
		})
	}
}

// The message's own findings come first, so a body that fills the report's cap cannot crowd them out.
func TestLintKeepsTheSenderFindingInAFullReport(t *testing.T) {
	var body strings.Builder
	body.WriteString("<p>{{ unsubscribe_url }} {{ postal_address }}</p>")
	for i := range 80 {
		fmt.Fprintf(&body, `<img src="https://cdn.acme.com/%d.png">`, i)
	}
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body.String(), From: "noreply@acme.com"})
	require.NoError(t, report.Error)
	images := make([]string, 0, 49)
	for i := range 49 {
		images = append(images, fmt.Sprintf(`<img src="https://cdn.acme.com/%d.png">`, i))
	}
	found := elements(report, emailrender.CodeMissingAlt)
	assert.Equal(t, images, found)
	assert.Equal(t, []string{"noreply@acme.com"}, details(report, emailrender.CodeNoReplySender))
}

// sender is the From a message carries for from: none for "", which is no address.
func sender(from string) emailaddress.Address {
	address, err := emailaddress.Parse(from)
	if err != nil {
		return ""
	}
	return address
}
