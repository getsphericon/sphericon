package schema

import (
	"entgo.io/ent/schema"

	"github.com/getsphericon/sphericon/internal/vocabulary/tablecolumn"
)

// The kinds of an entity: each mixin that gives one declares it with a marker of its own name in its
// Annotations(), which ent merges into the schema's. internal/entgen classifies every entity by its
// markers, never by its column names, checks the schema against the rules of each kind and writes
// the manifest of kinds into package ent (ent.Kinds). A singleton has no marker: it is the
// structure of the schema, a unique index on WorkspaceColumn alone.

// The columns and edges the mixins declare. internal/entgen reads those of a kind once its marker
// has said the entity has them, and TimeMixin's moments, which make no kind and have no marker,
// by their names wherever a mixin brings them: a re-created row and an Audit diff leave them out.
const (
	// WorkspaceColumn is WorkspaceMixin's column, the Workspace a row belongs to.
	WorkspaceColumn = tablecolumn.Workspace
	// ArchivedColumn is ArchiveMixin's stamp.
	ArchivedColumn = "archived_at"
	// DiscardedColumn is DiscardMixin's stamp.
	DiscardedColumn = "discarded_at"
	// RevisionColumn is RevisionMixin's revision.
	RevisionColumn = tablecolumn.Revision
	// CreatedColumn and UpdatedColumn are TimeMixin's moments.
	CreatedColumn = "created_at"
	UpdatedColumn = tablecolumn.Updated
	// VersionsEdge is VersionedMixin's edge into the definition's versions.
	VersionsEdge = "versions"
	// ActivityStateColumn is VersionedMixin's machine: whether the definition acts.
	ActivityStateColumn = "activity_state"
	// PublicationStateColumn is VersionMixin's machine: which of its owner's versions a version is.
	PublicationStateColumn = "publication_state"
)

// Kind is what the schema makes of an entity: the kinds its mixins declare with their markers, and
// Singleton, which its structure gives. internal/entgen classifies every entity into one, and the
// manifest of kinds (ent.Kinds) carries it.
type Kind struct {
	// WorkspaceOwned: the entity takes WorkspaceMixin and is reached through the scoped client
	// (ADR 0017).
	WorkspaceOwned bool
	// Archivable: it takes ArchiveMixin (ADR 0100).
	Archivable bool
	// Discardable: it takes DiscardMixin (ADR 0049, ADR 0100).
	Discardable bool
	// Versioned: it takes VersionedMixin, a Versioned definition (ADR 0065).
	Versioned bool
	// Revised: it takes RevisionMixin and has a revision (ADR 0119).
	Revised bool
	// Streamed: it takes WrittenXIDMixin, a table whose changes the Analytics store (ADR 0432) and a
	// Warehouse feed (ADR 0417) follow.
	Streamed bool
	// Singleton: a Workspace-owned entity with a whole unique index on WorkspaceColumn alone, so a
	// Workspace holds at most one of its rows.
	Singleton bool
}

// PutAside reports whether a row of the kind is put aside, archived or discarded, rather than
// deleted (ADR 0100): its scoped wrapper has Purge instead of Delete.
func (k Kind) PutAside() bool { return k.Archivable || k.Discardable }

// WorkspaceOwned is the kind WorkspaceMixin gives: the entity belongs to a Workspace and is reached
// through the scoped client (ADR 0017).
type WorkspaceOwned struct{}

func (WorkspaceOwned) Name() string { return "WorkspaceOwned" }

// Archivable is the kind ArchiveMixin gives (ADR 0100).
type Archivable struct{}

func (Archivable) Name() string { return "Archivable" }

// Discardable is the kind DiscardMixin gives (ADR 0049, ADR 0100).
type Discardable struct{}

func (Discardable) Name() string { return "Discardable" }

// Versioned is the kind VersionedMixin gives: a Versioned definition (ADR 0065).
type Versioned struct{}

func (Versioned) Name() string { return "Versioned" }

// Revised is the kind RevisionMixin gives: the entity has a revision (ADR 0119).
type Revised struct{}

func (Revised) Name() string { return "Revised" }

// Streamed is the kind WrittenXIDMixin gives: a table whose changes the Analytics store (ADR 0432)
// and a Warehouse feed (ADR 0417) follow.
type Streamed struct{}

func (Streamed) Name() string { return "Streamed" }

// FeedRead marks a table a Warehouse feed reads by the write stamp (ADR 0417): its rows, or the log
// of removals. internal/entgen fails the generation when such a table lacks WrittenXIDMixin. A table
// whose rows the feed sends whole each time (the names of Broadcasts) is not one.
type FeedRead struct{}

func (FeedRead) Name() string { return "FeedRead" }

// UniqueOverAll marks a unique index or a unique field of an archivable or discardable entity that
// holds over its archived or discarded rows too, and says why. Without it such an index is partial
// (entsql.IndexWhere("archived_at IS NULL"), or "discarded_at IS NULL"), so a row put aside does not
// hold its value for ever; internal/entgen refuses one that is neither.
type UniqueOverAll struct {
	Reason string
}

func (UniqueOverAll) Name() string { return "UniqueOverAll" }

// NotWorkspaceOwned marks a WorkspaceColumn an entity declares outside WorkspaceMixin, and says why
// it does not make the entity Workspace-owned: a tombstone of the Workspace that outlives its row,
// or a row that may belong to no Workspace. internal/entgen refuses the column without it.
type NotWorkspaceOwned struct {
	Reason string
}

func (NotWorkspaceOwned) Name() string { return "NotWorkspaceOwned" }

// OwnerKey is an annotation of an edge: the edge's row also names, in the column Field of the same
// row, the owner of the child it references, and the database refuses a row whose child belongs to
// another owner (ADR 0250). An Enrollment's version belongs to the Enrollment's Automation:
//
//	edge.From("version", AutomationVersion.Type).Ref("runs").Field("version_id").Required().Unique().
//		Annotations(schema.OwnerKey{Field: "automation_id"})
//
// The migration generator (internal/infra/devdb/tenantkeys.go) writes the foreign key
// (workspace_id, Field, <edge field>) to the child's (workspace_id, <the child's column that names
// the same owner>, id), and the unique key on the child that it needs, beside the Workspace key,
// which stays. The key takes the edge's delete action, so an optional edge keeps ON DELETE SET NULL
// (<edge field>), which clears only its own column. Field is an edge field of the same entity, and
// the child has one edge to the same owner entity; internal/entgen refuses the annotation otherwise.
type OwnerKey struct {
	// Field is the column of the row that names the owner (automation_id).
	Field string
	// OnUpdateCascade makes the key ON UPDATE CASCADE: the child's owner column changes under the
	// row, which follows it (a Contact merge moves a Firing, ADR 0128). The default is NO ACTION.
	OnUpdateCascade bool
}

func (OwnerKey) Name() string { return "OwnerKey" }

// OwnerKeyColumns is an owner key declared on an edge, resolved to storage names (tablecolumn.OwnerKey).
type OwnerKeyColumns = tablecolumn.OwnerKey

var (
	_ schema.Annotation = OwnerKey{}
	_ schema.Annotation = WorkspaceOwned{}
	_ schema.Annotation = Archivable{}
	_ schema.Annotation = Discardable{}
	_ schema.Annotation = Versioned{}
	_ schema.Annotation = Revised{}
	_ schema.Annotation = Streamed{}
	_ schema.Annotation = FeedRead{}
	_ schema.Annotation = UniqueOverAll{}
	_ schema.Annotation = NotWorkspaceOwned{}
)
