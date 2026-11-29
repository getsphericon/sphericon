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
	"github.com/getsphericon/sphericon/ent/emailtemplateauthor"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/infra/db"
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

	// ErrBodyAndDoc: a write carries both a body and a document. A client writes one of them: the
	// document (the server builds the body from it) or the body (which clears the document).
	ErrBodyAndDoc = validation.Refuse("templates: write a body or a doc, not both", i18n.ErrorsBodyAndDoc)
	// ErrLintBodyOrDoc: a lint sends both a body and a document, or neither. It reads exactly one.
	ErrLintBodyOrDoc = validation.Refuse("templates: lint a body or a doc", i18n.ErrorsLintBodyOrDoc)
)

// Module holds no Workspace state: every call receives the Workspace-scoped client (ADR 0017).
// It holds the document renderer a save with a document runs, and the Brand kit a lint compares a
// message to: Lint, and the lint of a save in Views.
type Module struct {
	renderer *emaildoc.Renderer
	brands   Brands
}

// Brands reads the Workspace's brand the lint compares a message to: nil when it has saved no Brand
// kit (brandkits.Brands). It is given rather than imported: the Brand kit writes its starter
// Templates through this module.
type Brands interface {
	Brand(ctx context.Context, s *ent.Scoped) (*emailrender.Brand, error)
}

// New builds the templates module.
func New(renderer *emaildoc.Renderer, brands Brands) *Module {
	return &Module{renderer: renderer, brands: brands}
}

// Prepare renders a document to the body a save stores (emailrender.FromDocument), for a caller
// that renders before it opens a transaction (CreatePrepared) or renders without saving.
func (m *Module) Prepare(ctx context.Context, subject *string, doc []byte) (emailrender.Authored, error) {
	return emailrender.FromDocument(ctx, m.renderer, subject, doc)
}

// LintInput is a message to lint without a save: its subject and exactly one of Body and Doc, nil
// when absent.
type LintInput struct {
	Subject string
	Body    *string
	// Doc is the editor's JSON document, rendered as a save renders it (Prepare).
	Doc json.RawMessage
	// FromEmail is the address the message goes out with, checked as its sender; "" for none (a
	// Template's).
	FromEmail string
}

// Lint is the lint of ADR 0040 without a save, against the Workspace's Brand kit: of the body as it
// is, or of the document rendered as a save renders it (Prepare), which may set the subject.
// Exactly one of the body and the document is sent (ErrLintBodyOrDoc). A message that cannot
// render, a document included, is the report's Error; its warnings are advice for the author.
func (m *Module) Lint(ctx context.Context, s *ent.Scoped, in LintInput) (emailrender.Report, error) {
	subject, body := in.Subject, in.Body
	if (body == nil) == (in.Doc == nil) {
		return emailrender.Report{}, ErrLintBodyOrDoc
	}
	if body == nil {
		authored, err := m.Prepare(ctx, &subject, in.Doc)
		if errors.Is(err, emailrender.ErrInvalidContent) {
			return emailrender.Report{Error: err}, nil
		}
		if err != nil {
			return emailrender.Report{}, err
		}
		body = &authored.Body
	}
	return m.lint(ctx, s, emailrender.Message{Subject: subject, Body: *body, From: in.FromEmail})
}

// lint runs emailrender.Lint over a message against the Workspace's Brand kit.
func (m *Module) lint(ctx context.Context, s *ent.Scoped, msg emailrender.Message) (emailrender.Report, error) {
	brand, err := m.brands.Brand(ctx, s)
	if err != nil {
		return emailrender.Report{}, err
	}
	msg.Brand = brand
	return emailrender.Lint(msg), nil
}

// CreateInput is a new Template; nil Subject and Body keep their defaults.
type CreateInput struct {
	Name    string
	Subject *string
	Body    *string
	// Doc is the editor's JSON document, empty when the Template is written as HTML. The body is
	// built from it in the same save (ADR 0040).
	Doc json.RawMessage
}

// UpdateInput is a patch of a Template: a field that keeps leaves the stored value. A Doc is
// rendered to the body in the same save and stored with it; a Body alone clears the stored
// document, so the two never disagree. None of the fields can be cleared.
type UpdateInput struct {
	// Revision is the Template's revision the edit was made on (ADR 0119).
	Revision int64
	Name     patch.Field[string]
	Subject  patch.Field[string]
	Body     patch.Field[string]
	Doc      patch.Field[json.RawMessage]
}

// List returns a page of the Workspace's Templates with their authors, ascending by id (a
// catalogue).
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params) (pagination.Page[*ent.EmailTemplate], error) {
	return pagination.List(ctx, p, s.EmailTemplate().Query().WithAuthors(earliestFirst).Order(ent.Asc(emailtemplate.FieldID)))
}

// Get returns one Template of the Workspace with its authors (ADR 0132).
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.EmailTemplate, error) {
	tpl, err := s.EmailTemplate().Query().Where(emailtemplate.ID(id)).WithAuthors(earliestFirst).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return tpl, err
}

// Create stores a Template and returns it with its authors. The name is held to the name rule (validation.Name); a
// subject, body or document that cannot render is emailrender.ErrInvalidContent; the body is
// stored as written.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.EmailTemplate, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	c, err := emailrender.ResolveContent(ctx, m.renderer, in.Subject, in.Body, in.Doc, ErrBodyAndDoc)
	if err != nil {
		return nil, err
	}
	tpl, err := create(ctx, s, in.Name, in.Subject, c, in.Doc)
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
	authored := in.Authored
	return create(ctx, s.WithAuthor(ent.Author{}), name, &in.Subject, emailrender.Content{Body: &authored.Body, Authored: &authored}, in.Doc)
}

func create(ctx context.Context, s *ent.Scoped, name string, subject *string, c emailrender.Content, doc json.RawMessage) (*ent.EmailTemplate, error) {
	q := s.EmailTemplate().Create().
		SetName(name).
		SetNillableSubject(subject).
		SetNillableBody(c.Body)
	if c.Authored != nil {
		q.SetDoc(doc).SetEditorVersion(c.Authored.EditorVersion)
	}
	tpl, err := q.Save(ctx)
	return tpl, err
}

// Update applies the given fields and returns the Template with its authors, conditional on the revision the edit
// was made on (ADR 0119): ErrRevisionChanged when the Template has moved past it. A new name is
// held to the name rule (validation.Name). Through a Connection without mcp:send, a Template a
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
	c, err := emailrender.ResolveContent(ctx, m.renderer, in.Subject.Ptr(), in.Body.Ptr(), doc, ErrBodyAndDoc)
	if err != nil {
		return nil, err
	}
	update := s.EmailTemplate().EditAt(id, in.Revision).Refusing(ErrNotFound, ErrRevisionChanged).
		SetNillableName(in.Name.Ptr()).
		SetNillableSubject(in.Subject.Ptr()).
		SetNillableBody(c.Body)
	switch {
	case c.Authored != nil:
		update.SetDoc(doc).SetEditorVersion(c.Authored.EditorVersion)
	case c.Body != nil:
		update.ClearDoc().ClearEditorVersion()
	}
	tpl, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, tpl.ID)
}

// earliestFirst orders a Template's authors by their first write (ADR 0132). A Template is never
// approved, so they are every author since it was made.
func earliestFirst(q *ent.EmailTemplateAuthorQuery) {
	q.Order(ent.Asc(emailtemplateauthor.FieldCreatedAt), ent.Asc(emailtemplateauthor.FieldID))
}

// The unique constraint of the Template's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("EmailTemplate"),
		"the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"),
)

// Delete removes a Template.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	err := s.EmailTemplate().DeleteOneID(id).Exec(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
