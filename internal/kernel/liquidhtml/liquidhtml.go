// Package liquidhtml reads the markup of an HTML template before its merge tags render, so that
// what a message may carry is read from every branch of it. Each Liquid tag and output is set aside
// behind a placeholder that is plain text to HTML, so a quote or a `>` inside one does not end the
// markup around it, and the content of a comment block, which is never sent, is dropped. The
// reading is a tokenizer's: it has no nesting limit and no content it fails on. Its own nesting is
// fixed (markup inside a comment, an attribute value or a tag's literal is read once, one level
// down), so beyond cutting the source at its tags (libs/liquid) it reads each byte a fixed number
// of times.
package liquidhtml

import (
	"cmp"
	"crypto/rand"
	stdhtml "html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/libs/liquid"
)

// Template is an HTML template with its merge tags set aside.
type Template struct {
	// Marked is the source with a placeholder where each merge tag stood.
	Marked string
	// Branched is set when the template holds a `{% %}` tag, so what one recipient gets may be
	// only a part of the markup.
	Branched bool
	tags     []string
	// key is in every placeholder of this Parse, so no text of the author is taken for one.
	key string
}

var (
	// placeholder is what stands for a merge tag: letters and digits alone, so it may open a tag
	// name and ends no attribute. It holds the key of its Parse and the tag's place.
	placeholder = regexp.MustCompile(`zzlq([a-z2-7]{26})n(\d+)qlzz`)
	tagName     = regexp.MustCompile(`^\{%-?\s*(\w+)`)
	// commentOpener is what a tokenizer begins a comment or a doctype at.
	commentOpener = regexp.MustCompile(`<(?:[!?]|/[^A-Za-z])`)
	styleEnd      = regexp.MustCompile(`(?i)</style`)
	// rawOutput is the filter that writes a value as markup.
	rawOutput = regexp.MustCompile(`\|\s*safe\b`)
	literal   = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	attribute = regexp.MustCompile(`([^\s/>][^\s/>=]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]*)))?`)
)

const space = " \t\n\f\r"

// Parse sets the merge tags of source aside.
func Parse(source string) Template {
	parts := liquid.Split(source)
	t := Template{key: strings.ToLower(rand.Text())}
	var b strings.Builder
	// open is false once a comment block had no end: no later one has either.
	raw, open, trimNext := false, true, false
	for i := 0; i < len(parts); i++ {
		if i%2 == 0 {
			text := parts[i]
			if trimNext {
				text = strings.TrimLeft(text, space)
			}
			if i+1 < len(parts) && (strings.HasPrefix(parts[i+1], "{%-") || strings.HasPrefix(parts[i+1], "{{-")) {
				text = strings.TrimRight(text, space)
			}
			b.WriteString(text)
			continue
		}
		tag := parts[i]
		name := nameOf(tag)
		if name == "comment" && !raw && open {
			end := endOfComment(parts, i)
			if end != -1 {
				i = end
				trimNext = strings.HasSuffix(parts[end], "-%}")
				continue
			}
			open = false
		}
		raw = name == "raw" || (raw && name != "endraw")
		trimNext = strings.HasSuffix(tag, "-%}") || strings.HasSuffix(tag, "-}}")
		t.Branched = t.Branched || strings.HasPrefix(tag, "{%")
		b.WriteString("zzlq" + t.key + "n" + strconv.Itoa(len(t.tags)) + "qlzz")
		t.tags = append(t.tags, tag)
	}
	t.Marked = b.String()
	return t
}

// nameOf is the name of a `{% %}` tag, "" for an output.
func nameOf(tag string) string {
	if m := tagName.FindStringSubmatch(tag); m != nil {
		return m[1]
	}
	return ""
}

// endOfComment is the place in parts of the tag that closes the comment block opened at open, -1
// when none does.
func endOfComment(parts []string, open int) int {
	for i := open + 2; i < len(parts); i += 2 {
		if nameOf(parts[i]) == "endcomment" {
			return i
		}
	}
	return -1
}

// Restore puts the merge tags back into a piece of Marked.
func (t Template) Restore(s string) string {
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		if i, ok := t.index(m); ok {
			return t.tags[i]
		}
		return m
	})
}

// index is the place in tags of the tag a placeholder stands for; false for a text of the author
// shaped like one.
func (t Template) index(mark string) (int, bool) {
	m := placeholder.FindStringSubmatch(mark)
	i, err := strconv.Atoi(m[2])
	return i, m[1] == t.key && err == nil && i < len(t.tags)
}

// Kind is what a Token is.
type Kind int

const (
	// StartTag is an element's opening tag, with its attributes.
	StartTag Kind = iota
	// EndTag is an element's closing tag.
	EndTag
	// Text is a run of text, its merge tags in place.
	Text
	// Written is markup a merge tag writes, which the template does not show: each recipient's
	// data decides it.
	Written
	// Style is what follows a `style` start tag up to its end, as a style sheet reads it: nothing
	// in it is markup to CSS. Its markup is read as well.
	Style
)

// Token is one piece of the template's markup.
type Token struct {
	Kind Kind
	// Name is the element's name, lower case.
	Name string
	// Attrs are the attributes of a StartTag in the order written, a repeated one included:
	// branches may each write one.
	Attrs []Attr
	// Text is a Text's or a Style's text, or a Written's markup as the template has it.
	Text string
}

// Attr is one attribute: its name in lower case and its value, character references read and merge
// tags in place.
type Attr struct{ Name, Value string }

// Walk calls visit for every piece of the template's markup, in order. A comment that may be
// markup is read as markup: a conditional comment of Outlook, and one a merge tag opens or closes.
// So are the string literals of a merge tag that hold markup.
func (t Template) Walk(visit func(Token)) {
	t.walk(t.Marked, false, visit)
	for _, tag := range t.tags {
		if rawOutput.MatchString(tag) {
			visit(Token{Kind: Written, Text: tag})
		}
		for _, l := range literal.FindAllString(tag, -1) {
			if inner := l[1 : len(l)-1]; strings.Contains(inner, "<") {
				// Liquid renders no literal again, so a literal's own tags are not looked into.
				read := Parse(inner)
				read.walk(read.Marked, false, visit)
			}
		}
	}
}

// walk reads a piece of Marked. A nested piece is markup found inside a comment or an attribute
// value: it holds no comment opener, and nothing inside it is read again.
func (t Template) walk(marked string, nested bool, visit func(Token)) {
	sheets := t.styleSheets(marked)
	at := 0
	z := html.NewTokenizer(strings.NewReader(marked))
	for {
		kind := z.Next()
		at += len(z.Raw())
		switch kind {
		case html.ErrorToken:
			// The end of the source: a reader of a string fails no other way.
			return
		case html.StartTagToken, html.SelfClosingTagToken:
			raw := string(z.Raw())
			// Every element's content is read as markup, so a branch that opens a <textarea> or a
			// <style> hides nothing.
			z.NextIsNotRawText()
			name := t.startTag(raw, nested, visit)
			if name != "style" {
				continue
			}
			if sheet, ok := sheets.from(at); ok {
				visit(Token{Kind: Style, Text: t.Restore(sheet)})
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			visit(Token{Kind: EndTag, Name: placeholder.ReplaceAllString(string(name), "")})
		case html.TextToken:
			visit(Token{Kind: Text, Text: t.Restore(string(z.Text()))})
		case html.CommentToken:
			t.comment(string(z.Raw()), nested, visit)
		case html.DoctypeToken:
		}
	}
}

// comment reads a comment that may be markup.
func (t Template) comment(raw string, nested bool, visit func(Token)) {
	// What follows the opener: `<!`, `<?` or `</`, then a comment's two dashes.
	inner := strings.TrimPrefix(raw[min(2, len(raw)):], "--")
	if nested || (!strings.HasPrefix(inner, "[") && !placeholder.MatchString(inner)) {
		return
	}
	t.walk(withoutComments(raw), true, visit)
}

// withoutComments is markup with every comment opener blanked, so one reading of it meets no
// comment.
func withoutComments(marked string) string {
	return commentOpener.ReplaceAllString(marked, " ")
}

// styleSheets cuts the style sheets out of one piece of Marked.
type styleSheets struct {
	marked string
	// tags are where the placeholders stand and how deep in Liquid blocks what follows each is.
	tags []depthAt
	// ends are where a `</style` stands; next is the first not passed yet.
	ends          []int
	next, covered int
}

type depthAt struct{ at, depth int }

func (t Template) styleSheets(marked string) *styleSheets {
	s := &styleSheets{marked: marked}
	depth := 0
	for _, m := range placeholder.FindAllStringIndex(marked, -1) {
		i, ok := t.index(marked[m[0]:m[1]])
		if !ok {
			continue
		}
		switch name := nameOf(t.tags[i]); {
		case blocks[name]:
			depth++
		case strings.HasPrefix(name, "end") && blocks[name[len("end"):]]:
			depth--
		}
		s.tags = append(s.tags, depthAt{at: m[0], depth: depth})
	}
	for _, m := range styleEnd.FindAllStringIndex(marked, -1) {
		s.ends = append(s.ends, m[0])
	}
	return s
}

// blocks are the Liquid tags that open a block.
var blocks = map[string]bool{"if": true, "unless": true, "case": true, "for": true, "tablerow": true, "capture": true, "raw": true, "comment": true}

func (s *styleSheets) depth(at int) int {
	i, _ := slices.BinarySearchFunc(s.tags, at, func(d depthAt, at int) int { return cmp.Compare(d.at, at) })
	if i == 0 {
		return 0
	}
	return s.tags[i-1].depth
}

// from is the style sheet that begins at at: up to the next `</style` that no deeper Liquid block
// holds, since one a branch writes may not be sent, else to the end. False inside a sheet already
// given.
func (s *styleSheets) from(at int) (string, bool) {
	if at < s.covered {
		return "", false
	}
	depth := s.depth(at)
	for s.next < len(s.ends) && (s.ends[s.next] < at || s.depth(s.ends[s.next]) > depth) {
		s.next++
	}
	s.covered = len(s.marked)
	if s.next < len(s.ends) {
		s.covered = s.ends[s.next]
	}
	return s.marked[at:s.covered], true
}

// startTag reads a start tag as written and answers its name. The tokenizer's own attributes drop
// a repeated name.
func (t Template) startTag(raw string, nested bool, visit func(Token)) string {
	end := strings.IndexAny(raw, space+"/>")
	if end == -1 {
		end = len(raw)
	}
	name, decided := t.name(raw[1:end])
	token := Token{Kind: StartTag, Name: name}
	var swallowed []string
	for _, m := range attribute.FindAllStringSubmatch(raw[end:], -1) {
		key, composed := t.name(m[1])
		decided = decided || composed
		if key == "" {
			continue
		}
		value := m[2] + m[3] + m[4]
		// A quote a branch opens may take in the markup that follows it.
		if !nested && strings.Contains(value, "<") && placeholder.MatchString(value) {
			swallowed = append(swallowed, value)
		}
		token.Attrs = append(token.Attrs, Attr{Name: key, Value: t.Restore(stdhtml.UnescapeString(value))})
	}
	visit(token)
	if decided {
		visit(Token{Kind: Written, Text: t.Restore(raw)})
	}
	for _, s := range swallowed {
		t.walk(withoutComments(s), true, visit)
	}
	return name
}

// name is an element's or an attribute's name without the merge tags around it, lower case, and
// whether a merge tag decides it: an output in it, or a tag between two of its parts.
func (t Template) name(marked string) (string, bool) {
	marked = strings.ToLower(marked)
	var name strings.Builder
	decided, pending, from := false, false, 0
	part := func(text string) {
		// A tag between two parts of the name composes it.
		decided = decided || (pending && text != "" && name.Len() > 0)
		pending = pending && text == ""
		name.WriteString(text)
	}
	for _, m := range placeholder.FindAllStringIndex(marked, -1) {
		i, ok := t.index(marked[m[0]:m[1]])
		if !ok {
			continue
		}
		part(marked[from:m[0]])
		from = m[1]
		decided = decided || strings.HasPrefix(t.tags[i], "{{")
		pending = true
	}
	part(marked[from:])
	return name.String(), decided
}
