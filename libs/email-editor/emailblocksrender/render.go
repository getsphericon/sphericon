package emailblocksrender

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// The layout of the email, in pixels.
const (
	// width is the email's width, and the editor canvas's (ADR 0218).
	width = 600
	// sidePadding is the space left and right of every row.
	sidePadding = 24
	// indent is how far a block's children and a nested list sit from their parent.
	indent = 24
)

// The colors of the parts no style sets: the rule of a divider and a quote, a caption.
const (
	ruleColor    = "#e5e7eb"
	quoteRule    = "#d1d5db"
	captionColor = "#6b7280"
)

// headingSizes are the font sizes of the three heading levels.
var headingSizes = map[int]string{1: "28px", 2: "22px", 3: "18px"}

// block is one block of a document that passed Check; its id is not read.
type block struct {
	Type     string         `json:"type"`
	Props    map[string]any `json:"props"`
	Content  []inline       `json:"content"`
	Children []block        `json:"children"`
}

// inline is one inline content of a document that passed Check.
type inline struct {
	Type    string         `json:"type"`
	Text    string         `json:"text"`
	Styles  map[string]any `json:"styles"`
	Href    string         `json:"href"`
	Content []inline       `json:"content"`
	Props   map[string]any `json:"props"`
}

// Render checks a document and a style (Check) and renders them to the body of an email: an HTML
// document, light only, with the preview text as its first, hidden element, a 600 px centred
// table with a fixed-width table for Outlook, and one row per top-level block, every style inline.
// Text is HTML-escaped and holds no Liquid (escapeText); the address of a link or a button is written as it is (its Liquid runs
// at send), with the characters around its Liquid tags escaped. A document Check refuses is its
// *ValidationError, and nothing is rendered.
//
// The markup is written with fmt and html.EscapeString, not html/template: the address of a link,
// a button or an image keeps its Liquid tags for the send (attrURL), and html/template's escaping of
// a URL attribute would percent-encode them ({{ cta_url }} becomes %7b%7b%20cta_url%20%7d%7d) and
// replace a tel: address with #ZgotmplZ. Every value written is either checked by Check against the
// schema (colors, fonts, numbers, names) or escaped here.
func Render(doc []byte, style emailblocks.Style, previewText string) (string, error) {
	if err := Check(doc, style); err != nil {
		return "", err
	}
	decoder := json.NewDecoder(bytes.NewReader(doc))
	decoder.UseNumber()
	var blocks []block
	if err := decoder.Decode(&blocks); err != nil {
		return "", fmt.Errorf("decode a checked document: %w", err)
	}
	r := renderer{style: style}
	var rows strings.Builder
	for _, group := range groupLists(blocks) {
		fmt.Fprintf(&rows, `<tr><td style="%s">%s</td></tr>`+"\n",
			rowStyle(style), r.group(group, width-2*sidePadding))
	}
	return fmt.Sprintf(page, style.BackgroundColor, preheader(previewText), width, rows.String()), nil
}

// rowStyle is the style of a row's cell: the message's body style, the one every ordinary block
// inherits.
func rowStyle(style emailblocks.Style) string {
	return fmt.Sprintf("padding:0 %dpx;font-family:%s;color:%s;font-size:16px;line-height:1.5", sidePadding, style.BodyFont, style.TextColor)
}

// paragraph is an ordinary paragraph of the renderer holding markup, already escaped.
func paragraph(markup string) string {
	return `<p style="margin:0 0 12px">` + markup + `</p>`
}

// rowsEnd is what follows the last row of a rendered body.
const rowsEnd = "</table>\n<!--[if mso]>"

// AppendParagraphs is a rendered body with one paragraph per markup (escaped by the caller) added
// as its last rows, each as an ordinary paragraph of the renderer in the style of the body's own
// rows: its fonts and colors, its width and padding. A body that is no render of this package (no
// row to take the style from) gets the paragraphs after it, in the style of the surroundings.
func AppendParagraphs(body string, markups ...string) string {
	if len(markups) == 0 {
		return body
	}
	var plain, rows strings.Builder
	cell := ""
	const open = `<tr><td style="`
	if i := strings.Index(body, open+"padding:0 "); i >= 0 {
		if style, _, ok := strings.Cut(body[i+len(open):], `"`); ok {
			cell = style
		}
	}
	for _, m := range markups {
		plain.WriteString(paragraph(m))
		fmt.Fprintf(&rows, `<tr><td style="%s">%s</td></tr>`+"\n", cell, paragraph(m))
	}
	end := strings.LastIndex(body, rowsEnd)
	if cell == "" || end < 0 {
		return body + plain.String()
	}
	return body[:end] + rows.String() + body[end:]
}

// page is the HTML document around the rows: background, preheader, width, rows.
const page = `<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office" style="color-scheme:light">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="x-apple-disable-message-reformatting">
<meta name="color-scheme" content="light">
<meta name="supported-color-schemes" content="light">
<title></title>
</head>
<body style="margin:0;padding:0;color-scheme:light;background-color:%[1]s">
%[2]s<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="background-color:%[1]s"><tr><td align="center" style="padding:24px 0">
<!--[if mso]><table role="presentation" align="center" width="%[3]d" border="0" cellpadding="0" cellspacing="0"><tr><td><![endif]-->
<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="max-width:%[3]dpx;margin:0 auto">
%[4]s</table>
<!--[if mso]></td></tr></table><![endif]-->
</td></tr></table>
</body>
</html>
`

// preheader is the preview text as the first hidden element of the body, padded with invisible
// characters so that a mail client shows no text of the body after it; nothing without one.
func preheader(text string) string {
	if text == "" {
		return ""
	}
	return `<div style="display:none;overflow:hidden;line-height:1px;opacity:0;max-height:0;max-width:0;mso-hide:all">` +
		html.EscapeString(text) + strings.Repeat("\u00a0\u200c", 90) + "</div>\n"
}

type renderer struct {
	style emailblocks.Style
}

func isList(t string) bool { return t == blockBullet || t == blockNumbered }

// groupLists splits blocks into runs: consecutive list items of one kind form one group (one list),
// and every other block is a group of its own. A numbered item with a start begins a list of its
// own, as it does in the editor.
func groupLists(blocks []block) [][]block {
	var groups [][]block
	for _, b := range blocks {
		last := len(groups) - 1
		continues := last >= 0 && isList(b.Type) && groups[last][0].Type == b.Type
		if continues && (b.Type != blockNumbered || b.Props["start"] == nil) {
			groups[last] = append(groups[last], b)
			continue
		}
		groups = append(groups, []block{b})
	}
	return groups
}

// group renders a run of blocks in room pixels.
func (r renderer) group(group []block, room int) string {
	if isList(group[0].Type) {
		return r.list(group, room)
	}
	b := group[0]
	out := r.block(b, room)
	if len(b.Children) > 0 {
		out += r.indented(b.Children, room-indent)
	}
	return out
}

// indented renders the children of a block other than a list item, indented under it.
func (r renderer) indented(children []block, room int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0"><tr><td style="padding-left:%dpx">`, indent)
	for _, g := range groupLists(children) {
		sb.WriteString(r.group(g, room))
	}
	sb.WriteString(`</td></tr></table>`)
	return sb.String()
}

func (r renderer) list(items []block, room int) string {
	tag := "ul"
	if items[0].Type == blockNumbered {
		tag = "ol"
	}
	start := ""
	if n, ok := number(items[0].Props, "start"); ok && n > 1 {
		start = fmt.Sprintf(` start="%d"`, n)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<%s%s style="margin:0 0 12px;padding-left:%dpx">`, tag, start, indent)
	for _, it := range items {
		fmt.Fprintf(&sb, `<li style="margin:0 0 4px%s">%s`, blockStyle(it.Props), r.inline(it.Content))
		// A list item's children sit inside it: nested list items as a nested list, any other
		// block indented by the item.
		for _, g := range groupLists(it.Children) {
			sb.WriteString(r.group(g, room-indent))
		}
		sb.WriteString(`</li>`)
	}
	fmt.Fprintf(&sb, `</%s>`, tag)
	return sb.String()
}

func (r renderer) block(b block, room int) string {
	style := blockStyle(b.Props)
	switch b.Type {
	case blockHeading:
		level, _ := number(b.Props, "level")
		if level == 0 {
			level = 1
		}
		return fmt.Sprintf(`<h%d style="margin:16px 0 8px;font-family:%s;font-size:%s;line-height:1.3;font-weight:700%s">%s</h%[1]d>`,
			level, r.style.HeadingFont, headingSizes[level], style, r.inline(b.Content))
	case blockQuote:
		return fmt.Sprintf(`<blockquote style="margin:0 0 12px;padding:4px 0 4px 12px;border-left:3px solid %s%s">%s</blockquote>`,
			quoteRule, style, r.inline(b.Content))
	case blockDivider:
		return fmt.Sprintf(`<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="margin:12px 0"><tr><td style="border-top:1px solid %s;font-size:0;line-height:0">&nbsp;</td></tr></table>`, ruleColor)
	case blockImage:
		return r.image(b, room)
	case blockButton:
		return r.button(b)
	default:
		text := r.inline(b.Content)
		if text == "" {
			// An empty paragraph keeps its line: it is the only spacer the schema has.
			text = "&nbsp;"
		}
		return fmt.Sprintf(`<p style="margin:0 0 12px%s">%s</p>`, style, text)
	}
}

// image renders an image at its width in the editor, capped at the room it has, aligned as set,
// with its name as its alt text and its caption under it. An image not chosen yet renders nothing.
//
// An image never resized has no width: BlockNote shows it at its own size, never wider than the
// sheet, and so does the email, its CSS width auto and capped at the room. The width attribute is
// the room, the cap of Word's renderer (Outlook on Windows), which reads no CSS width and would
// draw a picture wider than the room at its own size; it draws such an image at the room's width.
func (r renderer) image(b block, room int) string {
	src := str(b.Props, "url", "")
	if src == "" {
		return ""
	}
	w, width := room, "auto;max-width:100%"
	if pw, ok := number(b.Props, "previewWidth"); ok {
		w = min(w, pw)
		width = fmt.Sprintf("100%%;max-width:%dpx", w)
	}
	align := str(b.Props, "textAlignment", alignLeft)
	margin := map[string]string{"center": "0 auto", "right": "0 0 0 auto"}[align]
	if margin == "" {
		align, margin = alignLeft, "0"
	}
	background := colorStyle("", str(b.Props, "backgroundColor", ""))
	out := fmt.Sprintf(`<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="margin:0 0 12px"><tr><td align="%s" style="text-align:%[1]s%s">`+
		`<img src="%[3]s" alt="%[4]s" width="%[5]d" style="display:block;width:%[6]s;height:auto;margin:%[7]s;border:0;outline:none;text-decoration:none">`,
		align, background, attrURL(src), escapeText(str(b.Props, "name", "")), w, width, margin)
	if caption := str(b.Props, "caption", ""); caption != "" {
		out += fmt.Sprintf(`<p style="margin:6px 0 0;font-size:13px;color:%s">%s</p>`, captionColor, escapeText(caption))
	}
	return out + `</td></tr></table>`
}

// button renders a button as a table, which Outlook draws, in the style's accent color, button text
// color and radius.
func (r renderer) button(b block) string {
	s := r.style
	return fmt.Sprintf(`<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="margin:8px 0 16px"><tr><td align="%s">`+
		`<table role="presentation" border="0" cellpadding="0" cellspacing="0"><tr><td align="center" bgcolor="%s" style="border-radius:%dpx;background-color:%[2]s;padding:12px 24px">`+
		`<a href="%[4]s" target="_blank" style="display:inline-block;font-family:%[5]s;font-size:16px;font-weight:600;line-height:1.2;color:%[6]s;text-decoration:none">%[7]s</a>`+
		`</td></tr></table></td></tr></table>`,
		str(b.Props, "alignment", "center"), s.AccentColor, s.ButtonRadius, attrURL(str(b.Props, "url", "")), s.BodyFont, s.ButtonTextColor,
		escapeText(str(b.Props, "text", "")))
}

func (r renderer) inline(content []inline) string {
	var sb strings.Builder
	for _, in := range content {
		switch in.Type {
		case inlineText:
			sb.WriteString(styled(in.Text, in.Styles))
		case inlineLink:
			fmt.Fprintf(&sb, `<a href="%s" target="_blank" style="color:%s;text-decoration:underline">%s</a>`,
				attrURL(in.Href), r.style.AccentColor, r.inline(in.Content))
		case inlineVariable:
			sb.WriteString(liquid.MergeTagWithDefault(str(in.Props, propName, ""), str(in.Props, propFallback, "")))
		}
	}
	return sb.String()
}

// styled escapes text and wraps it in the tags of its styles; a hard line break (Shift+Enter) is a
// "\n" in the text.
func styled(text string, styles map[string]any) string {
	out := strings.ReplaceAll(escapeText(text), "\n", "<br>")
	for _, s := range []struct{ name, tag string }{
		{styleBold, "strong"}, {styleItalic, "em"}, {styleUnderline, "u"}, {styleStrike, "s"},
	} {
		if styles[s.name] == true {
			out = "<" + s.tag + ">" + out + "</" + s.tag + ">"
		}
	}
	css := colorStyle(str(styles, styleTextColor, ""), str(styles, styleBackground, ""))
	if css != "" {
		out = `<span style="` + strings.TrimPrefix(css, ";") + `">` + out + `</span>`
	}
	return out
}

// escapeText is a text of the document as the body holds it: HTML-escaped, and with every `{` as a
// character reference, so that no text, alone or beside another, is a Liquid tag (ADR 0391).
func escapeText(text string) string {
	return strings.ReplaceAll(html.EscapeString(text), "{", "&#123;")
}

// blockStyle is the style of the props every default block may carry: its alignment and colors,
// each written with a leading semicolon.
func blockStyle(props map[string]any) string {
	out := ""
	if a := str(props, "textAlignment", alignLeft); a != alignLeft {
		out += ";text-align:" + a
	}
	return out + colorStyle(str(props, "textColor", ""), str(props, "backgroundColor", ""))
}

// colorStyle is the CSS of a text and a background color name, BlockNote's default values; the
// "default" color sets nothing.
func colorStyle(text, background string) string {
	out := ""
	if c, ok := colorNamed[text]; ok {
		out += ";color:" + c.Text
	}
	if c, ok := colorNamed[background]; ok {
		out += ";background-color:" + c.Background
	}
	return out
}

// attrURL writes a URL into a double-quoted attribute: escaped, but for its Liquid tags, which are
// kept as they are so that Liquid reads them at send (Check refused a quote or an angle bracket
// inside one).
func attrURL(u string) string {
	var out strings.Builder
	for _, piece := range liquid.Split(u) {
		if piece.Kind == liquid.Text {
			out.WriteString(html.EscapeString(piece.Source))
			continue
		}
		out.WriteString(piece.Source)
	}
	return out.String()
}

func str(m map[string]any, key, fallback string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return fallback
}

// number reads a whole number of pixels or a level from props; a fraction is cut.
func number(m map[string]any, key string) (int, bool) {
	n, ok := m[key].(json.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	if err != nil {
		return 0, false
	}
	return int(f), true
}
