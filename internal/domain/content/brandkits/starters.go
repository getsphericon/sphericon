package brandkits

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
)

// Starter is one starter Template as it is created: an ordinary Template's name, subject, style and
// document of Email blocks (ADR 0218), the style the Brand kit's and its logo and footer blocks.
type Starter struct {
	Name    string
	Subject string
	Style   emailblocks.Style
	Doc     json.RawMessage
}

// node is one block or inline content of a document.
type node = map[string]any

// typeKey is the key of a block's or an inline's type.
const typeKey = "type"

// Starters builds the four starter Templates (a welcome, a receipt, a digest and a one-button
// message) in the Brand kit's brand: each takes the kit's style, its logo and its footer, so the
// stored Template is the brand as it was when it was made (ADR 0218): the kit is not read again, and
// editing it later never changes these. Names and copy are in the instance locale.
func Starters(k Kit) []Starter {
	return []Starter{
		k.starter(i18n.BrandkitWelcomeName, i18n.BrandkitWelcomeSubject,
			k.logo(),
			heading(1, i18n.T(i18n.BrandkitWelcomeHeading, mergeTags)),
			paragraph(i18n.T(i18n.BrandkitWelcomeBody, nil)),
			k.button(i18n.T(i18n.BrandkitWelcomeButton, nil)),
		),
		k.starter(i18n.BrandkitReceiptName, i18n.BrandkitReceiptSubject,
			k.logo(),
			heading(1, i18n.T(i18n.BrandkitReceiptHeading, nil)),
			paragraph(i18n.T(i18n.BrandkitReceiptBody, nil)),
			paragraph(i18n.T(i18n.BrandkitReceiptOrder, mergeTags)),
			paragraph(i18n.T(i18n.BrandkitReceiptTotal, mergeTags)),
		),
		k.starter(i18n.BrandkitDigestName, i18n.BrandkitDigestSubject,
			k.logo(),
			heading(1, i18n.T(i18n.BrandkitDigestHeading, nil)),
			paragraph(i18n.T(i18n.BrandkitDigestIntro, nil)),
			heading(2, i18n.T(i18n.BrandkitDigestFirstTitle, nil)),
			paragraph(i18n.T(i18n.BrandkitDigestFirstBody, nil)),
			divider(),
			heading(2, i18n.T(i18n.BrandkitDigestSecondTitle, nil)),
			paragraph(i18n.T(i18n.BrandkitDigestSecondBody, nil)),
		),
		k.starter(i18n.BrandkitButtonName, i18n.BrandkitButtonSubject,
			k.logo(),
			paragraph(i18n.T(i18n.BrandkitButtonBody, nil)),
			k.button(i18n.T(i18n.BrandkitButtonButton, nil)),
		),
	}
}

// variableMark sets a merge tag apart in the translated copy, which is then split into its text and
// its variables: the catalogs hold no template syntax of their own, and a document holds a merge tag
// as a variable (ADR 0218), never as Liquid typed into its text.
const variableMark = "\x00"

// mergeTags are the merge tags the copy carries, passed as data marked for inlines.
var mergeTags = map[string]any{
	"FirstName":   variableMark + "first_name" + variableMark,
	"OrderNumber": variableMark + "order_number" + variableMark,
	"Total":       variableMark + "total" + variableMark,
}

func (k Kit) starter(name, subject i18n.ID, blocks ...node) Starter {
	content := slices.DeleteFunc(blocks, func(n node) bool { return n == nil })
	body, err := json.Marshal(content)
	if err != nil {
		// A map of strings and numbers always marshals.
		panic(fmt.Sprintf("brandkit: marshal the %s starter: %v", name.Key(), err))
	}
	raw, err := appendBlocks(body, k.FooterOrDefault())
	if err != nil {
		// The footer was checked as a document when it was saved.
		panic(fmt.Sprintf("brandkit: the footer of the %s starter: %v", name.Key(), err))
	}
	return Starter{
		Name:    i18n.T(name, nil),
		Subject: i18n.T(subject, nil),
		Style:   k.Style(),
		Doc:     raw,
	}
}

// appendBlocks is the document of the blocks of head followed by those of tail.
func appendBlocks(head, tail json.RawMessage) (json.RawMessage, error) {
	var first, second []json.RawMessage
	if err := json.Unmarshal(head, &first); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(tail, &second); err != nil {
		return nil, err
	}
	return json.Marshal(slices.Concat(first, second))
}

// DefaultFooter is the footer of a Workspace that has set none (ADR 0255): two paragraphs, the
// unsubscribe sentence with its link on {{ unsubscribe_url }}, then {{ postal_address }}, in the
// Instance's language.
func DefaultFooter() json.RawMessage {
	raw, err := json.Marshal(defaultFooter())
	if err != nil {
		// A map of strings always marshals.
		panic(fmt.Sprintf("brandkit: marshal the default footer: %v", err))
	}
	return raw
}

func defaultFooter() []node {
	sentence := slices.Concat(
		inlines(i18n.T(i18n.BrandkitFooterUnsubscribeBefore, nil)),
		[]node{{typeKey: "link", "href": "{{ unsubscribe_url }}", "content": inlines(i18n.T(i18n.BrandkitFooterUnsubscribeLink, nil))}},
		inlines(i18n.T(i18n.BrandkitFooterUnsubscribeAfter, nil)),
	)
	return []node{
		{typeKey: "paragraph", "content": sentence},
		paragraph(variableMark + "postal_address" + variableMark),
	}
}

// inlines is translated copy as inline content: its text, and a variable for each merge tag in it.
func inlines(s string) []node {
	var out []node
	for i, part := range strings.Split(s, variableMark) {
		switch {
		case i%2 == 1:
			out = append(out, node{typeKey: "variable", "props": node{"name": part}})
		case part != "":
			out = append(out, node{typeKey: "text", "text": part, "styles": node{}})
		}
	}
	return out
}

func heading(level int, s string) node {
	return node{typeKey: "heading", "props": node{"level": level}, "content": inlines(s)}
}

func paragraph(s string) node {
	return node{typeKey: "paragraph", "content": inlines(s)}
}

func divider() node {
	return node{typeKey: "divider"}
}

// placeholderLink is where a button links when the Brand kit has no website: a name reserved for
// examples, which the lint warns about until the author links the button to a real address
// (ADR 0188).
const placeholderLink = "https://example.com"

// link is where the starters' buttons go: the kit's website, else placeholderLink.
func (k Kit) link() string {
	if k.WebsiteURL == "" {
		return placeholderLink
	}
	return k.WebsiteURL
}

func (k Kit) button(label string) node {
	return node{typeKey: "button", "props": node{"text": label, "url": k.link(), "alignment": "left"}}
}

// logoWidth is the width of the logo in the starters, in pixels.
const logoWidth = 120

// logo is the kit's logo as an image, or nil when it has none.
func (k Kit) logo() node {
	if k.LogoURL == "" {
		return nil
	}
	return node{typeKey: "image", "props": node{
		"url": k.LogoURL, "name": i18n.T(i18n.BrandkitLogoAlt, nil), "textAlignment": "left", "previewWidth": logoWidth,
	}}
}
