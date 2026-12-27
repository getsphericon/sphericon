package liquid

import (
	"iter"
	"regexp"
	"strings"

	"github.com/osteele/liquid/parser"
)

// End is where the Liquid tag or output that opens at open in text ends (the index after its
// closing `}}` or `%}`), or -1 when none opens there, it is never closed or it is longer than
// MaxTagBytes, which no render takes (checkTags). It is a scan, not a
// pattern: a string literal of Liquid, in single or double quotes, has no escapes and may hold the
// closing delimiter, a `>` or a `{` inside a tag does not end it, and a tag may span lines. The
// frontend's splitter (libs/liquid/liquid.ts) is the same scan, and both agree on testdata/scan.json.
func End(text string, open int) int {
	closing := "}}"
	switch {
	case strings.HasPrefix(text[open:], "{%"):
		closing = "%}"
	case !strings.HasPrefix(text[open:], "{{"):
		return -1
	}
	var quote byte
	for at := open + 2; at < min(len(text), open+MaxTagBytes-1); at++ {
		switch c := text[at]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case strings.HasPrefix(text[at:], closing):
			return at + 2
		}
	}
	return -1
}

// Split cuts text at its Liquid tags and outputs. The pieces are in order, none is empty and
// together they are text. A tag that is never closed is part of a Text.
func Split(text string) []Piece {
	var pieces []Piece
	for rest := text; rest != ""; {
		if open := FirstTag(rest); open > 0 {
			pieces = append(pieces, Piece{Kind: Text, Source: rest[:open]})
			rest = rest[open:]
			continue
		}
		kind := Output
		if strings.HasPrefix(rest, "{%") {
			kind = Tag
		}
		end := End(rest, 0)
		pieces = append(pieces, Piece{Kind: kind, Source: rest[:end]})
		rest = rest[end:]
	}
	return pieces
}

// FirstTag is where the first tag or output of text opens, or the length of text when it has none.
func FirstTag(text string) int {
	for at := range len(text) {
		if text[at] == '{' && End(text, at) != -1 {
			return at
		}
	}
	return len(text)
}

// MergeTag formats the direct output of a variable in a template.
func MergeTag(name string) string { return "{{ " + name + " }}" }

// MergeTagWithDefault is MergeTag with the text a render writes when the variable has no value. A
// Liquid string keeps a double quote and a backslash only escaped, so fallback holds neither.
func MergeTagWithDefault(name, fallback string) string {
	if fallback == "" {
		return MergeTag(name)
	}
	return MergeTag(name + ` | default: "` + fallback + `"`)
}

// HasOutput reports whether text directly outputs name outside raw and comment blocks.
// It scans the source without evaluating conditions or counting filtered expressions.
func HasOutput(text, name string) bool {
	for token := range liveTokens(text) {
		if token.Type == parser.ObjTokenType && token.Args == name {
			return true
		}
	}
	return false
}

// Reads reports whether a render of text would read the variable name: in an output, with or
// without filters, or in the expression of a tag (a condition, a loop's collection, an assigned
// value), outside raw and comment blocks. Text, a string literal, a property of another object, a
// filter's name and the name a tag writes to are no reading of it, and once an assign, a capture or
// a loop writes to name, what follows reads the template's own variable. It does not judge whether
// the condition around a reading holds for a recipient. The editor's readsVariable
// (libs/liquid/liquid.ts) is the same rule, and both agree on testdata/reads.json.
func Reads(text, name string) bool {
	for token := range liveTokens(text) {
		code := stringPattern.ReplaceAllString(readExpression(token), `""`)
		for _, word := range wordPattern.FindAllStringSubmatch(code, -1) {
			if before, identifier, after := word[1], word[2], word[3]; before == "" && after == "" && identifier == name {
				return true
			}
		}
		if writtenName(token) == name {
			return false
		}
	}
	return false
}

// writtenName is the variable a tag writes to, or "" when it writes to none.
func writtenName(token parser.Token) string {
	if token.Type != parser.TagTokenType {
		return ""
	}
	switch token.Name {
	case "assign", "capture", "for", tableRowTag:
		return wordPattern.FindString(token.Args)
	}
	return ""
}

// wordPattern is an identifier of a Liquid expression as the library's lexer reads one, with what
// makes it no variable: a `.` before it (a property), a `|` before it (a filter's name) or a `:`
// after it (a keyword argument's).
var wordPattern = regexp.MustCompile(`(\.|\|\s*)?([\pL_][\pL\pM\pN_-]*\??)(:?)`)

// loopItemPattern is the start of a loop's arguments, up to its collection.
var loopItemPattern = regexp.MustCompile(`^\s*\S+\s+in\b`)

// readExpression is the part of a live token a render reads variables from: the whole of an output
// or of a condition, without the name an assign, a capture or a loop writes to.
func readExpression(token parser.Token) string {
	if token.Type == parser.ObjTokenType {
		return token.Args
	}
	switch token.Name {
	// The library evaluates nothing written after these.
	case "else", "break", "continue":
		return ""
	case "assign":
		_, value, _ := strings.Cut(token.Args, "=")
		return value
	case "capture":
		return ""
	case "for", tableRowTag:
		// `item in collection`, then the modifiers.
		return loopItemPattern.ReplaceAllString(token.Args, "")
	}
	if strings.HasPrefix(token.Name, "end") {
		return ""
	}
	return token.Args
}

// liveTokens are the tags and outputs of text a render reads, in the renderer's own tokenization:
// those inside a raw or a comment block are left out, unfinished syntax in a comment included. A text
// no render takes (checkOpen) has none.
func liveTokens(text string) iter.Seq[parser.Token] {
	return func(yield func(parser.Token) bool) {
		if checkOpen(text) != nil {
			return
		}
		var closing string
		for _, token := range parser.Scan(text, parser.SourceLoc{}, nil) {
			switch {
			case closing != "":
				if token.Type == parser.TagTokenType && token.Name == closing {
					closing = ""
				}
			case token.Type == parser.TagTokenType && (token.Name == "raw" || token.Name == "comment"):
				closing = "end" + token.Name
			case token.Type == parser.TagTokenType || token.Type == parser.ObjTokenType:
				if !yield(token) {
					return
				}
			}
		}
	}
}
