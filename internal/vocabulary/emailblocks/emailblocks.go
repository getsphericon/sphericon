// Package emailblocks holds what an email's table stores: the message's style. The document's check
// and its rendering are in the kernel's emailblocksrender, which imports the catalogues (ADR 0253).
package emailblocks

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
