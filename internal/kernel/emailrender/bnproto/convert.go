// Package bnproto is a PROTOTYPE, throwaway: a sketch of a converter from a BlockNote document
// (`Block[]` JSON) to email HTML. Nothing in the send path calls it; it answers how much a renderer
// of that format written in Go costs.
package bnproto

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Stand-ins for the document style a Brand kit would give.
const (
	containerWidth = 600
	sidePadding    = 24
	indentStep     = 24
	accentColor    = "#1c7ed6"
	buttonText     = "#ffffff"
	buttonRadius   = 6
	textColor      = "#1f2937"
	pageColor      = "#f4f4f5"
	fontStack      = "-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif"
)

// BlockNote's named colours with its own default hex values (`COLORS_DEFAULT` of @blocknote/core
// 0.57.1), the light ones: the email is read on white.
var colors = map[string]struct{ text, background string }{
	"gray":   {"#9b9a97", "#ebeced"},
	"brown":  {"#64473a", "#e9e5e3"},
	"red":    {"#e03e3e", "#fbe4e4"},
	"orange": {"#d9730d", "#f6e9d9"},
	"yellow": {"#dfab01", "#fbf3db"},
	"green":  {"#4d6461", "#ddedea"},
	"blue":   {"#0b6e99", "#ddebf1"},
	"purple": {"#6940a5", "#eae4f2"},
	"pink":   {"#ad1a72", "#f4dfeb"},
}

// Block is one BlockNote block as `editor.document` holds it.
type Block struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Props    map[string]any `json:"props"`
	Content  []Inline       `json:"content"`
	Children []Block        `json:"children"`
}

// Inline is a piece of a block's content: styled text, a link (holding styled text) or a variable.
type Inline struct {
	Type    string         `json:"type"`
	Text    string         `json:"text"`
	Styles  map[string]any `json:"styles"`
	Href    string         `json:"href"`
	Content []Inline       `json:"content"`
	Props   map[string]any `json:"props"`
}

// Convert renders a document to a whole email HTML page.
func Convert(doc []byte) (string, error) {
	var blocks []Block
	if err := json.Unmarshal(doc, &blocks); err != nil {
		return "", fmt.Errorf("decode document: %w", err)
	}
	inner := containerWidth - 2*sidePadding
	var rows strings.Builder
	for _, group := range groupLists(blocks) {
		fmt.Fprintf(&rows, `<tr><td style="padding:0 %dpx;font-family:%s;color:%s;font-size:16px;line-height:1.5">%s</td></tr>`+"\n",
			sidePadding, fontStack, textColor, renderGroup(group, inner))
	}
	return fmt.Sprintf(page, pageColor, pageColor, containerWidth, rows.String()), nil
}

const page = `<!DOCTYPE html>
<html lang="en" xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="x-apple-disable-message-reformatting">
<title></title>
</head>
<body style="margin:0;padding:0;background-color:%s">
<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="background-color:%s"><tr><td align="center" style="padding:24px 8px">
<!--[if mso]><table role="presentation" align="center" width="%[3]d" border="0" cellpadding="0" cellspacing="0"><tr><td><![endif]-->
<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="max-width:%[3]dpx;margin:0 auto;background-color:#ffffff">
<tr><td style="height:24px;font-size:0;line-height:0">&nbsp;</td></tr>
%[4]s<tr><td style="height:24px;font-size:0;line-height:0">&nbsp;</td></tr>
</table>
<!--[if mso]></td></tr></table><![endif]-->
</td></tr></table>
</body>
</html>
`

func isList(t string) bool { return t == "bulletListItem" || t == "numberedListItem" }

// groupLists splits blocks into runs: consecutive list items of one kind form one group (one
// `<ul>` or `<ol>`), every other block is a group of its own.
func groupLists(blocks []Block) [][]Block {
	var groups [][]Block
	for _, b := range blocks {
		last := len(groups) - 1
		if isList(b.Type) && last >= 0 && groups[last][0].Type == b.Type {
			groups[last] = append(groups[last], b)
			continue
		}
		groups = append(groups, []Block{b})
	}
	return groups
}

// renderGroup renders a run of blocks in width pixels.
func renderGroup(group []Block, width int) string {
	if isList(group[0].Type) {
		return renderList(group, width)
	}
	b := group[0]
	out := renderBlock(b, width)
	if len(b.Children) > 0 {
		out += renderChildren(b.Children, width-indentStep)
	}
	return out
}

// renderChildren renders the children of a non-list block indented below it.
func renderChildren(children []Block, width int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<div style="padding-left:%dpx">`, indentStep)
	for _, g := range groupLists(children) {
		sb.WriteString(renderGroup(g, width))
	}
	sb.WriteString(`</div>`)
	return sb.String()
}

func renderList(items []Block, width int) string {
	tag := "ul"
	if items[0].Type == "numberedListItem" {
		tag = "ol"
	}
	var sb strings.Builder
	start := ""
	if s, ok := items[0].Props["start"].(float64); ok && s > 1 {
		start = fmt.Sprintf(` start="%d"`, int(s))
	}
	fmt.Fprintf(&sb, `<%s%s style="margin:0 0 12px;padding-left:%dpx">`, tag, start, indentStep)
	for _, it := range items {
		fmt.Fprintf(&sb, `<li style="margin:0 0 4px;%s">%s`, blockStyle(it.Props), renderInline(it.Content))
		// A list item's children: nested list items become a nested list, any other block sits
		// indented inside the item.
		for _, g := range groupLists(it.Children) {
			sb.WriteString(renderGroup(g, width-indentStep))
		}
		sb.WriteString(`</li>`)
	}
	fmt.Fprintf(&sb, `</%s>`, tag)
	return sb.String()
}

// blockStyle is the block-level props every default block carries: alignment and colours.
func blockStyle(props map[string]any) string {
	var s []string
	if a, _ := props["textAlignment"].(string); a != "" && a != "left" {
		s = append(s, "text-align:"+a)
	}
	if c, ok := colors[str(props, "textColor")]; ok {
		s = append(s, "color:"+c.text)
	}
	if c, ok := colors[str(props, "backgroundColor")]; ok {
		s = append(s, "background-color:"+c.background)
	}
	return strings.Join(s, ";")
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return v
}

var headingSize = map[float64]string{1: "28px", 2: "22px", 3: "18px"}

func renderBlock(b Block, width int) string {
	style := blockStyle(b.Props)
	switch b.Type {
	case "paragraph":
		text := renderInline(b.Content)
		if text == "" {
			// An empty paragraph keeps its line: it is the only spacer the schema has.
			text = "&nbsp;"
		}
		return fmt.Sprintf(`<p style="margin:0 0 12px;%s">%s</p>`, style, text)
	case "heading":
		level, _ := b.Props["level"].(float64)
		size, ok := headingSize[level]
		if !ok {
			level, size = 3, headingSize[3]
		}
		return fmt.Sprintf(`<h%d style="margin:16px 0 8px;font-size:%s;line-height:1.3;font-weight:700;%s">%s</h%[1]d>`,
			int(level), size, style, renderInline(b.Content))
	case "quote":
		return fmt.Sprintf(`<blockquote style="margin:0 0 12px;padding:4px 0 4px 12px;border-left:3px solid #d1d5db;color:#4b5563;%s">%s</blockquote>`,
			style, renderInline(b.Content))
	case "divider":
		return `<table role="presentation" width="100%" border="0" cellpadding="0" cellspacing="0" style="margin:12px 0"><tr><td style="border-top:1px solid #e5e7eb;font-size:0;line-height:0">&nbsp;</td></tr></table>`
	case "image":
		return renderImage(b, width)
	case "button":
		return renderButton(b)
	default:
		// A block of a type the schema does not have: never sent silently in production; skipped here.
		return fmt.Sprintf(`<!-- unknown block %s -->`, html.EscapeString(b.Type))
	}
}

func renderImage(b Block, width int) string {
	url := str(b.Props, "url")
	if url == "" {
		return ""
	}
	w := width
	if pw, ok := b.Props["previewWidth"].(float64); ok && int(pw) < w {
		w = int(pw)
	}
	align := str(b.Props, "textAlignment")
	if align == "" || align == "justify" {
		align = "left"
	}
	out := fmt.Sprintf(`<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="margin:0 0 12px"><tr><td align="%s">`+
		`<img src="%s" alt="%s" width="%d" style="display:block;width:100%%;max-width:%dpx;height:auto;border:0;outline:none;text-decoration:none">`,
		align, html.EscapeString(url), html.EscapeString(str(b.Props, "name")), w, w)
	if c := str(b.Props, "caption"); c != "" {
		out += fmt.Sprintf(`<p style="margin:6px 0 0;font-size:13px;color:#6b7280">%s</p>`, html.EscapeString(c))
	}
	return out + `</td></tr></table>`
}

func renderButton(b Block) string {
	align := str(b.Props, "alignment")
	if align == "" {
		align = "center"
	}
	return fmt.Sprintf(`<table role="presentation" width="100%%" border="0" cellpadding="0" cellspacing="0" style="margin:8px 0 16px"><tr><td align="%s">`+
		`<table role="presentation" border="0" cellpadding="0" cellspacing="0"><tr><td align="center" bgcolor="%s" style="border-radius:%dpx;background-color:%s">`+
		`<a href="%s" target="_blank" style="display:inline-block;padding:12px 24px;font-family:%s;font-size:16px;font-weight:600;line-height:1.2;color:%s;text-decoration:none;border-radius:%dpx">%s</a>`+
		`</td></tr></table></td></tr></table>`,
		align, accentColor, buttonRadius, accentColor, html.EscapeString(str(b.Props, "url")), fontStack, buttonText, buttonRadius,
		html.EscapeString(str(b.Props, "text")))
}

// A variable's name as Liquid takes it; anything else is not written into the template.
var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*$`)

func renderInline(content []Inline) string {
	var sb strings.Builder
	for _, in := range content {
		switch in.Type {
		case "text":
			sb.WriteString(styled(in.Text, in.Styles))
		case "link":
			fmt.Fprintf(&sb, `<a href="%s" target="_blank" style="color:%s;text-decoration:underline">%s</a>`,
				html.EscapeString(in.Href), accentColor, renderInline(in.Content))
		case "variable":
			if name := str(in.Props, "name"); variableName.MatchString(name) {
				fmt.Fprintf(&sb, "{{ %s }}", name)
			}
		}
	}
	return sb.String()
}

// styled escapes text and wraps it in the tags of its styles; a hard line break (Shift+Enter) is
// a "\n" in the text.
func styled(text string, styles map[string]any) string {
	out := strings.ReplaceAll(html.EscapeString(text), "\n", "<br>")
	if styles["bold"] == true {
		out = "<strong>" + out + "</strong>"
	}
	if styles["italic"] == true {
		out = "<em>" + out + "</em>"
	}
	if styles["underline"] == true {
		out = "<u>" + out + "</u>"
	}
	if styles["strike"] == true {
		out = "<s>" + out + "</s>"
	}
	var css []string
	if c, ok := colors[str(styles, "textColor")]; ok {
		css = append(css, "color:"+c.text)
	}
	if c, ok := colors[str(styles, "backgroundColor")]; ok {
		css = append(css, "background-color:"+c.background)
	}
	if len(css) > 0 {
		out = `<span style="` + strings.Join(css, ";") + `">` + out + `</span>`
	}
	return out
}
