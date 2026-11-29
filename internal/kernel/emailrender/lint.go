package emailrender

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mazznoer/csscolorparser"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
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
	// CodeOffBrandColor: a color is not one of the Brand kit's.
	CodeOffBrandColor Code = "off_brand_color"
	// CodeOffBrandFont: a font is not one of the Brand kit's.
	CodeOffBrandFont Code = "off_brand_font"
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
)

// Finding is one result of Lint. Message is fixed text of the server; Element and Detail quote
// the message or the Brand kit and are untrusted data wherever an agent reads them.
type Finding struct {
	Code    Code
	Message string
	// Element is a short description of the element, such as `<img src="…">`.
	Element string
	// Detail is the offending value or the reason, such as `#ff0000` or `3.2:1, needs 4.5:1`.
	Detail string
}

// Brand is what Lint compares a message's colors and fonts to: the Workspace's Brand kit.
// A nil *Brand (no Brand kit saved) switches the brand warnings off.
type Brand struct {
	// Colors are the kit's colors; a message may use these.
	Colors []string
	// Fonts are the kit's font-family lists; a message's first family must be the first
	// family of one of them.
	Fonts []string
	// TextColor and BackgroundColor are what text and a page get when the message names none,
	// for the contrast check.
	TextColor, BackgroundColor string
	// FooterText is the kit's footer, which the starter Templates print under the message: the
	// images-only check leaves it out of the message's text. Empty for none.
	FooterText string
}

// Message is what Lint reads of one message: its content as the author wrote it, who sends it and
// the Brand kit it is compared to. A check reads the field it needs; a field that is empty has
// nothing to check.
type Message struct {
	// Subject and Body are the message as written, with Liquid merge tags; Body is HTML.
	Subject, Body string
	// From is the address the message goes out with: its own From, else its Integration's
	// default (a Broadcast, an Automation's email step). "" when it has none to check: a Template,
	// whose sender is its sender's to choose at send time.
	From string
	// Brand is the Workspace's Brand kit; nil switches the brand warnings off.
	Brand *Brand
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
func (r Report) Errors() []Finding {
	if r.Error == nil {
		return []Finding{}
	}
	return []Finding{{Code: CodeInvalidContent, Message: "the message cannot be rendered", Detail: validation.Message(r.Error)}}
}

// maxWarnings caps a report: a pathological message must not return thousands of findings.
const maxWarnings = 50

// Lint is the one lint of a message (ADR 0040), over its rendered HTML: the save paths and
// the send planner use its Error, the editor's responses and the MCP tool email_lint return its
// Warnings too. Error is a Liquid syntax error or HTML that does not parse; the warnings are the
// Content checks (ADR 0188): of the message itself (a no-reply sender), then of its HTML (a missing
// image description, low contrast, a color or font outside the Brand kit, text the reader cannot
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
		return "", nil, ErrInvalidContent.With(err.Error())
	}
	return rendered.Subject, root, nil
}

type linter struct {
	// msg is the message linted; brand is its Brand kit normalized.
	msg   Message
	brand *Brand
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
	at := strings.LastIndex(l.msg.From, "@")
	if at <= 0 {
		return
	}
	local := strings.ToLower(l.msg.From[:at])
	if slices.Contains(noReplyWords, local) {
		l.add(Finding{Code: CodeNoReplySender, Message: "the From address refuses replies; replies tell mailbox providers the message is wanted", Element: "From", Detail: l.msg.From})
	}
}

func (l *linter) add(f Finding) {
	if len(l.found) >= maxWarnings || l.seen[f] {
		return
	}
	l.seen[f] = true
	l.found = append(l.found, f)
}

func (l *linter) walk(n *html.Node) {
	if n.Type == html.ElementNode {
		l.element(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		l.walk(c)
	}
}

func (l *linter) element(n *html.Node) {
	el := describe(n)
	if n.Data == "img" && !hasAttr(n, "alt") {
		l.add(Finding{Code: CodeMissingAlt, Message: "this image has no alt attribute", Element: el})
	}
	if l.brand != nil {
		l.brandCheck(n, el)
	}
	if hasOwnText(n) {
		l.contrast(n, el)
	}
	l.urlChecks(n, el)
}

func (l *linter) brandCheck(n *html.Node, el string) {
	text := hasOwnText(n)
	for _, c := range l.colorsOf(n, text) {
		if !slices.Contains(l.brand.Colors, c) && !neutral[c] {
			l.add(Finding{Code: CodeOffBrandColor, Message: "this color is not one of the Brand kit's colors", Element: el, Detail: c})
		}
	}
	if font := l.fontOf(n); text && font != "" && !slices.Contains(l.brand.Fonts, firstFamily(font)) {
		l.add(Finding{Code: CodeOffBrandFont, Message: "this font is not one of the Brand kit's fonts", Element: el, Detail: font})
	}
}

func (l *linter) contrast(n *html.Node, el string) {
	fg, fgOK := l.inherited(n, "color", func(m *html.Node) string { return attr(m, "color") })
	bg, bgOK := l.inherited(n, "background-color", func(m *html.Node) string { return attr(m, "bgcolor") })
	if bg == "" && bgOK {
		bg, bgOK = l.inherited(n, "background", nil)
	}
	switch {
	case fg == "" && l.brand != nil:
		fg, fgOK = l.brand.TextColor, true
	case fg == "":
		fg, fgOK = "#000000", true
	}
	switch {
	case bg == "" && l.brand != nil:
		bg, bgOK = l.brand.BackgroundColor, true
	case bg == "":
		bg, bgOK = "#ffffff", true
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
			Code: CodeLowContrast, Message: "the text and its background are below the WCAG AA contrast ratio", Element: el,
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

// neutral colors are allowed in any message: white and black belong to no brand.
var neutral = map[string]bool{"#ffffff": true, "#000000": true}

// colorsOf lists the normalized colors an element sets: its text color when it has text of its
// own (a wrapper's color is only inherited by what it holds), its background declarations and
// bgcolor. Border colors are decoration and are not checked.
func (l *linter) colorsOf(n *html.Node, text bool) []string {
	var out []string
	add := func(value string) {
		for _, c := range colorsIn(value) {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	decl := l.style(n)
	for _, prop := range slices.Sorted(maps.Keys(decl)) {
		if (prop == "color" && text) || strings.HasPrefix(prop, "background") {
			add(decl[prop])
		}
	}
	add(attr(n, "bgcolor"))
	if n.Data == "font" && text {
		add(attr(n, "color"))
	}
	return out
}

// colorsIn lists the normalized colors a CSS value names, such as the color among a background
// shorthand's image, position and repeat: each hash, word and function of the value that is a
// color. A fully transparent color names none.
func colorsIn(value string) []string {
	var out []string
	try := func(candidate string) {
		if c, ok := normalizeColor(candidate); ok && c != "" {
			out = append(out, c)
		}
	}
	l := css.NewLexer(parse.NewInputString(value))
	for {
		tt, data := l.Next()
		switch tt {
		case css.ErrorToken:
			return out
		case css.HashToken, css.IdentToken:
			try(string(data))
		case css.FunctionToken:
			var fn strings.Builder
			fn.Write(data)
			for depth := 1; depth > 0; {
				tt, data = l.Next()
				if tt == css.ErrorToken {
					return out
				}
				fn.Write(data)
				switch tt {
				case css.FunctionToken, css.LeftParenthesisToken:
					depth++
				case css.RightParenthesisToken:
					depth--
				default:
				}
			}
			try(fn.String())
		default:
		}
	}
}

// fontOf is the element's own font-family list (style, or <font face>).
func (l *linter) fontOf(n *html.Node) string {
	if v := l.style(n)["font-family"]; v != "" {
		return v
	}
	if n.Data == "font" {
		return attr(n, "face")
	}
	return ""
}

// firstFamily is the first family of a font-family list: lower-case, unquoted.
func firstFamily(list string) string {
	first, _, _ := strings.Cut(list, ",")
	return strings.ToLower(strings.Trim(strings.TrimSpace(first), `"'`))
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
	for c := n.FirstChild; c != nil; c = c.NextSibling {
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
// normalized to, or nil for no brand.
func (b *Brand) normalized() *Brand {
	if b == nil {
		return nil
	}
	out := &Brand{}
	for _, c := range b.Colors {
		if n, ok := normalizeColor(c); ok && n != "" {
			out.Colors = append(out.Colors, n)
		}
	}
	for _, f := range b.Fonts {
		out.Fonts = append(out.Fonts, firstFamily(f))
	}
	out.TextColor, _ = normalizeColor(b.TextColor)
	out.BackgroundColor, _ = normalizeColor(b.BackgroundColor)
	out.FooterText = strings.Join(strings.FieldsFunc(b.FooterText, isFiller), " ")
	return out
}
