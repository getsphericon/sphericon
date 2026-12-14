package emailrender_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
)

// A representative email body: tables, an inline style, a merge tag and a link.
const sampleHTML = `<table role="presentation" width="100%"><tbody><tr><td style="color:#222">
<p>Hello {{ first_name }}, welcome!</p>
<br>
<a href="https://example.com/sale">Shop now</a>
<img src="https://example.com/logo.png" alt="Logo">
</td></tr></tbody></table>`

// An Automation's email binds the Event its Enrollment began on as `event` (#752): the lint, which
// renders with no recipient data, takes its tags, a property named in brackets, a condition on one
// and a filter on one, as it takes the Contact's.
func TestLintTakesTheTriggeringEventsMergeTags(t *testing.T) {
	body := `<p>Your payment of {{ event.properties.amount }} for {{ event.properties["plan name"] }} failed.</p>` +
		`{% if event.properties.amount %}<p>{{ event.properties.amount | upcase }}</p>{% endif %}`

	report := emailrender.Lint(emailrender.Message{Subject: "Your {{ event.action }}", Body: body})

	require.NoError(t, report.Error)
	assert.Empty(t, withoutFooterWarnings(report.Warnings), "no finding but the footer tags the send supplies")
}

func TestRenderEmailHTML(t *testing.T) {
	out, err := emailrender.RenderEmail("Hi {{ first_name }}", sampleHTML, map[string]any{
		"first_name": "Alex",
	})
	require.NoError(t, err)

	assert.Equal(t, "Hi Alex", out.Subject)
	assert.Contains(t, out.HTML, "Hello Alex, welcome!")
	assert.NotContains(t, out.HTML, "{{")
	assert.Contains(t, out.HTML, "https://example.com/sale")
	text := emailrender.HTMLToText(out.HTML)
	assert.Contains(t, text, "Hello Alex, welcome!")
}

func TestLintAcceptsRenderableContent(t *testing.T) {
	require.NoError(t, emailrender.Lint(emailrender.Message{Subject: "Hi {{ first_name }}", Body: sampleHTML}).Error, "unbound merge tags are fine")
	require.NoError(t, emailrender.Lint(emailrender.Message{Subject: "s", Body: ""}).Error, "an empty body parses")
	require.NoError(t, emailrender.Lint(emailrender.Message{Subject: "s", Body: "plain <b>text</b> with <!-- a comment --> and &amp; entities"}).Error)
}

func TestLintRefusesWhatCannotRender(t *testing.T) {
	for name, tc := range map[string]struct{ subject, body, reason string }{
		"liquid error in the subject": {"{% if %}", sampleHTML, "render subject"},
		"liquid error in the body":    {"s", "<p>{% if %}broken</p>", "render body"},
		"tag left open at the end":    {"s", "<p>hi</p><div class=\"a\"", "html"},
		"element never closed":        {"s", "<div><span>hi</div>", "<span> is never closed"},
		"end tag that closes nothing": {"s", "<p>hi</p></div>", "</div> closes nothing"},
		"unclosed container":          {"s", "<table><tr><td>hi</td></tr>", "<table> is never closed"},
	} {
		t.Run(name, func(t *testing.T) {
			err := emailrender.Lint(emailrender.Message{Subject: tc.subject, Body: tc.body}).Error
			require.ErrorIs(t, err, emailrender.ErrInvalidContent)
			assert.ErrorContains(t, err, tc.reason)
		})
	}
}
