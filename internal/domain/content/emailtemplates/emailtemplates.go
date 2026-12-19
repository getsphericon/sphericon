// Package emailtemplates is the one place an email Template is listed, read, written
// and deleted. Handlers on /site and /api stay thin adapters: scope check, call,
// map. Transactional send reads a Template through Get, by reference (ADR 0005);
// copy-at-author-time (ADR 0003) is marketing only and lives elsewhere.
package emailtemplates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/emailtemplatetransactionaluse"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Domain errors. Callers match with errors.Is.
var (
	// ErrNotFound: no such Template in this Workspace.
	ErrNotFound = validation.NotFound("templates: template not found", i18n.ErrorsTemplateNotFound)
	// ErrRevisionChanged is an update made on a revision the Template has moved past (ADR 0119):
	// someone wrote it since the client read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("templates: template changed since it was read", i18n.ErrorsTemplateRevisionChanged).Coded(validation.CodeRevisionChanged)
)

// ErrPurposeUnknown is a Template created with a purpose that is neither marketing nor
// transactional (ADR 0255): the purpose has no default, so none is assumed for it.
var ErrPurposeUnknown = validation.RefuseField(fieldname.Purpose, "templates: unknown purpose", i18n.ErrorsTemplatePurposeUnknown)

// footerTagRefused is a footer tag a transactional Template holds in the field named (ADR 0255): it
// has no Sending source and no footer.
func footerTagRefused(field string) error {
	return validation.RefuseField(field, "templates: a transactional template cannot use the footer's tags", i18n.ErrorsTransactionalTemplateFooterTag)
}

// refuseFooterTags refuses a transactional Template whose subject, preview text or document uses
// {{ unsubscribe_url }} or {{ postal_address }}, each field that does on its own (ADR 0255). A
// marketing Template is never refused.
func refuseFooterTags(purpose templatepurpose.Purpose, w emailrender.Written) error {
	if purpose != templatepurpose.Transactional {
		return nil
	}
	uses := func(text string) bool {
		return emailrender.UsedFooterTags(text).Any()
	}
	var refusals []error
	if w.Subject != nil && uses(*w.Subject) {
		refusals = append(refusals, footerTagRefused(fieldname.Subject))
	}
	if uses(w.PreviewText) {
		refusals = append(refusals, footerTagRefused(fieldname.PreviewText))
	}
	if uses(string(w.Doc)) {
		refusals = append(refusals, footerTagRefused(fieldname.Doc))
	}
	return validation.Fields(refusals...)
}

// Module holds no Workspace state: every call receives the Workspace-scoped client (ADR 0017).
// It builds the Brand kit module, whose style a Template made without one takes and whose
// colors of text and footer the lint reads.
type Module struct {
	kits *brandkits.Module
}

// New builds the templates module.
func New() *Module {
	return &Module{kits: brandkits.New()}
}

// LintInput is a message to lint without a save: its subject, preview text, style and document
// (ADR 0218).
type LintInput struct {
	Subject     string
	PreviewText string
	// Style is the message's style; nil takes the Workspace's Brand kit's, as a save without one.
	Style *emailblocks.Style
	// Doc is the email's document, BlockNote's Block[], checked and rendered with the style and the
	// preview text (emailblocksrender.Render).
	Doc json.RawMessage
	// FromEmail is the address the message goes out with, checked as its sender; "" for none (a
	// Template's). Text that is no address is refused on the field.
	FromEmail string
}

// Lint is the lint of ADR 0040 without a save: of the body a save builds from the content
// (emailrender.Build, ADR 0218), the style the Workspace's Brand kit's when the input names none,
// as a create without one takes it. A message that cannot render, its document or style included,
// is the report's Error with every reason; its warnings are advice for the author.
func (m *Module) Lint(ctx context.Context, s *ent.Scoped, in LintInput) (emailrender.Report, error) {
	kit, err := m.kits.Get(ctx, s)
	if err != nil {
		return emailrender.Report{}, err
	}
	// The kit is read for the lint already: a write without a style takes its style.
	style := lo.FromPtrOr(in.Style, kit.Style())
	body, err := emailrender.Build(emailrender.Written{Subject: &in.Subject, PreviewText: in.PreviewText, Style: style, Doc: in.Doc})
	if refused, ok := errors.AsType[*validation.FieldsError](err); ok {
		return emailrender.Report{Error: emailrender.InvalidContent("", refused.Reasons())}, nil
	}
	if errors.Is(err, emailrender.ErrInvalidContent) {
		return emailrender.Report{Error: err}, nil
	}
	if err != nil {
		return emailrender.Report{}, err
	}
	// A From that is no address is no sender to read the checks on: it is refused, naming the field,
	// not skipped as if the message had none.
	var from emailaddress.Address
	if strings.TrimSpace(in.FromEmail) != "" {
		if from, err = validation.ParseEmail(fieldname.FromEmail, in.FromEmail); err != nil {
			return emailrender.Report{}, err
		}
	}
	return lintWith(kit, emailrender.Message{Subject: in.Subject, Body: body, From: from}), nil
}

// lint runs emailrender.Lint over a message with the Workspace's Brand kit.
func (m *Module) lint(ctx context.Context, s *ent.Scoped, msg emailrender.Message) (emailrender.Report, error) {
	kit, err := m.kits.Get(ctx, s)
	if err != nil {
		return emailrender.Report{}, err
	}
	return lintWith(kit, msg), nil
}

// lintWith runs emailrender.Lint over a message with the kit: the colors of text that names none
// and the footer, none for a Workspace that has saved no kit.
func lintWith(kit brandkits.Kit, msg emailrender.Message) emailrender.Report {
	msg.Brand = kit.Brand()
	return emailrender.Lint(msg)
}

// CreateInput is a new Template; a nil Subject keeps its default.
type CreateInput struct {
	Name string
	// Purpose is what the Template is for, fixed from now on (ADR 0255).
	Purpose templatepurpose.Purpose
	Subject *string
	// PreviewText is the line an inbox shows after the subject; "" for none.
	PreviewText string
	// Style is the message's style; nil takes the Workspace's Brand kit (its defaults while none is
	// saved), copied into the Template (ADR 0218).
	Style *emailblocks.Style
	// Doc is the document of Email blocks, empty while nothing is written. The body is rendered from
	// it in the same save (emailrender.Build).
	Doc json.RawMessage
}

// UpdateInput is a patch of a Template: a field that keeps leaves the stored value. A change of its
// content renders the body again from the content as it then is, in the same save, so the body
// never disagrees with what it is rendered from. None of the fields can be cleared.
type UpdateInput struct {
	// Revision is the Template's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision    *int64
	Name        patch.Field[string]
	Subject     patch.Field[string]
	PreviewText patch.Field[string]
	Style       patch.Field[emailblocks.Style]
	Doc         patch.Field[json.RawMessage]
}

// ListFilter narrows a list of Templates: by text in the name or subject, and by the purposes the
// Templates were made for (every purpose for none).
type ListFilter struct {
	Search   string
	Purposes []templatepurpose.Purpose
}

// List returns a page of the Workspace's Templates with their authors, ascending by id (a
// catalogue).
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params, in ListFilter) (pagination.Page[*ent.EmailTemplate], error) {
	return pagination.List(ctx, p, listQuery(s, in).Order(ent.Asc(emailtemplate.FieldID)))
}

// Page returns one page of the Workspace's Templates with their authors, newest first with the id
// as the tiebreaker (ADR 0222). A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, in ListFilter) (pagination.NewestPage[*ent.EmailTemplate], error) {
	return pagination.ReadNewest(ctx, listQuery(s, in), p, func(r *ent.EmailTemplate) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// listQuery is the Templates a search and the purposes let through (every purpose for none), with their
// authors.
func listQuery(s *ent.Scoped, in ListFilter) *ent.EmailTemplateQuery {
	q := s.EmailTemplate().Query()
	if len(in.Purposes) > 0 {
		q.Where(emailtemplate.PurposeIn(in.Purposes...))
	}
	if in.Search != "" {
		q.Where(emailtemplate.Or(emailtemplate.NameContainsFold(in.Search), emailtemplate.SubjectContainsFold(in.Search)))
	}
	return q.WithAuthors(ent.EmailTemplateAuthorsEarliestFirst)
}

// Get returns one Template of the Workspace with its authors (ADR 0132).
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.EmailTemplate, error) {
	tpl, err := s.EmailTemplate().Query().Where(emailtemplate.ID(id)).WithAuthors(ent.EmailTemplateAuthorsEarliestFirst).Only(ctx)
	return tpl, db.NotFoundAs(err, ErrNotFound)
}

// Create stores a Template and returns it with its authors. The name is held to the name rule
// (validation.Name); a write without a style takes the Brand kit's; the body is the render of the
// content (emailrender.Build), which refuses a document or style that does not fit the Email blocks
// with every reason.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.EmailTemplate, error) {
	if !in.Purpose.Valid() {
		return nil, ErrPurposeUnknown
	}
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	style, err := m.kits.StyleOr(ctx, s, in.Style)
	if err != nil {
		return nil, err
	}
	written := emailrender.Written{Subject: in.Subject, PreviewText: in.PreviewText, Style: style, Doc: in.Doc}
	if err := refuseFooterTags(in.Purpose, written); err != nil {
		return nil, err
	}
	tpl, err := create(ctx, s, name, in.Purpose, written)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, tpl.ID)
}

// CreateStarter stores a starter Template of the Brand kit (brandkits.Starters) in the caller's
// transaction, rendered as any Template is. It is not linted, and it records no author (ADR 0132):
// the app wrote the document, not the person whose request made it.
func (m *Module) CreateStarter(ctx context.Context, s *ent.Scoped, starter brandkits.Starter) (*ent.EmailTemplate, error) {
	name, err := validation.Name(starter.Name)
	if err != nil {
		return nil, err
	}
	return create(ctx, s.WithAuthor(ent.Author{}), name, templatepurpose.Marketing, emailrender.Written{
		Subject: &starter.Subject, Style: starter.Style, Doc: starter.Doc,
	})
}

func create(ctx context.Context, s *ent.Scoped, name string, purpose templatepurpose.Purpose, w emailrender.Written) (*ent.EmailTemplate, error) {
	body, err := emailrender.Build(w)
	if err != nil {
		return nil, err
	}
	q := s.EmailTemplate().Create().
		SetName(name).
		SetPurpose(purpose).
		SetNillableSubject(w.Subject).
		SetPreviewText(w.PreviewText).
		SetStyle(w.Style).
		SetBody(body)
	if len(w.Doc) > 0 {
		q.SetDoc(w.Doc)
	}
	return q.Save(ctx)
}

// Update applies the given fields and returns the Template with its authors, conditional on the revision the edit
// was made on (ADR 0119): ErrRevisionChanged when the Template has moved past it. A new name is
// held to the name rule (validation.Name). A change of the content renders the body again from the
// stored content with the change (emailrender.Build) and writes all of it, so a body always is the
// render of the content stored beside it.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (*ent.EmailTemplate, error) {
	name, err := validation.NamePatch(in.Name)
	if err != nil {
		return nil, err
	}
	update := s.EmailTemplate().EditAt(id, in.Revision).Refusing(ErrNotFound, ErrRevisionChanged).
		SetNillableName(name.Ptr())
	content := emailrender.ContentPatch{Subject: in.Subject, PreviewText: in.PreviewText, Style: in.Style, Doc: in.Doc}
	if content.Changes() {
		stored, purpose, err := storedContent(ctx, s, id)
		if err != nil {
			return nil, err
		}
		written := content.Over(stored)
		if err := refuseFooterTags(purpose, written); err != nil {
			return nil, err
		}
		body, err := emailrender.Build(written)
		if err != nil {
			return nil, err
		}
		update.SetSubject(*written.Subject).
			SetPreviewText(written.PreviewText).
			SetStyle(written.Style).
			SetBody(body)
		if len(written.Doc) > 0 {
			update.SetDoc(written.Doc)
		}
	}
	tpl, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, tpl.ID)
}

// storedContent is the content the Template id holds and its purpose, read without its authors or
// its body, which an edit of the content renders again.
func storedContent(ctx context.Context, s *ent.Scoped, id int64) (emailrender.Written, templatepurpose.Purpose, error) {
	tpl, err := s.EmailTemplate().Query().Where(emailtemplate.ID(id)).
		Select(emailtemplate.FieldSubject, emailtemplate.FieldPreviewText, emailtemplate.FieldStyle, emailtemplate.FieldDoc, emailtemplate.FieldPurpose).
		Only(ctx)
	if err != nil {
		return emailrender.Written{}, "", db.NotFoundAs(err, ErrNotFound)
	}
	return emailrender.Written{Subject: &tpl.Subject, PreviewText: tpl.PreviewText, Style: tpl.Style, Doc: tpl.Doc}, tpl.Purpose, nil
}

// The unique constraint of the Template's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("EmailTemplate"),
		authortable.UnapprovedFault),
)

var _ = db.Declare(
	db.Fault("email_template_transactional_uses_template_id_key",
		"the Latch is inserted ON CONFLICT (template_id) DO NOTHING (Module.LatchTransactionalUse)"),
)

// LatchTransactionalUse sets the Latch of the Template id, the row that records that a Transactional
// send has referenced it (ADR 0132); sending decides when (internal/domain/sending/templateuse).
// A Template already latched keeps it as it is; the Latch is never cleared.
func (m *Module) LatchTransactionalUse(ctx context.Context, s *ent.Scoped, id int64) error {
	_, err := s.EmailTemplateTransactionalUse().Create().
		SetTemplateID(id).
		OnConflictColumns(emailtemplatetransactionaluse.FieldTemplateID).
		DoNothing().
		ID(ctx)
	if _, err := db.Inserted(err); err != nil {
		return fmt.Errorf("templates: latch the transactional use of %d: %w", id, err)
	}
	return nil
}

// Delete removes a Template.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return db.NotFoundAs(s.EmailTemplate().DeleteOneID(id).Exec(ctx), ErrNotFound)
}
