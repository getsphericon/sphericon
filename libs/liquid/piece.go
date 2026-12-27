package liquid

import (
	"regexp"
	"strings"
)

// PieceKind is what a Piece is.
type PieceKind int

const (
	// Text is what stands between tags and outputs, a tag that is never closed included.
	Text PieceKind = iota
	// Output is a `{{ }}`, which writes a value.
	Output
	// Tag is a `{% %}`, which writes nothing itself.
	Tag
)

// Piece is one piece of a template's source, as Split cuts it.
type Piece struct {
	Kind PieceKind
	// Source is the piece as written, its delimiters included.
	Source string
}

var (
	tagNamePattern = regexp.MustCompile(`^\{%-?\s*(\w+)`)
	// safePattern is the filter that writes a value as markup.
	safePattern = regexp.MustCompile(`\|\s*safe\b`)
)

// Name is the name of a Tag, such as "if" or "endif"; "" for an inline comment, an Output and a Text.
func (p Piece) Name() string {
	if p.Kind != Tag {
		return ""
	}
	if m := tagNamePattern.FindStringSubmatch(p.Source); m != nil {
		return m[1]
	}
	return ""
}

// TrimsBefore reports whether a render drops the white space before the piece (`{%-`, `{{-`).
func (p Piece) TrimsBefore() bool {
	return p.Kind != Text && p.Source[2] == '-'
}

// TrimsAfter reports whether a render drops the white space after the piece (`-%}`, `-}}`).
func (p Piece) TrimsAfter() bool {
	return p.Kind != Text && p.Source[len(p.Source)-3] == '-'
}

// WritesMarkup reports whether the piece holds the `safe` filter, so RenderHTML may write its value
// with no escaping.
func (p Piece) WritesMarkup() bool {
	return p.Kind != Text && safePattern.MatchString(p.Source)
}

// Nesting is how the piece changes the depth of the blocks around what follows it: 1 for a Tag that
// opens a block, -1 for one that closes it, 0 for any other piece.
func (p Piece) Nesting() int {
	name := p.Name()
	if blockTags[name] {
		return 1
	}
	if opener, ok := strings.CutPrefix(name, "end"); ok && blockTags[opener] {
		return -1
	}
	return 0
}
