package brandkits

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/brandkit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/emailblocksrender"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
)

// ErrRevisionChanged means the save was made on a revision the Brand kit has moved past (ADR 0119):
// someone saved it since the client read it, a first save included. Nothing is written.
var ErrRevisionChanged = validation.Conflict("brandkit: the Brand kit changed since it was read", i18n.ErrorsBrandkitRevisionChanged).Coded(validation.CodeRevisionChanged)

// Module reads and saves the Brand kit. It holds no Workspace: every call receives the
// Workspace-scoped client (ADR 0017). The starter Templates of a first save are written above it,
// by the Brand kit's save (internal/usecase/brandkitsaving): the templates module reads the brand
// from this one.
//
// Anything a caller shows to an agent from a Kit (an MCP tool, a prompt) is untrusted data: the
// texts come from people of the Workspace.
type Module struct{}

// New builds the Brand kit module.
func New() *Module {
	return &Module{}
}

// Input is the whole of a save: every value of the kit, and the revision it was made on (ADR 0119);
// a nil Revision names none, and the last write wins (ADR 0205).
type Input struct {
	Revision        *int64
	AccentColor     string
	TextColor       string
	BackgroundColor string
	HeadingFont     string
	BodyFont        string
	LogoURL         string
	WebsiteURL      string
	ButtonTextColor string
	ButtonRadius    int
	// Footer is the footer's document of Email blocks; empty for none, which is the default footer.
	Footer json.RawMessage
}

// Get returns the Workspace's Brand kit as it is now: the saved one, or the defaults with Saved
// false. A page or a message that is in the Workspace's brand as it stands (the confirmation email
// and its page, ADR 0013) reads it live, unlike a message authored under it; the lint of ADR 0040
// compares a message to its Brand.
func (m *Module) Get(ctx context.Context, s *ent.Scoped) (Kit, error) {
	row, err := s.BrandKit().Query().Only(ctx)
	if ent.IsNotFound(err) {
		return withFooterWarnings(Defaults())
	}
	if err != nil {
		return Kit{}, err
	}
	return withFooterWarnings(kitOf(row))
}

// withFooterWarnings is the kit with the footer's findings: what the lint says of the two tags of the
// footer a message would start with, none of its other checks, which are about a whole message.
func withFooterWarnings(k Kit) (Kit, error) {
	body, err := emailrender.Build(emailrender.Written{Style: k.Style(), Doc: k.FooterOrDefault()})
	if err != nil {
		return Kit{}, err
	}
	report := emailrender.Lint(emailrender.Message{Subject: "-", Body: body})
	k.FooterWarnings = slices.DeleteFunc(report.Warnings, func(f emailrender.Finding) bool {
		return f.Code != emailrender.CodeMissingUnsubscribeURL && f.Code != emailrender.CodeMissingPostalAddress
	})
	return k, nil
}

// StyleOr is the style a message is written with (ADR 0218): style when the write gives one, else
// the Workspace's Brand kit's as it is now (its defaults while none is saved), which the message
// then keeps.
func (m *Module) StyleOr(ctx context.Context, s *ent.Scoped, style *emailblocks.Style) (emailblocks.Style, error) {
	if style != nil {
		return *style, nil
	}
	kit, err := m.Get(ctx, s)
	if err != nil {
		return emailblocks.Style{}, err
	}
	return kit.Style(), nil
}

// PreviewInput is a message's content on email as its editor holds it, unsaved (ADR 0218).
type PreviewInput struct {
	// PreviewText is the line an inbox shows after the subject; "" for none.
	PreviewText string
	// Style is the message's style; nil takes the Workspace's Brand kit's, as a save without one.
	Style *emailblocks.Style
	// Doc is the document of Email blocks, BlockNote's Block[].
	Doc json.RawMessage
}

// Preview is the body a save of the content would store, for the Preview of any message's editor
// (a Template's, a Broadcast's, a Step's): the same render (emailrender.Build), in the style
// StyleOr gives. It writes nothing. A document or style the Email blocks refuse is the save's
// refusal, a *validation.FieldsError naming every violation by its path.
func (m *Module) Preview(ctx context.Context, s *ent.Scoped, in PreviewInput) (string, error) {
	style, err := m.StyleOr(ctx, s, in.Style)
	if err != nil {
		return "", err
	}
	return emailrender.Build(emailrender.Written{PreviewText: in.PreviewText, Style: style, Doc: in.Doc})
}

// PreparedSave holds the checked and normalized values for both rendering and persistence.
type PreparedSave struct {
	input Input
}

// PrepareSave checks the kit before a first save renders its starter Templates.
func PrepareSave(in Input) (PreparedSave, error) {
	in, err := validate(in)
	if err != nil {
		return PreparedSave{}, err
	}
	return PreparedSave{input: in}, nil
}

// Kit returns the brand to render into the starter Templates.
func (p PreparedSave) Kit() Kit {
	return kitOfInput(p.input)
}

// SaveResult is what a save stored: the Brand kit, and whether this save created it (its first).
type SaveResult struct {
	Kit Kit
	// First is true when this save created the Brand kit; a later save, and a first save a
	// concurrent one beat to the row, replaced values or was refused.
	First bool
}

// The unique constraint of the Brand kit's table (ADR 0106): a Workspace has one Brand kit.
var _ = db.Declare(
	db.Fault("brandkit_workspace_id", "save inserts the Brand kit ON CONFLICT (workspace_id) DO NOTHING, then updates the one there"),
)

// SaveIn stores the Brand kit inside the caller's transaction, on the prepared revision (ADR 0119).
// No message already written is read or written: the values were copied into each when it was
// authored.
//
// A kit not saved yet reports revision 1 (Defaults), so a save on revision 1 may be its first: it
// inserts the values ON CONFLICT DO NOTHING at revision 2, the revision one save after the
// defaults, and reports First. Any other save, and a first save a concurrent one beat to the row,
// updates the row conditional on its revision: the loser of two first saves made on revision 1
// finds revision 2 and is ErrRevisionChanged, not a silent overwrite, so only one save is First. A
// save that names no revision may be the first too, and one a save beat to the row writes over it.
func (m *Module) SaveIn(ctx context.Context, ts *ent.Scoped, prepared PreparedSave) (SaveResult, error) {
	in := prepared.input
	if in.Revision == nil || *in.Revision == Defaults().Revision {
		create := ts.BrandKit().Create().
			SetAccentColor(in.AccentColor).
			SetTextColor(in.TextColor).
			SetBackgroundColor(in.BackgroundColor).
			SetHeadingFont(in.HeadingFont).
			SetBodyFont(in.BodyFont).
			SetLogoURL(in.LogoURL).
			SetWebsiteURL(in.WebsiteURL).
			SetButtonTextColor(in.ButtonTextColor).
			SetButtonRadius(in.ButtonRadius).
			SetRevision(Defaults().Revision + 1)
		if len(in.Footer) > 0 {
			create.SetFooter(in.Footer)
		}
		id, err := create.
			OnConflictColumns(brandkit.FieldWorkspaceID).
			DoNothing().
			ID(ctx)
		inserted, err := db.Inserted(err)
		if err != nil {
			return SaveResult{}, err
		}
		if inserted {
			row, err := ts.BrandKit().Get(ctx, id)
			if err != nil {
				return SaveResult{}, err
			}
			kit, err := withFooterWarnings(kitOf(row))
			return SaveResult{Kit: kit, First: true}, err
		}
	}
	// The Brand kit is there, or the save names a revision of a saved one.
	row, err := ts.BrandKit().Query().Only(ctx)
	if err != nil {
		return SaveResult{}, db.NotFoundAs(err, ErrRevisionChanged)
	}
	// A Brand kit is never deleted but with its Workspace: one gone since it was read is a change
	// too, as a first save the loser read as not saved is.
	update := ts.BrandKit().EditAt(row.ID, in.Revision).Refusing(ErrRevisionChanged, ErrRevisionChanged).
		SetAccentColor(in.AccentColor).
		SetTextColor(in.TextColor).
		SetBackgroundColor(in.BackgroundColor).
		SetHeadingFont(in.HeadingFont).
		SetBodyFont(in.BodyFont).
		SetLogoURL(in.LogoURL).
		SetWebsiteURL(in.WebsiteURL).
		SetButtonTextColor(in.ButtonTextColor).
		SetButtonRadius(in.ButtonRadius)
	if len(in.Footer) > 0 {
		update.SetFooter(in.Footer)
	} else {
		update.ClearFooter()
	}
	row, err = update.Save(ctx)
	if err != nil {
		return SaveResult{}, err
	}
	kit, err := withFooterWarnings(kitOf(row))
	return SaveResult{Kit: kit}, err
}

func kitOfInput(in Input) Kit {
	return Kit{
		Saved:           true,
		AccentColor:     in.AccentColor,
		TextColor:       in.TextColor,
		BackgroundColor: in.BackgroundColor,
		HeadingFont:     in.HeadingFont,
		BodyFont:        in.BodyFont,
		LogoURL:         in.LogoURL,
		WebsiteURL:      in.WebsiteURL,
		ButtonTextColor: in.ButtonTextColor,
		ButtonRadius:    in.ButtonRadius,
		Footer:          in.Footer,
	}
}

func kitOf(row *ent.BrandKit) Kit {
	return Kit{
		Saved:           true,
		AccentColor:     row.AccentColor,
		TextColor:       row.TextColor,
		BackgroundColor: row.BackgroundColor,
		HeadingFont:     row.HeadingFont,
		BodyFont:        row.BodyFont,
		LogoURL:         row.LogoURL,
		WebsiteURL:      row.WebsiteURL,
		ButtonTextColor: row.ButtonTextColor,
		ButtonRadius:    row.ButtonRadius,
		Footer:          row.Footer,
		UpdatedAt:       row.UpdatedAt,
		Revision:        row.Revision,
	}
}

// validate checks every value and returns the input with its colors in lower case and its fonts,
// logo and website trimmed: the console sends them as typed (ADR 0206). The values go into style
// attributes and attribute values of a document, so each is held to a tight charset rather than
// escaped. The message fields are a message's style, held to the style's one schema
// (emailblocksrender.CheckStyle) under their own names; the logo, the website and the footer are the
// kit's alone.
func validate(in Input) (Input, error) {
	for _, text := range []*string{&in.HeadingFont, &in.BodyFont, &in.LogoURL, &in.WebsiteURL} {
		*text = strings.TrimSpace(*text)
	}
	if err := emailblocksrender.CheckStyle(kitOfInput(in).Style()); err != nil {
		return in, err
	}
	for _, color := range []*string{&in.AccentColor, &in.TextColor, &in.BackgroundColor, &in.ButtonTextColor} {
		*color = strings.ToLower(*color)
	}
	if err := validation.MaxLength(fieldname.LogoURL, in.LogoURL, bounds.BrandKitLogoURLMaxLength); err != nil {
		return in, err
	}
	if !validURL(in.LogoURL, "http", "https") {
		return in, ErrInvalidLogo
	}
	if err := validation.MaxLength(fieldname.WebsiteURL, in.WebsiteURL, bounds.BrandKitWebsiteURLMaxLength); err != nil {
		return in, err
	}
	if !validURL(in.WebsiteURL, "https") {
		return in, ErrInvalidWebsite
	}
	if len(in.Footer) > 0 {
		if err := checkFooter(in); err != nil {
			return in, err
		}
	}
	return in, nil
}

// The refusals of a Brand kit's values.
var (
	ErrInvalidLogo    = validation.RefuseField(fieldname.LogoURL, "brandkits: invalid logo", i18n.ErrorsBrandkitLogo)
	ErrInvalidWebsite = validation.RefuseField(fieldname.WebsiteURL, "brandkits: invalid website", i18n.ErrorsBrandkitWebsite)
)

// validURL accepts no URL, or an absolute URL of one of schemes that can be written into an
// attribute (attributeURL): the logo is http(s), the website, where the starter Templates link
// their buttons, https.
func validURL(raw string, schemes ...string) bool {
	if raw == "" {
		return true
	}
	u, ok := attributeURL(raw)
	return ok && slices.Contains(schemes, u.Scheme)
}

// attributeURL parses an absolute URL with a host and no character that could leave the attribute
// it is written into or start Liquid markup.
func attributeURL(raw string) (*url.URL, bool) {
	if strings.ContainsAny(raw, "{}\"'<>\\` \t\r\n") {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, false
	}
	return u, true
}

// checkFooter holds the footer to the check a message's body is (emailblocksrender.Check), under the
// kit's own field: a refusal names footer[0].type, not the message's doc[0].type.
func checkFooter(in Input) error {
	err := emailblocksrender.Check(in.Footer, kitOfInput(in).Style())
	refused, ok := errors.AsType[*validation.FieldsError](err)
	if !ok {
		return err
	}
	// The style was checked under its own names already; only the document is the footer's.
	footer := &validation.FieldsError{}
	for _, f := range refused.Fields {
		if f.Name == fieldname.Doc || strings.HasPrefix(f.Name, fieldname.Doc+"[") || strings.HasPrefix(f.Name, fieldname.Doc+".") {
			footer.Add(fieldname.Footer+strings.TrimPrefix(f.Name, fieldname.Doc), f.Label, f.Messages...)
		}
	}
	if len(footer.Fields) == 0 {
		return nil
	}
	return footer
}
