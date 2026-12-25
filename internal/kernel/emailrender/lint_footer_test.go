package emailrender_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
)

// A marketing message without a footer tag is warned, not refused: the send adds what it lacks
// (ADR 0255).
func TestLintWarnsOfAFooterTagTheSendWillSupply(t *testing.T) {
	body, none := []string{"body"}, []string{}
	for name, tc := range map[string]struct {
		body                  string
		wantLink, wantAddress []string
	}{
		"neither tag":               {`<p>Hi</p>`, body, body},
		"only the link":             {`<p><a href="{{ unsubscribe_url }}">Leave</a></p>`, none, body},
		"only the one-line address": {`<p>{{ postal_address_line }}</p>`, body, none},
		"only the address":          {`<p>{{ postal_address }}</p>`, body, none},
		"both tags":                 {`<p><a href="{{ unsubscribe_url }}">Leave</a></p><p>{{ postal_address }}</p>`, none, none},
		"tags in a condition":       {`{% if first_name %}<a href="{{ unsubscribe_url }}">x</a>{{ postal_address }}{% endif %}<p>Hi</p>`, none, none},
		"the tags as a condition":   {`{% if postal_address %}x{% endif %}{% if unsubscribe_url %}y{% endif %}`, none, none},
		"a filtered output":         {`{{ unsubscribe_url | escape }}{{ postal_address | default: "" }}`, none, none},
		"the names as text":         {`<p>Write unsubscribe_url and postal_address here</p>`, body, body},
		"the tags in a comment":     {`{% comment %}{{ unsubscribe_url }}{{ postal_address }}{% endcomment %}`, body, body},
		"the tags in a raw block":   {`{% raw %}{{ unsubscribe_url }}{{ postal_address }}{% endraw %}`, body, body},
		"another's property":        {`{{ event.properties.unsubscribe_url }}{{ event.properties.postal_address }}`, body, body},
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: tc.body})

			require.NoError(t, report.Error)
			assert.Equal(t, tc.wantLink, elements(report, emailrender.CodeMissingUnsubscribeURL))
			assert.Equal(t, tc.wantAddress, elements(report, emailrender.CodeMissingPostalAddress))
		})
	}
}

// withoutFooterWarnings is the findings but the two of the footer's tags, which a test of another
// check does not write into its message.
func withoutFooterWarnings(findings []emailrender.Finding) []emailrender.Finding {
	return slices.DeleteFunc(slices.Clone(findings), func(f emailrender.Finding) bool {
		return f.Code == emailrender.CodeMissingUnsubscribeURL || f.Code == emailrender.CodeMissingPostalAddress
	})
}
