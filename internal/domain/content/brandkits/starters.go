package brandkits

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// Starter is one starter Template as it is created: an ordinary Template's name, subject and
// editor document, with the Brand kit's values already written into the document.
type Starter struct {
	Name    string
	Subject string
	Doc     json.RawMessage
}

// node is one node of the editor's JSON document.
type node = map[string]any

// Starters builds the four starter Templates (a welcome, a receipt, a digest and a one-button
// message) in the Brand kit's brand. The values go into the documents' `style` attributes, so
// the stored body is the brand as it was when the Template was made (ADR 0040): the kit is not
// read again, and editing it later never changes these. Names and copy are in the instance
// locale.
func Starters(k Kit) []Starter {
	return []Starter{
		k.starter(i18n.BrandkitWelcomeName, i18n.BrandkitWelcomeSubject,
			k.logo(),
			k.heading(1, i18n.T(i18n.BrandkitWelcomeHeading, mergeTags)),
			k.paragraph(i18n.T(i18n.BrandkitWelcomeBody, nil)),
			k.button(i18n.T(i18n.BrandkitWelcomeButton, nil)),
		),
		k.starter(i18n.BrandkitReceiptName, i18n.BrandkitReceiptSubject,
			k.logo(),
			k.heading(1, i18n.T(i18n.BrandkitReceiptHeading, nil)),
			k.paragraph(i18n.T(i18n.BrandkitReceiptBody, nil)),
			k.paragraph(i18n.T(i18n.BrandkitReceiptOrder, mergeTags)),
			k.paragraph(i18n.T(i18n.BrandkitReceiptTotal, mergeTags)),
		),
		k.starter(i18n.BrandkitDigestName, i18n.BrandkitDigestSubject,
			k.logo(),
			k.heading(1, i18n.T(i18n.BrandkitDigestHeading, nil)),
			k.paragraph(i18n.T(i18n.BrandkitDigestIntro, nil)),
			k.heading(2, i18n.T(i18n.BrandkitDigestFirstTitle, nil)),
			k.paragraph(i18n.T(i18n.BrandkitDigestFirstBody, nil)),
			rule(),
			k.heading(2, i18n.T(i18n.BrandkitDigestSecondTitle, nil)),
			k.paragraph(i18n.T(i18n.BrandkitDigestSecondBody, nil)),
		),
		k.starter(i18n.BrandkitButtonName, i18n.BrandkitButtonSubject,
			k.logo(),
			k.paragraph(i18n.T(i18n.BrandkitButtonBody, nil)),
			k.button(i18n.T(i18n.BrandkitButtonButton, nil)),
		),
	}
}

// mergeTags are the Liquid tags the copy carries, passed as data so the catalogs hold no
// template syntax of their own.
var mergeTags = map[string]any{
	"FirstName":   "{{ first_name }}",
	"OrderNumber": "{{ order_number }}",
	"Total":       "{{ total }}",
}

func (k Kit) starter(name, subject i18n.ID, nodes ...node) Starter {
	content := slices.DeleteFunc(nodes, func(n node) bool { return n == nil })
	if k.FooterText != "" {
		content = append(content, rule(), k.footer())
	}
	section := element("section", styled("background-color:"+k.BackgroundColor), content...)
	doc := element("doc", nil, element("container", nil, section))
	raw, err := json.Marshal(doc)
	if err != nil {
		// A map of strings and numbers always marshals.
		panic(fmt.Sprintf("brandkit: marshal the %s starter: %v", name.Key(), err))
	}
	return Starter{
		Name:    i18n.T(name, nil),
		Subject: i18n.T(subject, nil),
		Doc:     raw,
	}
}

// element is a node of the given type; attrs and content are left out when empty.
func element(typ string, attrs node, content ...node) node {
	n := node{"type": typ}
	if len(attrs) > 0 {
		n["attrs"] = attrs
	}
	if len(content) > 0 {
		n["content"] = content
	}
	return n
}

// styled is the attributes of a node that carries only an inline style.
func styled(style string) node {
	return node{"style": style}
}

func text(s string) node {
	return node{"type": "text", "text": s}
}

func (k Kit) heading(level int, s string) node {
	attrs := node{
		"level": level,
		"style": fmt.Sprintf("color:%s;font-family:%s", k.TextColor, k.HeadingFont),
	}
	return element("heading", attrs, text(s))
}

func (k Kit) paragraph(s string) node {
	return element("paragraph", styled(fmt.Sprintf("color:%s;font-family:%s", k.TextColor, k.BodyFont)), text(s))
}

func (k Kit) footer() node {
	style := fmt.Sprintf("color:%s;font-family:%s;font-size:12px", k.TextColor, k.BodyFont)
	return element("paragraph", styled(style), text(k.FooterText))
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
	attrs := node{
		"href":      k.link(),
		"alignment": "left",
		"style": fmt.Sprintf("background-color:%s;color:%s;border-radius:%dpx;font-family:%s",
			k.AccentColor, k.ButtonTextColor, k.ButtonRadius, k.BodyFont),
	}
	return element("button", attrs, text(label))
}

func rule() node {
	return element("horizontalRule", nil)
}

// logo is the kit's logo as an image, or nil when it has none.
func (k Kit) logo() node {
	if k.LogoURL == "" {
		return nil
	}
	attrs := node{"src": k.LogoURL, "alt": i18n.T(i18n.BrandkitLogoAlt, nil), "alignment": "left", "width": "120", "height": "auto"}
	return element("image", attrs)
}
