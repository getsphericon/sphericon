package outboundmessages

import (
	stdhtml "html"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// The footer of a marketing email is the author's: ordinary paragraphs carrying the merge tags
// {{ unsubscribe_url }} and {{ postal_address }} or {{ postal_address_line }}. The send appends
// only the part the body lacks (ADR 0255).

// withMissingFooter is the body with the paragraphs it lacks added after its content, in the
// message's own style, as ordinary paragraphs of the renderer: the unsubscribe line when it has no
// {{ unsubscribe_url }}, then the Postal address when it has neither address tag, the app's words
// in English (ADR 0381). A Workspace with no address contributes no address paragraph.
func withMissingFooter(body string, used emailrender.FooterTags, unsubscribeURL string, address *postaladdress.Address) string {
	var paragraphs []string
	if !used.Unsubscribe {
		link := `<a href="` + stdhtml.EscapeString(unsubscribeURL) + `">` + stdhtml.EscapeString(i18n.TIn(i18n.English, i18n.EmailFooterUnsubscribeLink, nil)) + `</a>`
		paragraphs = append(paragraphs, i18n.TIn(i18n.English, i18n.EmailFooterUnsubscribe, map[string]any{"Link": link}))
	}
	if markup := address.FooterHTML(); !used.Address && markup != "" {
		paragraphs = append(paragraphs, markup)
	}
	return emailblocksrender.AppendParagraphs(body, paragraphs...)
}

// bindAddress binds the two address tags to the address as the footer writes it and on one line,
// markup the renderer must not escape. A nil address binds both empty.
func bindAddress(bindings map[string]any, address *postaladdress.Address) {
	bindings[emailrender.PostalAddressTag] = rawOrEmpty(address.FooterHTML())
	bindings[emailrender.PostalAddressLineTag] = rawOrEmpty(address.FooterLineHTML())
}

// rawOrEmpty binds markup as it is, and nothing as an empty string: a raw value is never empty to
// Liquid, so a variable's fallback would not show (ADR 0391).
func rawOrEmpty(markup string) any {
	if markup == "" {
		return ""
	}
	return liquid.Raw(markup)
}
