package emailrender

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/mazznoer/csscolorparser"
	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// Code is what a lint finding is about.
type Code string

const (
	// CodeInvalidContent is the only error: the subject or body cannot render.
	CodeInvalidContent Code = "invalid_content"
	// CodeMissingAlt: an <img> has no alt attribute (alt="" is a decorative image and is fine).
	CodeMissingAlt Code = "missing_alt"
	// CodeLowContrast: text is below the WCAG AA contrast ratio against its background.
	CodeLowContrast Code = "low_contrast"
	// CodeNoReplySender: the From's local part is a no-reply word (ADR 0188).
	CodeNoReplySender Code = "no_reply_sender"
	// CodeReservedHost: a link or an image is at a name reserved for examples and tests
	// (RFC 2606, RFC 6761), such as example.com, unless a merge tag gives its host (ADR 0188).
	CodeReservedHost Code = "reserved_host"
	// CodeHiddenText: an element hidden by inline style holds text, other than the preheader and a
	// block a media query of the message shows (hidden.go).
	CodeHiddenText Code = "hidden_text"
	// CodeHiddenCharacters: the subject or the visible text holds an invisible character used to
	// hide text (hidden.go).
	CodeHiddenCharacters Code = "hidden_characters"
	// CodeInsecureURL: a link or an image is on plain http, not https (ADR 0130, lint_urls.go).
	CodeInsecureURL Code = "insecure_url"
	// CodeURLShortener: a link goes through a URL shortening service, which hides where it goes
	// (ADR 0130, lint_urls.go).
	CodeURLShortener Code = "url_shortener"
	// CodeImagesOnly: the message's visible content is images with no text of its own, the
	// preheader and the footer left out (ADR 0130, lint_images.go).
	CodeImagesOnly Code = "images_only"
	// CodeMissingUnsubscribeURL: the body has no {{ unsubscribe_url }}, so the send adds the
	// unsubscribe line (ADR 0255).
	CodeMissingUnsubscribeURL Code = "missing_unsubscribe_url"
	// CodeMissingPostalAddress: the body has neither {{ postal_address }} nor {{ postal_address_line }}, so the send adds the Postal
	// address (ADR 0255).
	CodeMissingPostalAddress Code = "missing_postal_address"
)

// The footer's merge tags: the unsubscribe link, and the Postal address in its country's layout or
// on one line (ADR 0255).
const (
	UnsubscribeURLTag = "unsubscribe_url"
	PostalAddressTag  = "postal_address"
	// PostalAddressLineTag is the address on one line.
	PostalAddressLineTag = "postal_address_line"
)

// FooterTags is which of the footer's two parts a source uses: either address tag is the address.
type FooterTags struct{ Unsubscribe, Address bool }

// UsedFooterTags is which of the footer's tags a render of the Liquid source reads (liquid.Reads),
// so a tag's name in a comment, a raw block, plain text or as another object's property is none. It
// is the one rule of the lint, the send, the SMS and Telegram bindings and the save of a Template
// (ADR 0255). A document of Email blocks is no Liquid source: its render is.
func UsedFooterTags(source string) FooterTags {
	return FooterTags{
		Unsubscribe: liquid.Reads(source, UnsubscribeURLTag),
		Address:     liquid.Reads(source, PostalAddressTag) || liquid.Reads(source, PostalAddressLineTag),
	}
}

// Any says whether either tag is used.
func (t FooterTags) Any() bool { return t.Unsubscribe || t.Address }

// Finding is one result of Lint. Message is fixed text of the server; Element and Detail quote
// the message and are untrusted data wherever an agent reads them.
type Finding struct {
	Code    Code
	Message string
	// Element is a short description of the element, such as `<img src="…">`.
	Element string
	// Detail is the offending value or the reason, such as `#ff0000` or `3.2:1, needs 4.5:1`.
	Detail string
}

// Brand is what Lint reads of the Workspace's Brand kit: the colors text is read in when the
// message names none. It compares nothing in a message to the kit (ADR 0218). A nil *Brand (no
// Brand kit saved) reads text as black on white.
type Brand struct {
	// TextColor and BackgroundColor are what text and a page get when the message names none,
	// for the contrast check.
	TextColor, BackgroundColor string
}

// Message is what Lint reads of one message: its content as the author wrote it, who sends it and
// the Workspace's Brand kit. A check reads the field it needs; a field that is empty has
// nothing to check.
type Message struct {
	// Subject and Body are the message as written, with Liquid merge tags; Body is HTML.
	Subject, Body string
	// From is the address the message goes out with: its own From, else its Integration's
	// default (a Broadcast, an Automation's email step). "" when it has none to check: a Template,
	// whose sender is its sender's to choose at send time.
	From emailaddress.Address
	// Brand is the Workspace's Brand kit; nil for a Workspace that has saved none.
	Brand *Brand
	// NoFooter is a message with no footer to write: a transactional Template has no Sending
	// source (ADR 0255), so the lint never warns of a missing footer tag in it.
	NoFooter bool
}

// Report is the result of Lint over one message.
type Report struct {
	// Error is non-nil only when the message cannot render (ErrInvalidContent wrapped): it
	// blocks a save and a send.
	Error error
	// Warnings are everything else; they never block anything.
	Warnings []Finding
}

// Errors is the report's Error as the findings that block, what a lint answer lists beside its
// warnings: none for a message that renders, else the one CodeInvalidContent with the reason the
// author is shown.
func (r Report) Errors(l i18n.Language) []Finding {
	if r.Error == nil {
		return []Finding{}
	}
	return []Finding{{Code: CodeInvalidContent, Message: "the message cannot be rendered", Detail: validation.MessageIn(l, r.Error)}}
}

// maxWarnings caps a report: a pathological message must not return thousands of findings.
const maxWarnings = 50

// Lint is the one lint of a message (ADR 0040), over its rendered HTML: the save paths and
// the send planner use its Error, the editor's responses and the MCP tool email_lint_reports_create return its
// Warnings too. Error is a Liquid syntax error or HTML that does not parse; the warnings are the
// Content checks (ADR 0188): of the message itself (a no-reply sender), then of its HTML (a missing
// image description, low contrast, text the reader cannot
// see: hidden text and invisible characters, hidden.go, a link or an image at a name reserved for
// examples or not on https and a link through a URL shortener, lint_urls.go, and a message of
// images with no text, lint_images.go). It runs on the message as the author wrote it, with no
// recipient data: unbound merge tags render empty.
//
// Message weight is deliberately not checked: no first-party source gives a size at which a mail
// client clips or penalizes a message (the only figure found is Beefree's own 80 KB setting).
//
// Contrast follows WCAG 2.2 success criterion 1.4.3 (Contrast (Minimum), Level AA): 4.5:1 for
// text, 3:1 for large text (at least 18 pt, or 14 pt bold), with the relative luminance and
// contrast ratio formulas of https://www.w3.org/TR/WCAG22/#dfn-relative-luminance and
// https://www.w3.org/TR/WCAG22/#dfn-contrast-ratio.
func Lint(msg Message) Report {
	renderedSubject, root, err := renderChecked(msg.Subject, msg.Body)
	if err != nil {
		return Report{Error: err}
	}
	l := linter{msg: msg, brand: msg.Brand.normalized(), seen: map[Finding]bool{}, styles: map[*html.Node]map[string]string{}}
	l.sender()
	if !msg.NoFooter {
		l.footerTags()
	}
	l.walk(root)
	seen := view{pre: l.preheader(root), shown: shownClasses(root)}
	l.hiddenContent(renderedSubject, root, seen)
	l.imagesOnly(root, seen)
	return Report{Warnings: l.found}
}

// Check is Lint's Error alone, for a caller that needs no warnings: it refuses a message that
// cannot render (ErrInvalidContent wrapped).
func Check(subject, body string) error {
	_, _, err := renderChecked(subject, body)
	return err
}

// renderChecked renders the message with no recipient data, checks its HTML and parses it,
// refusing it (ErrInvalidContent wrapped) when it cannot render.
func renderChecked(subject, body string) (renderedSubject string, root *html.Node, err error) {
	rendered, err := RenderEmail(subject, body, map[string]any{})
	if err == nil {
		err = checkHTML(rendered.HTML)
	}
	if err == nil {
		root, err = html.Parse(strings.NewReader(rendered.HTML))
	}
	if err != nil {
		return "", nil, ErrInvalidContent.With(validation.TextOf(err))
	}
	return rendered.Subject, root, nil
}

type linter struct {
	// msg is the message linted; brand is the colors its text is read in when it names none
	// (Brand.normalized).
	msg   Message
	brand Brand
	found []Finding
	seen  map[Finding]bool
	// styles are the inline styles of the elements read so far, parsed (style): a check reads an
	// element's style, and an ancestor's for what it inherits, many times over.
	styles map[*html.Node]map[string]string
}

// style is the element's inline style as property -> value (see parseStyle), parsed once per
// element. The map is shared: no caller writes to it.
func (l *linter) style(n *html.Node) map[string]string {
	if parsed, ok := l.styles[n]; ok {
		return parsed
	}
	parsed := parseStyle(attr(n, "style"))
	l.styles[n] = parsed
	return parsed
}

// noReplyWords are the local parts of a From that refuses replies, lower-case (ADR 0188).
var noReplyWords = []string{"noreply", "no-reply", "donotreply", "do-not-reply"}

// sender checks the message's From, which is beside its HTML. It runs before the walk, so a body
// that fills the report cannot crowd it out.
func (l *linter) sender() {
	local := strings.ToLower(l.msg.From.Local())
	if local == "" {
		return
	}
	if slices.Contains(noReplyWords, local) {
		l.add(Finding{Code: CodeNoReplySender, Message: "the From address refuses replies; replies tell mailbox providers the message is wanted", Element: "From", Detail: l.msg.From.String()})
	}
}

// footerTags warns of each of the footer's two parts the body does not use: a marketing send
// appends the line or the address the body lacks (ADR 0255), so neither blocks. A tag counts as used
// as the send decides it (UsedFooterTags).
func (l *linter) footerTags() {
	for _, f := range FooterFindings(l.msg.Body) {
		l.add(f)
	}
}

// FooterFindings is the warning for each of the footer's two parts the source does not use
// (ADR 0255): the footer check alone, without the rest of the lint, which is about a whole message.
func FooterFindings(source string) []Finding {
	used := UsedFooterTags(source)
	var found []Finding
	if !used.Unsubscribe {
		found = append(found, Finding{Code: CodeMissingUnsubscribeURL, Message: "the message has no {{ unsubscribe_url }}: the send will add an unsubscribe line", Element: "body"})
	}
	if !used.Address {
		found = append(found, Finding{Code: CodeMissingPostalAddress, Message: "the message has no {{ postal_address }} or {{ postal_address_line }}: the send will add the Postal address", Element: "body"})
	}
	return found
}

func (l *linter) add(f Finding) {
	if len(l.found) >= maxWarnings || l.seen[f] {
		return
	}
	l.seen[f] = true
	l.found = append(l.found, f)
}

// walk checks every element below root, in document order.
func (l *linter) walk(root *html.Node) {
	for n := range root.Descendants() {
		if n.Type == html.ElementNode {
			l.element(n)
		}
	}
}

func (l *linter) element(n *html.Node) {
	if n.Data == "img" && !hasAttr(n, "alt") {
		l.add(Finding{Code: CodeMissingAlt, Message: "this image has no alt attribute", Element: describe(n)})
	}
	if hasOwnText(n) {
		l.contrast(n)
	}
	l.urlChecks(n)
}

func (l *linter) contrast(n *html.Node) {
	fg, fgOK := l.inherited(n, "color", func(m *html.Node) string { return attr(m, "color") })
	bg, bgOK := l.inherited(n, "background-color", func(m *html.Node) string { return attr(m, "bgcolor") })
	if bg == "" && bgOK {
		bg, bgOK = l.inherited(n, "background", nil)
	}
	if fg == "" {
		fg, fgOK = l.brand.TextColor, true
	}
	if bg == "" {
		bg, bgOK = l.brand.BackgroundColor, true
	}
	if !fgOK || !bgOK {
		return
	}
	f, ok1 := parseColor(fg)
	b, ok2 := parseColor(bg)
	if !ok1 || !ok2 {
		return
	}
	need, label := 4.5, "4.5:1"
	if l.isLarge(n) {
		need, label = 3, "3:1"
	}
	if ratio := contrastRatio(f, b); ratio < need {
		l.add(Finding{
			Code: CodeLowContrast, Message: "the text and its background are below the WCAG AA contrast ratio", Element: describe(n),
			Detail: fmt.Sprintf("%.1f:1, needs %s", ratio, label),
		})
	}
}

// inherited returns the value of the CSS property on n or its nearest ancestor that sets it
// (falling back to the legacy HTML attribute when legacy is not nil), normalized. A transparent
// value is skipped. ok is false when the nearest value is not a plain color the check can use.
func (l *linter) inherited(n *html.Node, prop string, legacy func(*html.Node) string) (string, bool) {
	for m := n; m != nil; m = m.Parent {
		if m.Type != html.ElementNode {
			continue
		}
		v := l.style(m)[prop]
		if v == "" && legacy != nil {
			v = legacy(m)
		}
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" || v == "transparent" || v == "inherit" || v == "initial" {
			continue
		}
		c, ok := normalizeColor(v)
		if ok && c == "" {
			continue // a transparent color shows what is behind it
		}
		if prop == "background" && !ok {
			return "", false
		}
		return c, ok
	}
	return "", true
}

// isLarge is WCAG's large text: at least 18 pt (24 px), or 14 pt (18.66 px) and bold, from the
// element's own or an ancestor's font-size in px or pt.
func (l *linter) isLarge(n *html.Node) bool {
	size := 0.0
	bold := false
	for m := n; m != nil && (size == 0 || !bold); m = m.Parent {
		if m.Type != html.ElementNode {
			continue
		}
		d := l.style(m)
		if size == 0 {
			size = pixels(d["font-size"])
		}
		if w := d["font-weight"]; !bold && (w == "bold" || w == "bolder" || weightAtLeast700(w)) {
			bold = true
		}
		if m.Data == "b" || m.Data == "strong" || (len(m.Data) == 2 && m.Data[0] == 'h' && m.Data[1] >= '1' && m.Data[1] <= '6') {
			bold = true
		}
	}
	return size >= 24 || (bold && size >= 18.66)
}

func weightAtLeast700(w string) bool {
	n, err := strconv.Atoi(w)
	return err == nil && n >= 700
}

func pixels(v string) float64 {
	v = strings.ToLower(strings.TrimSpace(v))
	switch {
	case strings.HasSuffix(v, "px"):
		f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		if err != nil {
			return 0
		}
		return f
	case strings.HasSuffix(v, "pt"):
		f, err := strconv.ParseFloat(strings.TrimSuffix(v, "pt"), 64)
		if err != nil {
			return 0
		}
		return f * 4 / 3
	}
	return 0
}

func hasOwnText(n *html.Node) bool {
	for c := range n.ChildNodes() {
		if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == key })
}

// describe names an element for the author: its tag, the attribute that identifies it (src of
// an image, href of a link) or the start of its own text.
func describe(n *html.Node) string {
	switch n.Data {
	case "img":
		return fmt.Sprintf(`<img src=%q>`, clip(attr(n, "src"), 80))
	case "a":
		return fmt.Sprintf(`<a href=%q>`, clip(attr(n, "href"), 80))
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			if t := strings.Join(strings.Fields(c.Data), " "); t != "" {
				return fmt.Sprintf("<%s> %q", n.Data, clip(t, 40))
			}
		}
	}
	return "<" + n.Data + ">"
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// normalizeColor turns any CSS color (a hash of 3, 4, 6 or 8 digits, a name, rgb(), hsl() and
// the other functions mazznoer/csscolorparser reads) into #rrggbb: its alpha is not considered.
// A fully transparent color is "" and ok; ok is false for anything that is not a color value
// (a keyword such as currentcolor).
func normalizeColor(v string) (string, bool) {
	c, err := csscolorparser.Parse(strings.TrimSpace(v))
	if err != nil {
		return "", false
	}
	if c.A == 0 {
		return "", true
	}
	r, g, b, _ := c.RGBA255()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), true
}

// parseColor reads a normalized #rrggbb (so its channels are the 8-bit ones normalizeColor kept).
func parseColor(c string) (csscolorparser.Color, bool) {
	parsed, err := csscolorparser.Parse(c)
	if err != nil || c == "" {
		return csscolorparser.Color{}, false
	}
	return parsed, true
}

// luminance is the WCAG relative luminance: the weighted sum of the linearized sRGB channels.
func luminance(c csscolorparser.Color) float64 {
	lin := c.LinearRgb()
	return 0.2126*lin[0] + 0.7152*lin[1] + 0.0722*lin[2]
}

func contrastRatio(a, b csscolorparser.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// normalized returns a copy of the brand with its values in the form the message's values are
// normalized to, or black on white for no brand. A color that cannot be read becomes "", which
// the contrast check skips.
func (b *Brand) normalized() Brand {
	if b == nil {
		return Brand{TextColor: "#000000", BackgroundColor: "#ffffff"}
	}
	out := Brand{}
	out.TextColor, _ = normalizeColor(b.TextColor)
	out.BackgroundColor, _ = normalizeColor(b.BackgroundColor)
	return out
}
