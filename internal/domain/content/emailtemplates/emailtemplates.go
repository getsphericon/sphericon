// Package emailtemplates is the one place an email Template is listed, read, written
// and deleted. Handlers on /site and /api stay thin adapters: scope check, call,
// map. Transactional send reads a Template through Get, by reference (ADR 0005);
// copy-at-author-time (ADR 0003) is marketing only and lives elsewhere.
package emailtemplates

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Domain errors. Callers match with errors.Is.
var (
	// ErrNotFound: no such Template in this Workspace.
	ErrNotFound = validation.NotFound("templates: template not found", i18n.ErrorsTemplateNotFound)
	// ErrRevisionChanged is an update made on a revision the Template has moved past (ADR 0119):
	// someone wrote it since the client read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("templates: template changed since it was read", i18n.ErrorsTemplateRevisionChanged).Coded(validation.CodeRevisionChanged)
)

// Module holds no Workspace state: every call receives the Workspace-scoped client (ADR 0017).
// It holds the document renderer a save with a document runs, and builds the Brand kit module the
// lint reads: the colors of text and the footer, and the style of a Lint that names none.
type Module struct {
	renderer *emaildoc.Renderer
	kits     *brandkits.Module
}

// New builds the templates module over the document renderer.
func New(renderer *emaildoc.Renderer) *Module {
	return &Module{renderer: renderer, kits: brandkits.New()}
}

// Prepare renders a document to the body a save stores (emailrender.FromDocument), for a caller
// that renders before it opens a transaction (CreatePrepared) or renders without saving.
func (m *Module) Prepare(ctx context.Context, subject *string, doc []byte) (emailrender.Authored, error) {
	return emailrender.FromDocument(ctx, m.renderer, subject, doc)
}

// LintInput is a message to lint without a save: its subject, preview text, style and document
// (ADR 0218).
type LintInput struct {
	Subject     string
	PreviewText string
	// Style is the message's style; nil takes the Workspace's Brand kit's, as a save without one.
	Style *emailblocks.Style
	// Doc is the email's document, BlockNote's Block[], checked and rendered with the style and the
	// preview text (emailblocks.Render).
	Doc json.RawMessage
	// FromEmail is the address the message goes out with, checked as its sender; "" for none (a
	// Template's).
	FromEmail string
}

// Lint is the lint of ADR 0040 without a save: of the document rendered in Go with its style and
// preview text (ADR 0218), the style the Workspace's Brand kit's when the input names none. A
// message that cannot render, its document or style included, is the report's Error with the
// reason; its warnings are advice for the author.
func (m *Module) Lint(ctx context.Context, s *ent.Scoped, in LintInput) (emailrender.Report, error) {
	kit, err := m.kits.Get(ctx, s)
	if err != nil {
		return emailrender.Report{}, err
	}
	style := kit.Style()
	if in.Style != nil {
		style = *in.Style
	}
	body, err := emailrender.RenderBlocks(in.Doc, style, in.PreviewText)
	if errors.Is(err, emailrender.ErrInvalidContent) {
		return emailrender.Report{Error: err}, nil
	}
	if err != nil {
		return emailrender.Report{}, err
	}
	return lintWith(kit, emailrender.Message{Subject: in.Subject, Body: body, From: in.FromEmail}), nil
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
	Name    string
	Subject *string
	// Doc is the editor's JSON document, empty while nothing is written. The body is built from it
	// in the same save (ADR 0040, ADR 0216).
	Doc json.RawMessage
}

// UpdateInput is a patch of a Template: a field that keeps leaves the stored value. A Doc is
// rendered to the body in the same save and stored with it, so the two never disagree. None of
// the fields can be cleared.
type UpdateInput struct {
	// Revision is the Template's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision *int64
	Name     patch.Field[string]
	Subject  patch.Field[string]
	Doc      patch.Field[json.RawMessage]
}

// List returns a page of the Workspace's Templates with their authors, ascending by id (a
// catalogue).
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params, search string) (pagination.Page[*ent.EmailTemplate], error) {
	q := s.EmailTemplate().Query()
	if search != "" {
		q.Where(emailtemplate.Or(emailtemplate.NameContainsFold(search), emailtemplate.SubjectContainsFold(search)))
	}
	return pagination.List(ctx, p, q.WithAuthors(ent.EmailTemplateAuthorsEarliestFirst).Order(ent.Asc(emailtemplate.FieldID)))
}

// Get returns one Template of the Workspace with its authors (ADR 0132).
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.EmailTemplate, error) {
	tpl, err := s.EmailTemplate().Query().Where(emailtemplate.ID(id)).WithAuthors(ent.EmailTemplateAuthorsEarliestFirst).Only(ctx)
	return tpl, db.NotFoundAs(err, ErrNotFound)
}

// Create stores a Template and returns it with its authors. The name is held to the name rule (validation.Name); a
// subject or document that cannot render is emailrender.ErrInvalidContent; the body is the
// document's render.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.EmailTemplate, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	c, err := emailrender.ResolveContent(ctx, m.renderer, in.Subject, in.Doc)
	if err != nil {
		return nil, err
	}
	tpl, err := create(ctx, s, name, in.Subject, c, in.Doc)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, tpl.ID)
}

// CreatePreparedInput is a Template of a document already rendered by Prepare: its name, its
// subject, the document and what Prepare rendered of it.
type CreatePreparedInput struct {
	Name     string
	Subject  string
	Doc      json.RawMessage
	Authored emailrender.Authored
}

// CreatePrepared stores a Template of a document already rendered by Prepare, for a caller that
// renders before it opens a transaction so that no database connection is held through the render
// (the Brand kit's starters). It is not linted, and it records no author (ADR 0132): the app wrote
// the document, not the person whose request made it.
func (m *Module) CreatePrepared(ctx context.Context, s *ent.Scoped, in CreatePreparedInput) (*ent.EmailTemplate, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	return create(ctx, s.WithAuthor(ent.Author{}), name, &in.Subject, emailrender.Content{Body: &in.Authored.Body, Authored: &in.Authored}, in.Doc)
}

func create(ctx context.Context, s *ent.Scoped, name string, subject *string, c emailrender.Content, doc json.RawMessage) (*ent.EmailTemplate, error) {
	q := s.EmailTemplate().Create().
		SetName(name).
		SetNillableSubject(subject).
		SetNillableBody(c.Body)
	if c.Authored != nil {
		q.SetDoc(doc).SetEditorVersion(c.Authored.EditorVersion)
	}
	return q.Save(ctx)
}

// Update applies the given fields and returns the Template with its authors, conditional on the revision the edit
// was made on (ADR 0119): ErrRevisionChanged when the Template has moved past it. A new name is
// held to the name rule (validation.Name). Through an Agent connection without mcp:send, a Template a
// Transactional send has referenced is ErrSendLocked (ADR 0132).
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (*ent.EmailTemplate, error) {
	if err := refuseSendLocked(ctx, s, id); err != nil {
		return nil, err
	}
	name, err := validation.NamePatch(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	doc, _ := in.Doc.Get()
	c, err := emailrender.ResolveContent(ctx, m.renderer, in.Subject.Ptr(), doc)
	if err != nil {
		return nil, err
	}
	update := s.EmailTemplate().EditAt(id, in.Revision).Refusing(ErrNotFound, ErrRevisionChanged).
		SetNillableName(in.Name.Ptr()).
		SetNillableSubject(in.Subject.Ptr()).
		SetNillableBody(c.Body)
	if c.Authored != nil {
		update.SetDoc(doc).SetEditorVersion(c.Authored.EditorVersion)
	}
	tpl, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, tpl.ID)
}

// The unique constraint of the Template's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("EmailTemplate"),
		schema.AuthorsUnapprovedFault),
)

// Delete removes a Template.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return db.NotFoundAs(s.EmailTemplate().DeleteOneID(id).Exec(ctx), ErrNotFound)
}
