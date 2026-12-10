// Package tags is the catalogue of Tags and the one place a Contact's Tags are listed
// (ADR 0016). A Tag is a presence-only, workspace-scoped label (GLOSSARY); it is
// auto-created the first time it is applied (Module.EnsureIn), like a Custom field. Applying
// and removing one writes the Contact, so it is the contacts module's (contacts.Module.ApplyTagIn,
// RemoveTagIn, SetTagsIn, ADR 0102: only the owner writes a table), which returns this
// package's refusals. Handlers on /site and /api stay thin adapters: scope check, call,
// map. Tag-based targeting is not here — it is the has-Tag rule of the segments engine. Deleting a Tag from the
// catalogue is the use case internal/usecase/tagdeletion (ADR 0102): the modules
// that name a Tag sit above this one, so the check of their Live use is not here.
package tags

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/tagname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Domain errors. Callers match with errors.Is.
var (
	// ErrContactNotFound: no such Contact in this Workspace.
	ErrContactNotFound = validation.NotFound("tags: contact not found", i18n.ErrorsContactNotFound)

	// ErrNotFound: no such Tag in this Workspace.
	ErrNotFound = validation.NotFound("tags: tag not found", i18n.ErrorsTagNotFound)
)

// Module is the tags module. Every call receives the Workspace-scoped client (ADR 0017) built
// by the entry point, so the module writes no Workspace predicate and cannot name another
// Workspace.
type Module struct{}

// New builds the tags module.
func New() *Module { return &Module{} }

// List returns the Workspace's Tag catalogue ordered by name.
func (m *Module) List(ctx context.Context, s *ent.Scoped, search string) ([]*ent.Tag, error) {
	q := s.Tag().Query()
	if search != "" {
		q.Where(tag.NameContainsFold(search))
	}
	return q.Order(ent.Asc(tag.FieldName)).All(ctx)
}

// Page returns one page of the Workspace's Tags read by cursor (ADR 0222), newest first with the id
// as the tiebreaker. A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[*ent.Tag], error) {
	return pageOf(ctx, s.Tag().Query(), p)
}

// PageForContact is Page of the Tags a Contact has. ErrNotFound when the Workspace has no such
// Contact.
func (m *Module) PageForContact(ctx context.Context, s *ent.Scoped, contactID int64, p pagination.NewestParams) (pagination.NewestPage[*ent.Tag], error) {
	if err := requireContact(ctx, s, contactID); err != nil {
		return pagination.NewestPage[*ent.Tag]{}, err
	}
	return pageOf(ctx, s.Tag().Query().Where(tag.HasContactsWith(contact.ID(contactID))), p)
}

// pageOf is the page of the Tags q reads, newest first.
func pageOf(ctx context.Context, q *ent.TagQuery, p pagination.NewestParams) (pagination.NewestPage[*ent.Tag], error) {
	after, limit, err := p.Window()
	if err != nil {
		return pagination.NewestPage[*ent.Tag]{}, err
	}
	rows, err := q.
		Where(predicate.Tag(after.Before())).
		Order(tag.OrderOption(pagination.NewestFirst)).
		Limit(limit + 1).
		All(ctx)
	if err != nil {
		return pagination.NewestPage[*ent.Tag]{}, err
	}
	return pagination.NewestPageOf(rows, limit, func(r *ent.Tag) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) }), nil
}

// ForContact returns the Tags a Contact has, ordered by name.
func (m *Module) ForContact(ctx context.Context, s *ent.Scoped, contactID int64) ([]*ent.Tag, error) {
	if err := requireContact(ctx, s, contactID); err != nil {
		return nil, err
	}
	return s.Tag().Query().
		Where(tag.HasContactsWith(contact.ID(contactID))).
		Order(ent.Asc(tag.FieldName)).
		All(ctx)
}

// The unique constraint of the Tag's table (ADR 0106): a name is the Workspace's once.
var _ = db.Declare(
	db.Fault("tags_workspace_id_name_key", "a Tag is created only by Module.EnsureIn, ON CONFLICT (name_key, workspace_id) DO NOTHING, and is never renamed"),
)

// EnsureIn returns the Tag named name, creating it on first use, inside the transaction s is
// bound to: applying a Tag to a Contact (contacts.Module.ApplyTagIn) auto-creates it, like a Custom field.
// The name is held to the name rule (validation.Name): trimmed, and refused when blank or too long.
// A name that differs from a Tag's only in case is that Tag (tagname), which keeps its own name.
func (m *Module) EnsureIn(ctx context.Context, s *ent.Scoped, name string) (*ent.Tag, error) {
	name, err := validation.Name(name)
	if err != nil {
		return nil, err
	}
	// DO NOTHING, not Ignore: an insert is the audited create of the Tag (ADR 0022),
	// a conflict writes nothing.
	err = s.Tag().Create().
		SetName(name).
		SetNameKey(tagname.Key(name)).
		OnConflictColumns(tag.FieldNameKey, tag.FieldWorkspaceID).
		DoNothing().
		Exec(ctx)
	_, err = db.Inserted(err)
	if err != nil {
		return nil, err
	}
	return s.Tag().Query().Where(Named(name)).Only(ctx)
}

// Stored reports whether the Workspace has a Tag stored under exactly name, its case included: the
// name its contact.tagged and contact.untagged Events carry.
func (m *Module) Stored(ctx context.Context, s *ent.Scoped, name string) (bool, error) {
	ok, err := s.Tag().Query().Where(tag.Name(name)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up tag %q: %w", name, err)
	}
	return ok, nil
}

// ByNames returns the Workspace's Tags that the names name, whatever their case (tagname), keyed
// by the name asked: a name no Tag has is not a key.
func (m *Module) ByNames(ctx context.Context, s *ent.Scoped, names []string) (map[string]*ent.Tag, error) {
	byName := map[string]*ent.Tag{}
	if len(names) == 0 {
		return byName, nil
	}
	keys := make([]string, len(names))
	for i, name := range names {
		keys[i] = tagname.Key(name)
	}
	found, err := s.Tag().Query().Where(tag.NameKeyIn(keys...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("look up tags by name: %w", err)
	}
	byKey := make(map[string]*ent.Tag, len(found))
	for _, t := range found {
		byKey[t.NameKey] = t
	}
	for i, name := range names {
		if t, ok := byKey[keys[i]]; ok {
			byName[name] = t
		}
	}
	return byName, nil
}

// Named is the predicate of the Tag called name, whatever its case (tagname).
func Named(name string) predicate.Tag {
	return tag.NameKey(tagname.Key(name))
}

// Get returns the Tag with the given id, ErrNotFound when the Workspace has none.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Tag, error) {
	t, err := s.Tag().Get(ctx, id)
	return t, db.NotFoundAs(err, ErrNotFound)
}

func requireContact(ctx context.Context, s *ent.Scoped, contactID int64) error {
	_, err := s.Contact().Get(ctx, contactID)
	return db.NotFoundAs(err, ErrContactNotFound)
}
