package emailrender

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/emailrenderbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// Written is a message's content on email as it is written (ADR 0218): its subject, the preview
// text an inbox shows after it, its style and its document of Email blocks. A save takes all four
// and stores the body Build renders from them beside them.
type Written struct {
	// Subject is checked as Liquid with the body; nil when the write names none.
	Subject *string
	// PreviewText is the line an inbox shows after the subject, the body's preheader; "" for none.
	PreviewText string
	// Style is the message's own style.
	Style emailblocks.Style
	// Doc is the document, BlockNote's Block[] as JSON; empty while nothing is written.
	Doc json.RawMessage
}

// ContentPatch is an edit of a message's content on email: a field that keeps leaves the stored
// value. None of them can be cleared. A change of any of them renders the body again, from the
// stored content with the change over it (Over), so a body always is the render of the content
// stored beside it.
type ContentPatch struct {
	Subject     patch.Field[string]
	PreviewText patch.Field[string]
	Style       patch.Field[emailblocks.Style]
	Doc         patch.Field[json.RawMessage]
}

// Changes says whether the edit changes any of the content, which then renders again.
func (p ContentPatch) Changes() bool {
	return p.Subject.Changes() || p.PreviewText.Changes() || p.Style.Changes() || p.Doc.Changes()
}

// Over is the content the edit leaves over stored: each field the edit sets, and the stored one
// where it keeps. The subject is always named: a stored content without one has "".
func (p ContentPatch) Over(stored Written) Written {
	subject := ""
	if stored.Subject != nil {
		subject = *stored.Subject
	}
	return Written{
		Subject:     new(p.Subject.Or(subject)),
		PreviewText: p.PreviewText.Or(stored.PreviewText),
		Style:       p.Style.Or(stored.Style),
		Doc:         p.Doc.Or(stored.Doc),
	}
}

// Build is the one save entry of a message's content on email, shared by every place that holds it:
// it checks the document and the style and renders the body from them, the preview text as its
// preheader (emailblocksrender.Render, in the request that saves), then refuses a subject or a body that
// cannot render (Check). A message with no document has no body: "" with its style and subject
// checked.
//
// A document or style the schema refuses is a *validation.FieldsError naming every violation by
// its path in the write (`doc[0].props.level`, `style.accentColor`) with its reason; it is never
// repaired (ADR 0040). A subject or body that Liquid cannot parse is ErrInvalidContent.
func Build(w Written) (string, error) {
	if err := validation.MaxLength(fieldname.PreviewText, w.PreviewText, emailrenderbounds.PreviewTextMaxLength); err != nil {
		return "", validation.Fields(err)
	}
	// A write that names no subject leaves it unchecked: "" always renders.
	subject := ""
	if w.Subject != nil {
		subject = *w.Subject
	}
	if len(w.Doc) == 0 {
		// Nothing to render, but the style is stored all the same: it is held to its rules.
		if err := emailblocksrender.Check(emptyDocument, w.Style); err != nil {
			return "", DocumentError(err)
		}
		return "", Check(subject, "")
	}
	body, err := emailblocksrender.Render(w.Doc, w.Style, w.PreviewText)
	if err != nil {
		return "", DocumentError(err)
	}
	if err := Check(subject, body); err != nil {
		return "", err
	}
	return body, nil
}

// emptyDocument is a document of no blocks, which a style alone is checked with.
var emptyDocument = []byte("[]")

// DocumentError translates the editor's paths into the same field refusals for
// a whole message, a Brand kit style and a footer.
func DocumentError(err error) error {
	if err == nil {
		return nil
	}
	if invalid, ok := errors.AsType[*emailblocksrender.ValidationError](err); ok {
		refused := &validation.FieldsError{}
		for _, field := range invalid.Fields {
			refused.Add(field.Path, i18n.ID{}, field.Reason)
		}
		return refused
	}
	return fmt.Errorf("emailrender: render the document: %w", err)
}
