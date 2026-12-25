//go:build e2e

package e2e

import (
	"encoding/json"
	"strings"

	"github.com/go-faster/jx"
)

// Paragraph is an email document of Email blocks (ADR 0218) of one paragraph of text: a message is
// written as the editor's document, and the server renders its body. A {{ name }} in text is put as
// the editor's variable, since a text of the document holds no Liquid (ADR 0391).
func Paragraph(text string) json.RawMessage {
	var inline []string
	for {
		before, rest, found := strings.Cut(text, "{{ ")
		if before != "" {
			inline = append(inline, textNode(before))
		}
		if !found {
			return paragraphOf(inline...)
		}
		name, after, _ := strings.Cut(rest, " }}")
		inline = append(inline, `{"type":"variable","props":{"name":`+jsonString(name)+`}}`)
		text = after
	}
}

// ParagraphWithLink is a document of one paragraph: text, then label linked to href, the link as
// email_schema's example writes it.
func ParagraphWithLink(text, label, href string) json.RawMessage {
	link := `{"type":"link","href":` + jsonString(href) + `,"content":[` + textNode(label) + `]}`
	return paragraphOf(textNode(text), link)
}

// paragraphOf is a document of one paragraph block holding the inline content, each a JSON object.
func paragraphOf(inline ...string) json.RawMessage {
	return json.RawMessage(`[{"type":"paragraph","content":[` + strings.Join(inline, ",") + `]}]`)
}

// textNode is styled text of a block's inline content, with no style.
func textNode(text string) string {
	return `{"type":"text","text":` + jsonString(text) + `,"styles":{}}`
}

// jsonString is s as a JSON string.
func jsonString(s string) string {
	var e jx.Encoder
	e.Str(s)
	return e.String()
}
