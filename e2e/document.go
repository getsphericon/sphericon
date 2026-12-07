//go:build e2e

package e2e

import (
	"encoding/json"
	"strings"

	"github.com/go-faster/jx"
)

// Paragraph is an email document of one paragraph of text, merge tags allowed: a message is
// written as the editor's document, and the server renders its body (ADR 0216).
func Paragraph(text string) json.RawMessage {
	return paragraphOf(textNode(text))
}

// ParagraphWithLink is a document of one paragraph: text, then label linked to href, the link mark
// as email_schema's example writes it.
func ParagraphWithLink(text, label, href string) json.RawMessage {
	link := `{"type":"text","text":` + jsonString(label) + `,"marks":[{"type":"link","attrs":{"href":` + jsonString(href) + `}}]}`
	return paragraphOf(textNode(text), link)
}

// paragraphOf is a document of one paragraph holding the inline nodes, each a JSON object, in the
// editor's container.
func paragraphOf(inline ...string) json.RawMessage {
	return json.RawMessage(`{"type":"doc","content":[{"type":"container","content":[{"type":"paragraph","content":[` +
		strings.Join(inline, ",") + `]}]}]}`)
}

// textNode is a text node of the document.
func textNode(text string) string {
	return `{"type":"text","text":` + jsonString(text) + `}`
}

// jsonString is s as a JSON string.
func jsonString(s string) string {
	var e jx.Encoder
	e.Str(s)
	return e.String()
}
