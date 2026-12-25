package liquid

import (
	"html"
	"strings"

	"github.com/osteele/liquid/parser"
)

// HTMLWriter writes the plain texts of one HTML template, so that the Liquid an author typed in
// them runs and everything else is read as text: a tag or an output is written as it is, and the
// text around it HTML-escaped. Its zero value is ready.
//
// What a tag is here is what the engine's own scanner reads as one, not Split: the scanner knows
// no quotes, so where the two differ, a text escaped by Split's reading would reach a recipient as
// markup. A brace left in a text is written as a character reference where the scanner could read
// it with what follows, so the template holds the tags written here and no `{% %}` besides.
//
// The texts are given in the order the template holds them: a raw block one of them opens takes in
// the texts that follow, up to the one that closes it, and Liquid writes what such a block holds as
// it stands, its tags included, so they are escaped too.
type HTMLWriter struct {
	// closing is the tag that ends the raw or comment block the texts written so far leave open,
	// "" for none.
	closing string
}

// Text is text as the template holds it, its line breaks outside tags written as lineBreak.
func (w *HTMLWriter) Text(text, lineBreak string) string {
	var out strings.Builder
	for _, token := range parser.Scan(joinOutputs(text), parser.SourceLoc{}, nil) {
		isTag := token.Type == parser.TagTokenType
		kept := isTag || token.Type == parser.ObjTokenType
		if w.closing == "endraw" {
			kept = isTag && token.Name == w.closing
		}
		if kept {
			out.WriteString(token.Source)
		} else {
			out.WriteString(w.literal(token.Source, lineBreak))
		}
		switch {
		case !isTag:
		case token.Name == w.closing:
			w.closing = ""
		case w.closing == "" && (token.Name == "raw" || token.Name == "comment"):
			w.closing = "end" + token.Name
		}
	}
	return out.String()
}

// literal is source, which is no tag to run, as the template holds it.
func (w *HTMLWriter) literal(source, lineBreak string) string {
	written := strings.ReplaceAll(html.EscapeString(source), "\n", lineBreak)
	if w.closing == "endraw" {
		return strings.ReplaceAll(written, "{", "&#123;")
	}
	// An output can only take in what follows it and fail or write an escaped value, so `{{` stays:
	// an output split between two texts is refused, as a broken one. A `{%`, or a brace the next
	// text may go on with, could open a tag over the tags written after it.
	written = strings.ReplaceAll(written, "{%", "&#123;%")
	if before, ok := strings.CutSuffix(written, "{"); ok {
		written = before + "&#123;"
	}
	return written
}

// joinOutputs is text with the line breaks inside its outputs written as spaces, where the scanner
// would not read them otherwise: it reads no output across a line (its pattern's `.` takes no line
// break), so one written over two lines would reach a recipient as it was typed.
func joinOutputs(text string) string {
	parts := Split(text)
	for i := 1; i < len(parts); i += 2 {
		joined := strings.ReplaceAll(parts[i], "\n", " ")
		if !isToken(parts[i]) && isToken(joined) {
			parts[i] = joined
		}
	}
	return strings.Join(parts, "")
}

// isToken reports whether the scanner reads source as one tag or output.
func isToken(source string) bool {
	for _, token := range parser.Scan(source, parser.SourceLoc{}, nil) {
		if token.Type == parser.ObjTokenType || token.Type == parser.TagTokenType {
			return token.Source == source
		}
	}
	return false
}
