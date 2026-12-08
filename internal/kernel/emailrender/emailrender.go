// Package emailrender renders broadcast/template email content. Bodies are
// email-ready HTML with Liquid merge tags (ADR 0040), rendered by the bounded engine of package
// liquid (ADR 0174): the subject as plain text, the body with every value HTML-escaped. The
// plain-text part is derived from the HTML by the caller, which knows which HTML it sends
// (HTMLToText, FinalHTMLToText). Each step is a maintained library (osteele/liquid,
// k3a/html2text, x/net/html): we don't hand-roll templating or HTML stripping.
//
// Tracking (open pixel, click rewriting, unsubscribe footer) is deliberately NOT
// done here: the caller layers it on AFTER this pipeline so re-parsing can never
// mangle the injected pixel or escape the click-URL query strings.
package emailrender

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/k3a/html2text"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrInvalidContent is what Lint fails with: the subject or body cannot render, so it is refused
// where it is saved and where a send is planned. It is an ordinary refusal, which a caller matches
// with errors.Is; another module refuses content with InvalidContent.
var ErrInvalidContent = validation.Refuse("emailrender: message content cannot be rendered", i18n.ErrorsContentInvalid)

// InvalidContent is ErrInvalidContent for reason, what the author is shown after its message,
// reported against the request field named field ("" for none): the refusal of content that
// cannot render, whichever renderer found the reason.
func InvalidContent(field, reason string) error {
	if field == "" {
		return ErrInvalidContent.With(reason)
	}
	return ErrInvalidContent.On(field).With(reason)
}

// Email is a message rendered for one recipient, ready for tracking and delivery. Its text part is
// the caller's to derive, from this HTML or from the HTML it finally sends.
type Email struct {
	Subject string
	HTML    string
}

// RenderEmail renders subject + HTML body for one recipient: Liquid merge tags (so a {% if %} can
// change the markup per recipient; the subject is plain text and unescaped, body values are
// HTML-escaped). A non-nil error means the Liquid merge tags failed to render — the caller must
// not send that message (sending the raw template to a recipient is worse than not sending).
func RenderEmail(subject, body string, bindings map[string]any) (Email, error) {
	renderedSubject, err := liquid.Render(subject, bindings)
	if err != nil {
		return Email{}, fmt.Errorf("render subject: %w", err)
	}
	renderedBody, err := liquid.RenderHTML(body, bindings)
	if err != nil {
		return Email{}, fmt.Errorf("render body: %w", err)
	}
	return Email{Subject: renderedSubject, HTML: renderedBody}, nil
}

// HTMLToText derives the text/plain part of a send that adds nothing to its rendered HTML (an
// untracked Transactional send): a link reads as its URL, as it always has, and the hidden elements
// (its preheader) are left out, as from every send's text part.
func HTMLToText(markup string) string {
	return toText(markup, false)
}

// FinalHTMLToText derives the text/plain part of a send from its final per-recipient HTML
// (ADR 0056): tracking and the unsubscribe footer are already in it, so a link reads as its text
// followed by the URL it carries and the footer's unsubscribe link and postal address appear as they
// do in the HTML.
func FinalHTMLToText(finalHTML string) string {
	return toText(finalHTML, true)
}

// toText is the derivation both text parts share; final writes a link as its text and URL. The
// style, script and head content is left out, and so is any element whose inline style hides it
// (the open pixel, a preheader; see hidingDeclarations). html2text separates words only where the
// markup has whitespace or a paragraph, heading, list or line break, so the blocks of a body are
// first set apart in the parsed tree (separateBlocks). The spaces that leaves at the ends of a line
// are trimmed.
func toText(markup string, final bool) string {
	lines := strings.Split(rawText(markup, final), "\r\n")
	for i, line := range lines {
		lines[i] = strings.Trim(line, " ")
	}
	return strings.Join(lines, "\r\n")
}

// rawText is html2text's reading of the markup once its tree is prepared; markup that does not
// parse is read as it is.
func rawText(markup string, final bool) string {
	var opts []html2text.Option
	if final {
		opts = append(opts, html2text.WithLinksInnerText())
	}
	doc, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		return html2text.HTML2TextWithOptions(markup, opts...)
	}
	dropHidden(doc)
	separateBlocks(doc)
	var sb strings.Builder
	if err := html.Render(&sb, doc); err != nil {
		return html2text.HTML2TextWithOptions(markup, opts...)
	}
	return html2text.HTML2TextWithOptions(sb.String(), opts...)
}

// blockElements are the elements that stand apart from the text around them: their content is
// never read as one word with their neighbour's.
var blockElements = map[atom.Atom]bool{
	atom.Address: true, atom.Article: true, atom.Aside: true, atom.Blockquote: true,
	atom.Caption: true, atom.Center: true, atom.Dd: true, atom.Div: true, atom.Dl: true,
	atom.Dt: true, atom.Figcaption: true, atom.Figure: true, atom.Footer: true, atom.H1: true,
	atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true, atom.Header: true,
	atom.Hr: true, atom.Li: true, atom.Main: true, atom.Nav: true, atom.Ol: true, atom.P: true,
	atom.Pre: true, atom.Section: true, atom.Table: true, atom.Tbody: true, atom.Td: true,
	atom.Tfoot: true, atom.Th: true, atom.Thead: true, atom.Tr: true, atom.Ul: true,
}

// separateBlocks puts a space, in place, before and after every block element, as the
// indentation of formatted markup would.
func separateBlocks(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && blockElements[c.DataAtom] {
			n.InsertBefore(&html.Node{Type: html.TextNode, Data: " "}, c)
			n.InsertBefore(&html.Node{Type: html.TextNode, Data: " "}, c.NextSibling)
			separateBlocks(c)
			c = c.NextSibling
			continue
		}
		separateBlocks(c)
	}
}

// hidingDeclarations are the inline style declarations (property, value) mail authors use to
// hide an element from the reader while keeping it in the HTML. Only inline styles are read:
// hiding through a class or a <style> rule is not detected. A zero font size is not one of
// them: it is how a layout table removes the gaps between its columns, and the text inside
// sets its own size.
var hidingDeclarations = map[string][]string{
	"display":    {"none"},
	"visibility": {"hidden"},
	"mso-hide":   {"all"},
	"opacity":    {"0"},
}

// hidingOrder is the properties of hidingDeclarations in name order, the order hidingProperties
// reports them in.
var hidingOrder = slices.Sorted(maps.Keys(hidingDeclarations))

// zeroLengths are the values of a zero max-height.
var zeroLengths = []string{"0", "0px", "0pt", "0em"}

// hidesElement reports whether a parsed inline style (parseStyle) hides its element: any of the
// properties hidingProperties lists, the first one found.
func hidesElement(style map[string]string) bool {
	for prop, values := range hidingDeclarations {
		if slices.Contains(values, strings.ToLower(style[prop])) {
			return true
		}
	}
	return clipsToNothing(style)
}

// hidingProperties are the properties by which a parsed inline style (parseStyle) hides its
// element, in name order: each of the hiding declarations it holds, and max-height for a zero
// max-height that clips its content (clipsToNothing). The values are compared lower-case.
func hidingProperties(style map[string]string) []string {
	var out []string
	for _, prop := range hidingOrder {
		if slices.Contains(hidingDeclarations[prop], strings.ToLower(style[prop])) {
			out = append(out, prop)
		}
	}
	if clipsToNothing(style) {
		out = append(out, "max-height")
	}
	return out
}

// clipsToNothing reports whether a parsed inline style has a zero max-height that clips its
// content (overflow:hidden), the shape of a preheader. A zero max-height alone clips nothing.
func clipsToNothing(style map[string]string) bool {
	return slices.Contains(zeroLengths, strings.ToLower(style["max-height"])) && strings.EqualFold(style["overflow"], "hidden")
}

// hiddenByStyle reports whether n is an element whose inline style hides it (hidesElement).
func hiddenByStyle(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	style := attr(n, "style")
	return style != "" && hidesElement(parseStyle(style))
}

// dropHidden removes, in place, every element whose inline style hides it.
func dropHidden(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if hiddenByStyle(c) {
			n.RemoveChild(c)
		} else {
			dropHidden(c)
		}
		c = next
	}
}

// CheckFields is what every save path calls (site API, external API and MCP all reach it through
// the broadcasts and templates modules): it refuses content that cannot render (Check). The body is
// stored as it was written (ADR 0118). A nil field is not provided, so it is not checked.
func CheckFields(subject, body *string) error {
	var s, b string
	if subject != nil {
		s = *subject
	}
	if body != nil {
		b = *body
	}
	return Check(s, b)
}
