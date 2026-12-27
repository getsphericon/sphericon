package emailblocksrender

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrenderbounds"
)

// Description is the format of a document and a style for whoever writes them: the JSON Schemas
// Check validates by, the rules they leave to words, and a document to start from.
type Description struct {
	// Document is the JSON Schema (draft 2020-12) of a document.
	Document json.RawMessage
	// Style is the JSON Schema (draft 2020-12) of a message's style.
	Style json.RawMessage
	// Rules are what the schemas leave to words: their custom formats and the limits.
	Rules []string
	// Example is a document Check accepts.
	Example json.RawMessage
}

// example is a valid document: a heading with a variable, a paragraph with a link, a list and
// a button.
const example = `[
  {"type": "heading", "props": {"level": 1}, "content": [
    {"type": "text", "text": "Welcome, ", "styles": {}},
    {"type": "variable", "props": {"name": "first_name"}}
  ]},
  {"type": "paragraph", "content": [
    {"type": "text", "text": "Thanks for joining. ", "styles": {}},
    {"type": "link", "href": "https://example.com/guide", "content": [{"type": "text", "text": "Read the guide", "styles": {"bold": true}}]},
    {"type": "text", "text": " to get started.", "styles": {}}
  ]},
  {"type": "bulletListItem", "content": [{"type": "text", "text": "Set up your profile", "styles": {}}]},
  {"type": "bulletListItem", "content": [{"type": "text", "text": "Invite your team", "styles": {}}]},
  {"type": "button", "props": {"text": "Get started", "url": "https://example.com/start", "alignment": "center"}}
]`

// Describe describes the format. It is built once, from tables fixed at compile time: every caller
// shares the value, and none changes it.
func Describe() Description { return description() }

var description = sync.OnceValue(func() Description {
	return Description{
		Document: mustJSON(documentSchema()),
		Style:    mustJSON(styleSchema()),
		Rules:    rules(),
		Example:  json.RawMessage(example),
	}
})

// rules are the rules Check holds a write to that the schemas leave to words: their custom
// formats (link-url, image-url, variable-name, variable-fallback, email-text) and the limits.
func rules() []string {
	return []string{
		"A document is BlockNote's Block[]: a JSON array of blocks, written as the document schema says; a block's \"id\" is optional. " +
			"Write only the blocks, props, inline content and styles the schema lists: anything else is refused with its path and the reason, never repaired or dropped.",
		fmt.Sprintf("A link's href and a button's url (format link-url) are an absolute URL starting with %s, or begin with a Liquid output tag such as {{ cta_url }}. "+
			"An image's url (format image-url) is an absolute URL starting with %s or begins with a Liquid output tag; empty is an image not chosen yet, which renders nothing. "+
			"Outside a Liquid tag an address holds no space, control character, quote or angle bracket. Liquid in an address is kept as written and runs at send. "+
			"A button has both its text and its url: one without either is refused, naming the block, since a button without a link sends nowhere.",
			strings.Join(prefixed(linkSchemes), ", "), strings.Join(prefixed(imageSchemes), ", ")),
		"Put a merge tag in text as a variable, {\"type\":\"variable\",\"props\":{\"name\":\"first_name\"}}, which is written into the email as {{ first_name }}; its name (format variable-name) is a name or a dotted path of names, letters, digits, _ and - only. " +
			fmt.Sprintf("Its \"fallback\" (format variable-fallback) is what a recipient who has no value reads, plain text of at most %d characters with no double quote, backslash, brace or line break: ", emailblocksrenderbounds.VariableFallbackMaxLength) +
			"{\"name\":\"first_name\",\"fallback\":\"there\"} is written as {{ first_name | default: \"there\" }}.",
		"A text, a link's text, a button's text and an image's name and caption (format email-text) hold no Liquid: one with {{ or {% is refused, so insert a variable instead. A document has no conditions or loops.",
		fmt.Sprintf("A document is at most %d bytes, nests at most %d levels and holds at most %d blocks and inline content in all.",
			maxBytes, maxDepth, maxNodes),
		"The style sets the message's background, text, accent and button text colors, its heading and body fonts and its button radius, all of them at once. " +
			"A named color of a block or a text is drawn over the style's colors.",
	}
}
