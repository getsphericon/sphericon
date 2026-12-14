package outboundmessages

import (
	stdhtml "html"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
)

// The footer of a marketing email is the author's: ordinary paragraphs carrying the merge tags
// {{ unsubscribe_url }} and {{ postal_address }}. The send appends only the part the body lacks
// (ADR 0255).

// postalAddressTag is the merge tag that renders the Workspace's Postal address.
const postalAddressTag = emailrender.PostalAddressTag

// footerTags is which of the footer's two merge tags a body uses. A tag counts as used wherever it
// stands, in a link, a formatted run or a Liquid condition, as the SMS and Telegram bindings decide
// it: by the text of the source, before it is rendered.
type footerTags struct{ unsubscribe, address bool }

func footerTagsOf(body string) footerTags {
	return footerTags{
		unsubscribe: strings.Contains(body, unsubscribeURLTag),
		address:     strings.Contains(body, postalAddressTag),
	}
}

// footerStyle is the style of a paragraph the system appends, the look the unsubscribe footer always
// had.
const footerStyle = `font-size:12px;color:#888888;margin-top:24px`

// missingFooter is the paragraphs a marketing body lacks, to follow it: the unsubscribe line when it
// has no {{ unsubscribe_url }}, then the Postal address when it has no {{ postal_address }}, in the
// Instance's language. A Workspace with no address contributes no address paragraph.
func missingFooter(used footerTags, unsubscribeURL string, address *postaladdress.Address) string {
	var b strings.Builder
	if !used.unsubscribe {
		link := `<a href="` + stdhtml.EscapeString(unsubscribeURL) + `">` + stdhtml.EscapeString(i18n.T(i18n.EmailFooterUnsubscribeLink, nil)) + `</a>`
		b.WriteString(`<p style="` + footerStyle + `">` + i18n.T(i18n.EmailFooterUnsubscribe, map[string]any{"Link": link}) + `</p>`)
	}
	if markup := address.FooterHTML(); !used.address && markup != "" {
		b.WriteString(`<p style="` + footerStyle + `">` + markup + `</p>`)
	}
	return b.String()
}

// addressBinding is the value of {{ postal_address }}: the address as the footer writes it, markup
// the renderer must not escape.
func addressBinding(address *postaladdress.Address) any { return liquid.Raw(address.FooterHTML()) }
