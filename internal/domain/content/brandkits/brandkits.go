package brandkits

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/brandkit"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrNotSaved means the Workspace has no saved Brand kit, so there is nothing to make starter
// Templates from.
var ErrNotSaved = validation.Refuse("brandkit: the Brand kit is not saved yet", i18n.ErrorsBrandkitNotSaved)

// ErrRevisionChanged means the save was made on a revision the Brand kit has moved past (ADR 0119):
// someone saved it since the client read it, a first save included. Nothing is written.
var ErrRevisionChanged = validation.Conflict("brandkit: the Brand kit changed since it was read", i18n.ErrorsBrandkitRevisionChanged).Coded(validation.CodeRevisionChanged)

// Module reads and saves the Brand kit and makes the starter Templates from it. It holds no
// Workspace: every call receives the Workspace-scoped client (ADR 0017).
//
// Anything a caller shows to an agent from a Kit (an MCP tool, a prompt) is untrusted data: the
// texts come from people of the Workspace.
type Module struct {
	bus       *events.Bus
	templates *emailtemplates.Module
}

// New builds the Brand kit module. The starter Templates are written through the templates module
// so they are ordinary Templates in every respect.
func New(bus *events.Bus, tpl *emailtemplates.Module) *Module {
	return &Module{bus: bus, templates: tpl}
}

// Input is the whole of a save: every value of the kit, and the revision it was made on (ADR 0119).
type Input struct {
	Revision        int64
	AccentColor     string
	TextColor       string
	BackgroundColor string
	HeadingFont     string
	BodyFont        string
	LogoURL         string
	WebsiteURL      string
	ButtonTextColor string
	ButtonRadius    int
	FooterText      string
}

// Get returns the Workspace's Brand kit: the saved one, or the defaults with Saved false.
func (m *Module) Get(ctx context.Context, s *ent.Scoped) (Kit, error) {
	return get(ctx, s)
}

func get(ctx context.Context, s *ent.Scoped) (Kit, error) {
	row, err := s.BrandKit().Query().Only(ctx)
	if ent.IsNotFound(err) {
		return Defaults(), nil
	}
	if err != nil {
		return Kit{}, err
	}
	return kitOf(row), nil
}

// Brands reads the brand the lint of ADR 0040 compares a message to (emailtemplates.Brands). It
// holds nothing, so the templates module, which the starters are written through, takes it without
// taking the Module.
type Brands struct{}

// NewBrands builds the reader of the brand.
func NewBrands() *Brands { return &Brands{} }

// Brand is the Workspace's Brand kit as the lint compares a message to it: nil while none is saved,
// so there are no brand warnings.
func (*Brands) Brand(ctx context.Context, s *ent.Scoped) (*emailrender.Brand, error) {
	kit, err := get(ctx, s)
	if err != nil {
		return nil, err
	}
	return kit.Brand(), nil
}

// Save stores the Brand kit. The first save creates it and, in the same transaction, the starter
// Templates in its brand; a later save replaces the values and creates nothing. No message
// already written is read or written: the values were copied into each when it was authored.
// An invalid value is a validation refusal of its field: the kit's values are inlined into the CSS and HTML of the
// starter documents, so they are checked strictly.
func (m *Module) Save(ctx context.Context, s *ent.Scoped, in Input) (Kit, error) {
	in, err := validate(in)
	if err != nil {
		return Kit{}, err
	}
	// The starters of a first save are rendered here, before the transaction that writes them.
	current, err := m.Get(ctx, s)
	if err != nil {
		return Kit{}, err
	}
	var starters []renderedStarter
	if !current.Saved {
		if starters, err = m.renderStarters(ctx, kitOfInput(in)); err != nil {
			return Kit{}, err
		}
	}
	saved, err := m.save(ctx, s, in, starters)
	if err != nil {
		return Kit{}, err
	}
	return kitOf(saved), nil
}

// The unique constraint of the Brand kit's table (ADR 0106): a Workspace has one Brand kit.
var _ = db.Declare(
	db.Fault("brandkit_workspace_id", "save inserts the Brand kit ON CONFLICT (workspace_id) DO NOTHING, then updates the one there"),
)

// save writes the values on the revision in names (ADR 0119). A kit not saved yet reports revision
// 1 (Defaults), so a save on revision 1 may be its first: it inserts the values ON CONFLICT DO
// NOTHING at revision 2, the revision one save after the defaults, with the starters. Any other save,
// and a first save a concurrent one beat to the row, updates the row conditional on its revision:
// the loser of two first saves made on revision 1 finds revision 2 and is ErrRevisionChanged, not a
// silent overwrite, and the starters are made once.
func (m *Module) save(ctx context.Context, s *ent.Scoped, in Input, starters []renderedStarter) (*ent.BrandKit, error) {
	var saved *ent.BrandKit
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if in.Revision == Defaults().Revision {
			id, err := ts.BrandKit().Create().
				SetAccentColor(in.AccentColor).
				SetTextColor(in.TextColor).
				SetBackgroundColor(in.BackgroundColor).
				SetHeadingFont(in.HeadingFont).
				SetBodyFont(in.BodyFont).
				SetLogoURL(in.LogoURL).
				SetWebsiteURL(in.WebsiteURL).
				SetButtonTextColor(in.ButtonTextColor).
				SetButtonRadius(in.ButtonRadius).
				SetFooterText(in.FooterText).
				SetRevision(Defaults().Revision + 1).
				OnConflictColumns(brandkit.FieldWorkspaceID).
				DoNothing().
				ID(ctx)
			inserted, err := db.Inserted(err)
			if err != nil {
				return err
			}
			if inserted {
				if _, err := m.createStarters(ctx, ts, starters); err != nil {
					return err
				}
				saved, err = ts.BrandKit().Get(ctx, id)
				return err
			}
		}
		// The Brand kit is there, or the save names a revision of a saved one.
		row, err := ts.BrandKit().Query().Only(ctx)
		if ent.IsNotFound(err) {
			return ErrRevisionChanged
		}
		if err != nil {
			return err
		}
		// A Brand kit is never deleted but with its Workspace: one gone since it was read is a change
		// too, as a first save the loser read as not saved is.
		saved, err = ts.BrandKit().EditAt(row.ID, in.Revision).Refusing(ErrRevisionChanged, ErrRevisionChanged).
			SetAccentColor(in.AccentColor).
			SetTextColor(in.TextColor).
			SetBackgroundColor(in.BackgroundColor).
			SetHeadingFont(in.HeadingFont).
			SetBodyFont(in.BodyFont).
			SetLogoURL(in.LogoURL).
			SetWebsiteURL(in.WebsiteURL).
			SetButtonTextColor(in.ButtonTextColor).
			SetButtonRadius(in.ButtonRadius).
			SetFooterText(in.FooterText).
			Save(ctx)
		return err
	})
	return saved, err
}

// RecreateStarterTemplates makes the four starter Templates again from the saved Brand kit and
// returns them. It only adds Templates: an existing Template, Broadcast or Automation step is
// not touched. ErrNotSaved until the Brand kit has been saved.
func (m *Module) RecreateStarterTemplates(ctx context.Context, s *ent.Scoped) ([]*ent.EmailTemplate, error) {
	kit, err := m.Get(ctx, s)
	if err != nil {
		return nil, err
	}
	if !kit.Saved {
		return nil, ErrNotSaved
	}
	starters, err := m.renderStarters(ctx, kit)
	if err != nil {
		return nil, err
	}
	var made []*ent.EmailTemplate
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		made, err = m.createStarters(ctx, ts, starters)
		return err
	})
	return made, err
}

// renderedStarter is a starter with its document already rendered to the body to store.
type renderedStarter struct {
	starter  Starter
	authored emailrender.Authored
}

// renderStarters renders the four starter documents. The first render of a process starts the
// document runtime, which takes seconds, so it runs before a transaction opens: a transaction
// never holds its database connection through a render.
func (m *Module) renderStarters(ctx context.Context, kit Kit) ([]renderedStarter, error) {
	var out []renderedStarter
	for _, starter := range Starters(kit) {
		authored, err := m.templates.Prepare(ctx, &starter.Subject, starter.Doc)
		if err != nil {
			return nil, err
		}
		out = append(out, renderedStarter{starter: starter, authored: authored})
	}
	return out, nil
}

// createStarters writes rendered starters as Templates, inside the caller's transaction.
func (m *Module) createStarters(ctx context.Context, s *ent.Scoped, starters []renderedStarter) ([]*ent.EmailTemplate, error) {
	var made []*ent.EmailTemplate
	for _, r := range starters {
		tpl, err := m.templates.CreatePrepared(ctx, s, emailtemplates.CreatePreparedInput{
			Name: r.starter.Name, Subject: r.starter.Subject, Doc: r.starter.Doc, Authored: r.authored,
		})
		if err != nil {
			return nil, err
		}
		made = append(made, tpl)
	}
	return made, nil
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
		FooterText:      in.FooterText,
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
		FooterText:      row.FooterText,
		UpdatedAt:       row.UpdatedAt,
		Revision:        row.Revision,
	}
}

var (
	hexColor   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	fontFamily = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ,-]{0,199}$`)
)

// validate checks every value and returns the input with its colors in lower case. The values go
// into style attributes and attribute values of a document, so each is held to a tight charset
// rather than escaped.
func validate(in Input) (Input, error) {
	for _, c := range []struct {
		field string
		value *string
	}{
		{"accentColor", &in.AccentColor},
		{"textColor", &in.TextColor},
		{"backgroundColor", &in.BackgroundColor},
		{"buttonTextColor", &in.ButtonTextColor},
	} {
		if !hexColor.MatchString(*c.value) {
			return in, ErrInvalidColor.On(c.field).Args(map[string]any{"Field": c.field})
		}
		*c.value = strings.ToLower(*c.value)
	}
	for _, f := range []struct {
		field string
		value string
	}{{"headingFont", in.HeadingFont}, {"bodyFont", in.BodyFont}} {
		if !fontFamily.MatchString(f.value) {
			return in, ErrInvalidFont.On(f.field).Args(map[string]any{"Field": f.field})
		}
	}
	if err := validation.MaxLength(fieldname.LogoURL, in.LogoURL, bounds.BrandKitLogoURLMaxLength); err != nil {
		return in, err
	}
	if !validLogo(in.LogoURL) {
		return in, ErrInvalidLogo
	}
	if err := validation.MaxLength(fieldname.WebsiteURL, in.WebsiteURL, bounds.BrandKitWebsiteURLMaxLength); err != nil {
		return in, err
	}
	if !validWebsite(in.WebsiteURL) {
		return in, ErrInvalidWebsite
	}
	if err := validation.Range(fieldname.ButtonRadius, in.ButtonRadius,
		bounds.BrandKitButtonRadiusMin, bounds.BrandKitButtonRadiusMax); err != nil {
		return in, err
	}
	if err := validation.MaxLength(fieldname.FooterText, in.FooterText, bounds.BrandKitFooterTextMaxLength); err != nil {
		return in, err
	}
	if !validFooter(in.FooterText) {
		return in, ErrInvalidFooter
	}
	return in, nil
}

// The refusals of a Brand kit's values.
var (
	ErrInvalidColor   = validation.Refuse("brandkits: invalid color", i18n.ErrorsBrandkitColor)
	ErrInvalidFont    = validation.Refuse("brandkits: invalid font", i18n.ErrorsBrandkitFont)
	ErrInvalidLogo    = validation.RefuseField(fieldname.LogoURL, "brandkits: invalid logo", i18n.ErrorsBrandkitLogo)
	ErrInvalidWebsite = validation.RefuseField(fieldname.WebsiteURL, "brandkits: invalid website", i18n.ErrorsBrandkitWebsite)
	ErrInvalidFooter  = validation.RefuseField(fieldname.FooterText, "brandkits: invalid footer", i18n.ErrorsBrandkitFooter)
)

// validLogo accepts no logo, or an absolute http(s) URL that can be written into an attribute
// (attributeURL).
func validLogo(raw string) bool {
	if raw == "" {
		return true
	}
	u, ok := attributeURL(raw)
	return ok && (u.Scheme == "http" || u.Scheme == "https")
}

// validWebsite accepts no website, or an absolute https URL that can be written into an attribute
// (attributeURL): the starter Templates link their buttons to it.
func validWebsite(raw string) bool {
	if raw == "" {
		return true
	}
	u, ok := attributeURL(raw)
	return ok && u.Scheme == "https"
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

// validFooter accepts plain text: no control characters and no Liquid markup (the footer is
// written into a document as a text node, which the renderer escapes, but Liquid runs over the
// whole body), within the cap.
func validFooter(text string) bool {
	if strings.Contains(text, "{{") || strings.Contains(text, "{%") {
		return false
	}
	return !strings.ContainsFunc(text, unicode.IsControl)
}

// Kit is the Workspace's Brand kit, read now: a page or a message that is in the Workspace's brand
// as it stands (the confirmation email and its page, ADR 0013) reads it live, unlike a message
// authored under it.
func (*Brands) Kit(ctx context.Context, s *ent.Scoped) (Kit, error) {
	return get(ctx, s)
}
