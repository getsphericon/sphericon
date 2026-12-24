package liquid

import (
	"iter"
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

// Split cuts text at its Liquid tags and outputs, which stand at the odd places of what it returns
// (the even ones are the text between them, possibly empty). A tag that is never closed is text.
func Split(text string) []string {
	var parts []string
	start := 0
	for at := 0; at < len(text); {
		if text[at] == '{' {
			if end := End(text, at); end != -1 {
				parts = append(parts, text[start:at], text[at:end])
				start, at = end, end
				continue
			}
		}
		at++
	}
	return append(parts, text[start:])
}

// MergeTag formats the direct output of a variable in a template.
func MergeTag(name string) string { return "{{ " + name + " }}" }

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

// liveTokens are the tags and outputs of text a render reads, in the renderer's own tokenization:
// those inside a raw or a comment block are left out, unfinished syntax in a comment included.
func liveTokens(text string) iter.Seq[parser.Token] {
	return func(yield func(parser.Token) bool) {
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
