// Package topics is the Topic domain module (ADR 0276): a subject a person can leave as a whole,
// named for the people who read it. A Topic is archived, never deleted, so the opt-outs of it stay
// (ADR 0100); its name is unique among the Topics that are not archived, and may change at any time.
// What belongs to a Topic and what leaving it stops are the modules of the senders and of the
// opt-outs, which read it from here.
package topics

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/topic"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrNotFound: no such Topic in this Workspace.
	ErrNotFound = validation.NotFound("topics: topic not found", i18n.ErrorsTopicNotFound)
	// ErrArchived: the Topic is archived, so it is read-only until it is restored (ADR 0100).
	ErrArchived = validation.Conflict("topics: topic is archived", i18n.ErrorsTopicArchived).Coded(validation.CodeArchived)
	// ErrRevisionChanged: the update was made on a revision the Topic has moved past (ADR 0119):
	// someone wrote it since the client read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("topics: topic changed since it was read", i18n.ErrorsTopicRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrNameTaken: a Topic that is not archived already has the name. Its message names it
	// (Args "Name").
	ErrNameTaken = validation.ConflictField(fieldname.Name, "topics: name taken", i18n.ErrorsTopicNameTaken)
	// ErrRestoreNameTaken: the name of the archived Topic has been taken since, so it is not
	// restored. Its message names the name (Args "Name").
	ErrRestoreNameTaken = validation.Conflict("topics: name taken since the topic was archived", i18n.ErrorsTopicRestoreNameTaken).Coded(validation.CodeAlreadyExists)
)

// The unique index of the Topics' names (ADR 0106): a client reaches it with a name another Topic
// that is not archived holds, from a create, a rename or a restore.
var constraints = db.Declare(
	db.Refusal("topics_workspace_id_name", ErrNameTaken),
)

// Module is the one place a Topic is created, renamed and restored; its archive is the unchecked one
// of topics/topicsunchecked, which the use case internal/usecase/topicarchiving runs after the
// Removal check (ADR 0110): the Automations and Broadcasts that belong to a Topic are above this
// module. It holds no client: every call takes the Workspace's scoped client (ADR 0017). now is the
// Instance clock an archive is dated by.
type Module struct {
	now func() time.Time
}

// New builds the Topics module.
func New(now func() time.Time) *Module { return &Module{now: now} }

// Now is the Instance clock, which the unchecked archive dates an archive by.
func (m *Module) Now() time.Time { return m.now() }

// CreateInput is a new Topic.
type CreateInput struct {
	Name string
}

// UpdateInput is a patch of a Topic: a field that keeps leaves the stored value.
type UpdateInput struct {
	// Revision is the Topic's revision the edit was made on (ADR 0119); nil names none, and the
	// last write wins (ADR 0205).
	Revision *int64
	Name     patch.Field[string]
}

// ListFilter is what a list of Topics narrows to.
type ListFilter struct {
	// Archived lists the archived Topics instead of the kept ones.
	Archived bool
	Search   string
}

// Create stores a Topic. A blank or too long name is refused, and so is one a Topic that is not
// archived has (ErrNameTaken, naming it).
func (m *Module) Create(ctx context.Context, ws *ent.Scoped, in CreateInput) (*ent.Topic, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	var row *ent.Topic
	err = constraints.Write(ctx, ws, func() (err error) {
		row, err = ws.Topic().Create().SetName(name).Save(ctx)
		return err
	})
	if err != nil {
		return nil, named(err, name)
	}
	return row, nil
}

// Update renames a Topic, as Create holds the name to. An archived Topic is ErrArchived: it is
// read-only until it is restored (ADR 0100). The edit is conditioned on the revision it was made on
// (ADR 0119): ErrRevisionChanged when the Topic has moved past it; a missing one is ErrNotFound.
func (m *Module) Update(ctx context.Context, ws *ent.Scoped, id int64, in UpdateInput) (*ent.Topic, error) {
	name, err := validation.NamePatch(in.Name)
	if err != nil {
		return nil, err
	}
	var row *ent.Topic
	err = constraints.Write(ctx, ws, func() (err error) {
		q := ws.Topic().EditAt(id, in.Revision).Where(topic.ArchivedAtIsNil()).
			Refusing(ErrNotFound, ErrRevisionChanged, RefuseArchived)
		name.ApplySet(q.SetName)
		row, err = q.Save(ctx)
		return err
	})
	if err != nil {
		if v, ok := name.Get(); ok {
			err = named(err, v)
		}
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return row, nil
}

// RefuseArchived is ErrArchived for an archived Topic: the refusal of an update conditioned on its
// not being archived.
func RefuseArchived(t *ent.Topic) error {
	if t.ArchivedAt != nil {
		return ErrArchived
	}
	return nil
}

// Get returns one Topic, archived or not. An unknown id is ErrNotFound.
func (m *Module) Get(ctx context.Context, ws *ent.Scoped, id int64) (*ent.Topic, error) {
	row, err := ws.Topic().QueryWithArchived().Where(topic.ID(id)).Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// List returns one page of the Workspace's Topics, ascending by id: the kept ones, or with Archived
// the archived ones.
func (m *Module) List(ctx context.Context, ws *ent.Scoped, p pagination.Params, filter ListFilter) (pagination.Page[*ent.Topic], error) {
	return pagination.List(ctx, p, listQuery(ws, filter).Order(ent.Asc(topic.FieldID)))
}

// ChoiceFilter describes which Topics can appear in a selector.
type ChoiceFilter struct {
	Search          string
	IncludeArchived bool
	ExcludedIDs     []int64
}

// ListChoices searches eligible Topics before paging. Historical opt-outs may name
// archived Topics, while a new sender can only choose a kept Topic.
func (m *Module) ListChoices(ctx context.Context, ws *ent.Scoped, p pagination.Params, filter ChoiceFilter) (pagination.Page[*ent.Topic], error) {
	q := ws.Topic().Query()
	if filter.IncludeArchived {
		q = ws.Topic().QueryWithArchived()
	}
	if len(filter.ExcludedIDs) > 0 {
		q.Where(topic.IDNotIn(filter.ExcludedIDs...))
	}
	return pagination.List(ctx, p, searchQuery(q, filter.Search).Order(ent.Asc(topic.FieldID)))
}

// Page returns one page of the Workspace's Topics, newest first with the id as the tiebreaker
// (ADR 0222): the kept ones, or with Archived the archived ones. A cursor no page handed out is
// pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, ws *ent.Scoped, p pagination.NewestParams, filter ListFilter) (pagination.NewestPage[*ent.Topic], error) {
	return pagination.ReadNewest(ctx, listQuery(ws, filter), p, func(r *ent.Topic) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// ByIDs returns the Workspace's Topics of the ids, archived or not, keyed by id. An id with no Topic
// is left out.
func (m *Module) ByIDs(ctx context.Context, ws *ent.Scoped, ids []int64) (map[int64]*ent.Topic, error) {
	if len(ids) == 0 {
		return map[int64]*ent.Topic{}, nil
	}
	rows, err := ws.Topic().QueryWithArchived().Where(topic.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(r *ent.Topic) (int64, *ent.Topic) { return r.ID, r }), nil
}

// Kept returns every Topic that is not archived, ascending by id: the subjects a Preference page
// offers (ADR 0276).
func (m *Module) Kept(ctx context.Context, ws *ent.Scoped) ([]*ent.Topic, error) {
	return ws.Topic().Query().Order(ent.Asc(topic.FieldID)).All(ctx)
}

// listQuery is the Topics filter lets through.
func listQuery(ws *ent.Scoped, filter ListFilter) *ent.TopicQuery {
	q := ws.Topic().Query()
	if filter.Archived {
		q = ws.Topic().QueryArchived()
	}
	return searchQuery(q, filter.Search)
}

func searchQuery(q *ent.TopicQuery, search string) *ent.TopicQuery {
	if search != "" {
		q.Where(topic.NameContainsFold(search))
	}
	return q
}

// Unarchive restores an archived Topic and returns it. Restoring one that is not archived changes
// nothing; one whose name a Topic that is not archived has taken since is ErrRestoreNameTaken,
// naming it. A missing Topic is ErrNotFound.
func (m *Module) Unarchive(ctx context.Context, ws *ent.Scoped, id int64) (*ent.Topic, error) {
	row, err := m.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	if row.ArchivedAt != nil {
		err = constraints.Write(ctx, ws, func() error { return ws.Topic().Unarchive(ctx, id) })
		if errors.Is(err, ErrNameTaken) {
			return nil, ErrRestoreNameTaken.Args(map[string]any{"Name": row.Name})
		}
		if err != nil {
			return nil, db.NotFoundAs(err, ErrNotFound)
		}
	}
	return m.Get(ctx, ws, id)
}

// named is ErrNameTaken naming the name, for an err that is it; any other error as it is.
func named(err error, name string) error {
	if errors.Is(err, ErrNameTaken) {
		return ErrNameTaken.Args(map[string]any{"Name": name})
	}
	return err
}
