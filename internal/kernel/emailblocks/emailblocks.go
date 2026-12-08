// Package emailblocks checks an email's document and renders it to email HTML, in Go and with no
// JavaScript runtime (ADR 0218).
//
// A document is BlockNote's `Block[]` as the editor stores it, made of the Email blocks (schema.go).
// Check holds a document and a message's style to that schema and the limits below,
// and returns every violation with where it is; it repairs nothing (ADR 0040). Render checks, then
// writes the body: a 600 px table layout, light only, every style inline, Liquid left for the send.
package emailblocks

// The limits of a document, sized for an email: a document over one is refused, so a save never
// walks or renders more than an email holds.
const (
	// maxBytes is the size of the document's JSON.
	maxBytes = 256 << 10
	// maxDepth is how deep blocks and inline content nest (a top-level block is at depth 1).
	maxDepth = 24
	// maxNodes is how many blocks and inline content the document holds in all.
	maxNodes = 3000
)

// Style is a message's style: the Brand kit's message fields, copied when the message is authored.
// Its values go into style attributes, so Check holds each to the Brand kit's own rules.
type Style struct {
	// BackgroundColor is the color behind the message, #rrggbb.
	BackgroundColor string `json:"backgroundColor"`
	// TextColor is the color of the text, #rrggbb.
	TextColor string `json:"textColor"`
	// AccentColor is the color of buttons and links, #rrggbb.
	AccentColor string `json:"accentColor"`
	// ButtonTextColor is the color of a button's text, #rrggbb.
	ButtonTextColor string `json:"buttonTextColor"`
	// HeadingFont and BodyFont are CSS font-family lists of web-safe families.
	HeadingFont string `json:"headingFont"`
	BodyFont    string `json:"bodyFont"`
	// ButtonRadius is the corner radius of a button, in pixels.
	ButtonRadius int `json:"buttonRadius"`
}
