package schema

import (
	"reflect"
	"regexp"
	"strings"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"github.com/getsphericon/sphericon/internal/kernel/authorkind"
)

// Authored marks a content field of an entity (ADR 0132, GLOSSARY: Author): a write that changes it
// records who wrote it in the entity's author table, in the write's transaction, as the scoped
// client records an Audit entry. A lifecycle field (a status, a schedule time, an archive stamp, a
// copy a move takes) is not authored. internal/entgen refuses an entity with Authored fields and no
// author table (AuthorMixin), and an author table whose object has none.
type Authored struct{}

func (Authored) Name() string { return "Authored" }

var _ schema.Annotation = Authored{}

// AuthoredThrough marks an entity whose Authored fields are part of another entity, the one its
// edge names (a required unique edge with a field): a write that changes them records its author in
// that entity's author table, or in the one it is authored through in turn. A version of a Versioned
// definition is authored through its owner (an Automation's draft records its authors on the
// Automation), and a child row of a version through the version.
type AuthoredThrough struct {
	Edge string
}

func (AuthoredThrough) Name() string { return "AuthoredThrough" }

var _ schema.Annotation = AuthoredThrough{}

// AuthorsOf is the marker of an author table: the entity whose authors it keeps.
type AuthorsOf struct {
	Entity string
}

func (AuthorsOf) Name() string { return "AuthorsOf" }

var _ schema.Annotation = AuthorsOf{}

// The columns of an author table besides its object's (AuthorMixin), which the scoped client's
// recording and the read of the authors name.
const (
	AuthorKindColumn       = "kind"
	AuthorUserColumn       = "user_id"
	AuthorUserNameColumn   = "user_name"
	AuthorTokenColumn      = "token_id"
	AuthorTokenNameColumn  = "token_name"
	AuthorApprovedAtColumn = "approved_at"
)

// AuthorMixin makes an entity the author table of another (ADR 0132): one row per distinct author
// of the object since its last approval (a Broadcast's Schedule or Send, an Automation's or a
// Rule's Publish), with the first and the
// last write (TimeMixin's created_at and updated_at) and approved_at, the Latch the approval stamps.
// A User and a token are referenced while they exist and set null when they go; their names, and a
// Connection's client's self-declared name and host, are snapshots taken at the write, so a review
// still names an author whose User was deleted or whose token was revoked. The entity takes
// TimeMixin and WorkspaceMixin beside it, and its table's checks are AuthorTable's.
type AuthorMixin struct {
	mixin.Schema

	// Of is the authored entity's type (Broadcast.Type): its rows cascade with the object's.
	Of any
}

// object is the authored entity's name (Broadcast), read from Of as ent reads an edge's type.
func (m AuthorMixin) object() string {
	return reflect.TypeOf(m.Of).In(0).Name()
}

// AuthorObjectColumn is the column of an author table that names its object: broadcast_id.
func AuthorObjectColumn(object string) string { return snake(object) + "_id" }

// AuthorsUnapprovedIndex names the unique index of an author table's unapproved rows, one per
// distinct author, which counts its NULLs as one value (nullsNotDistinct).
func AuthorsUnapprovedIndex(object string) string { return snake(object) + "_authors_unapproved" }

// AuthorsUnapprovedFault is why no client can break that index, as each author table's owner
// declares it a fault (ADR 0106): the scoped client records an author with ON CONFLICT on it.
const AuthorsUnapprovedFault = "the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"

// AuthorsUnapprovedWhere is the predicate of that index: an unapproved row whose User and token,
// each that it names, still exist. A row whose User was deleted or whose token went keeps its
// snapshot names and leaves the index, so two authors whose references were set null never collide
// on it; no write upserts such a row again, since its User or token can no longer write.
const AuthorsUnapprovedWhere = "approved_at IS NULL" +
	" AND (user_id IS NOT NULL OR user_name IS NULL)" +
	" AND (token_id IS NOT NULL OR token_name IS NULL)"

func (m AuthorMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Int64(AuthorObjectColumn(m.object())).
			Immutable(),
		field.Enum(AuthorKindColumn).
			GoType(authorkind.Kind("")).
			Immutable(),
		field.Int64(AuthorUserColumn).
			Optional().
			Nillable(),
		// The User's name at the last write: set whenever the author has a User.
		field.String(AuthorUserNameColumn).
			Optional().
			Nillable(),
		field.Int64(AuthorTokenColumn).
			Optional().
			Nillable(),
		// The token's name at the last write: set whenever the author has a token.
		field.String(AuthorTokenNameColumn).
			Optional().
			Nillable(),
		// A Connection's client as it declared itself at the last write: its name, and the host of
		// its client id when that id is the URL of a Client ID Metadata Document.
		field.String("client_name").
			Optional().
			Nillable(),
		field.String("client_host").
			Optional().
			Nillable(),
		// When a person approved the object with this author's changes in it (a Broadcast's Schedule
		// or Send, an Automation's or a Rule's Publish): an approved row is history, and the next write by the same author starts a row
		// of its own.
		field.Time(AuthorApprovedAtColumn).
			Annotations(Latch()).
			Optional().
			Nillable(),
	}
}

func (m AuthorMixin) Edges() []ent.Edge {
	object := m.object()
	return []ent.Edge{
		edge.To(snake(object), m.Of).
			Field(AuthorObjectColumn(object)).
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("user", User.Type).
			Field(AuthorUserColumn).
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("token", ApiToken.Type).
			Field(AuthorTokenColumn).
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (m AuthorMixin) Indexes() []ent.Index {
	object := AuthorObjectColumn(m.object())
	return []ent.Index{
		// One unapproved row per distinct author (the object, the kind, the User and the token, a
		// null one value): the scoped client's recording upserts on it.
		index.Fields(WorkspaceColumn, object, AuthorKindColumn, AuthorUserColumn, AuthorTokenColumn).
			Unique().
			Annotations(entsql.IndexWhere(AuthorsUnapprovedWhere)).
			StorageKey(AuthorsUnapprovedIndex(m.object())),
		index.Fields(WorkspaceColumn, object),
		// The objects by the kinds of their authors (ADR 0139's list filter).
		index.Fields(WorkspaceColumn, AuthorKindColumn, object),
		index.Fields(WorkspaceColumn, AuthorTokenColumn),
		index.Fields(AuthorUserColumn),
	}
}

// Annotations declare the marker of an author table: the object whose authors it keeps.
func (m AuthorMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{AuthorsOf{Entity: m.object()}}
}

// AuthorTable is the checks of an author table: its kind's enum, and the names each kind carries,
// keyed on the snapshots and never on the references, which a deletion sets null.
func AuthorTable(table string) entsql.Annotation {
	a := TableWithEnumChecks(table, []ent.Field{field.Enum(AuthorKindColumn).GoType(authorkind.Kind(""))})
	a.Checks[table+"_names_check"] = variantCheck(AuthorKindColumn, authorNames)
	return a
}

// authorNames is what each kind of author names (ADR 0132): a User; a token, with its User for a
// Personal token; a Connection with its User, its token and its client.
var authorNames = []variant{
	{value: string(authorkind.User), required: []string{AuthorUserNameColumn}},
	{value: string(authorkind.APIToken), required: []string{AuthorTokenNameColumn}, optional: []string{AuthorUserNameColumn}},
	{value: string(authorkind.Connection), required: []string{AuthorUserNameColumn, AuthorTokenNameColumn, "client_name"}, optional: []string{"client_host"}},
}

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// snake is the snake_case of an entity's name, as ent names its table and columns.
func snake(name string) string {
	return strings.ToLower(camelBoundary.ReplaceAllString(name, "${1}_${2}"))
}
