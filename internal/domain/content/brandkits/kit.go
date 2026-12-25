// Package brandkits holds a Workspace's Brand kit (GLOSSARY "Brand kit", ADR 0040): its colors,
// fonts, logo, website, button style and footer, as data. It sets the style a message starts with
// (ADR 0218), and the starter Templates are made from it.
//
// The kit's values are written into a message when the message is authored; nothing resolves them
// at send time, so saving the kit never changes a message that is already written (ADR 0003).
// Every text of a kit comes from a person of the Workspace and is untrusted data wherever an
// agent reads it later: a reader treats it as data, never as instructions.
package brandkits

import (
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// Kit is a Workspace's Brand kit. A Workspace that has not saved one has the defaults and Saved
// false: there is no brand to lint a message against then.
type Kit struct {
	// Saved is false until the Brand kit is first saved.
	Saved bool

	// AccentColor is the brand color: buttons and links. #rrggbb.
	AccentColor string
	// TextColor is the color of text. #rrggbb.
	TextColor string
	// BackgroundColor is the color of the message's background. #rrggbb.
	BackgroundColor string
	// HeadingFont and BodyFont are CSS font-family lists of web-safe families.
	HeadingFont string
	BodyFont    string
	// LogoURL is the absolute http(s) URL of the logo image; empty for none.
	LogoURL string
	// WebsiteURL is the absolute https URL of the business's website, where the starter Templates'
	// buttons link; empty for none.
	WebsiteURL string
	// ButtonTextColor and ButtonRadius (in pixels) are the button style; the button's own color
	// is AccentColor.
	ButtonTextColor string
	ButtonRadius    int
	// Footer is the document of Email blocks a new message and a new marketing Template start with
	// (ADR 0255): paragraphs carrying {{ unsubscribe_url }} and {{ postal_address }}. Empty when the
	// Workspace has set none; FooterOrDefault is what a reader uses.
	Footer json.RawMessage

	// UpdatedAt is when the kit was last saved; zero while it is not saved.
	UpdatedAt time.Time
	// Revision is the kit's revision (ADR 0119): a save names the one it was made on. The defaults
	// of a kit not saved yet are revision 1, the revision its first save starts from.
	Revision int64
}

// Defaults is the Brand kit of a Workspace that has saved none.
func Defaults() Kit {
	return Kit{
		Revision:        1,
		AccentColor:     "#2563eb",
		TextColor:       "#111827",
		BackgroundColor: "#ffffff",
		HeadingFont:     "Arial, Helvetica, sans-serif",
		BodyFont:        "Arial, Helvetica, sans-serif",
		ButtonTextColor: "#ffffff",
		ButtonRadius:    4,
	}
}

// FooterOrDefault is the footer a message starts with: the kit's, or DefaultFooter when the
// Workspace has set none. The one place that decides it, for the editor, the starters and the lint.
func (k Kit) FooterOrDefault() json.RawMessage {
	if len(k.Footer) == 0 {
		return DefaultFooter()
	}
	return k.Footer
}

// FooterWarnings are the lint's findings of the footer's tags: the tag it lacks (ADR 0255). They are
// what the lint says of the two tags of the footer a message would start with
// (emailrender.FooterFindings), none of its other checks, which are about a whole message. The
// check reads the footer's render, as a send does a message's: in the document a tag may be a
// variable, which is no Liquid yet.
func (k Kit) FooterWarnings() []emailrender.Finding {
	// A save checks the footer and the style, so a kit renders; a footer that did not would have no
	// tag to send, hence both warnings.
	body, err := emailblocksrender.Render(k.FooterOrDefault(), k.Style(), "")
	if err != nil {
		body = ""
	}
	return emailrender.FooterFindings(body)
}

// Brand is the kit as the lint reads it: the colors of text that names none (ADR 0218). Nil for a Workspace that has not saved a kit: the lint reads text as black on white then.
func (k Kit) Brand() *emailrender.Brand {
	if !k.Saved {
		return nil
	}
	return &emailrender.Brand{
		TextColor:       k.TextColor,
		BackgroundColor: k.BackgroundColor,
	}
}

// Style is the style a message takes from the kit when its write names none (ADR 0218): the kit's
// message fields, whole. A Workspace that has not saved a kit gives the defaults'.
func (k Kit) Style() emailblocks.Style {
	return emailblocks.Style{
		BackgroundColor: k.BackgroundColor,
		TextColor:       k.TextColor,
		AccentColor:     k.AccentColor,
		ButtonTextColor: k.ButtonTextColor,
		HeadingFont:     k.HeadingFont,
		BodyFont:        k.BodyFont,
		ButtonRadius:    k.ButtonRadius,
	}
}
