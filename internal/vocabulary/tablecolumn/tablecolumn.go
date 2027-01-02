// Package tablecolumn names the columns every table of a kind shares and the owner key of an edge,
// which ent/schema declares through its mixins and which the migration generator and the revision
// hook read by name (ADR 0250). They live here so that those readers, which are not ent, never
// import ent/schema (ADR 0102).
package tablecolumn

const (
	// Workspace is WorkspaceMixin's column, the Workspace a row belongs to.
	Workspace = "workspace_id"
	// Revision is RevisionMixin's revision.
	Revision = "revision"
	// Updated is TimeMixin's moment of the last change.
	Updated = "updated_at"
	// WrittenXID is WrittenXIDMixin's column, the transaction that wrote the row last, by which the
	// Analytics store (ADR 0432) and a Warehouse feed (ADR 0417) find what changed.
	WrittenXID = "written_xid"
)

// OwnerKey is an owner key declared on an edge, resolved to storage names: the foreign key of
// Table on Field to its child (the table Child) also names the owner, in the column Owner of the
// same row, and the child names its owner in its column ChildOwner. internal/entgen resolves them
// from the annotations and the manifest ent.OwnerKeys lists them for the migration generator
// (ADR 0250).
type OwnerKey struct {
	Table, Field, Owner, Child, ChildOwner string
	// OnUpdateCascade is the annotation's OwnerKey.OnUpdateCascade.
	OnUpdateCascade bool
}
