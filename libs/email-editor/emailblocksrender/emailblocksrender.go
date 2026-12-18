// Package emailblocksrender checks an email's document and renders it to email HTML, in Go and with no
// JavaScript runtime (ADR 0218).
//
// A document is BlockNote's `Block[]` as the editor stores it, made of the Email blocks (schema.go).
// Check holds a document and a message's style (vocabulary/emailblocks) to that schema and the limits below,
// and returns every violation with where it is; it repairs nothing (ADR 0040). Render checks, then
// writes the body: a 600 px table layout, light only, every style inline, Liquid left for the send.
package emailblocksrender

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
