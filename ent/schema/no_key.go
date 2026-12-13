package schema

import "entgo.io/ent/schema"

// NoKey marks a plain (non-edge) field that stores the id of another row and has no foreign key,
// and says why. Only the database checks a reference (ADR 0242), by the composite Workspace key of
// an edge, so a column that deliberately outlives the referenced row (a tombstone, a snapshot)
// has no key and no check. Edges and edge fields need no annotation; internal/entgen fails the
// generation for an `_id` column that is neither an edge field nor annotated (rule 8).
type NoKey struct {
	// Reason says why the column has no foreign key. It is required.
	Reason string
}

func (NoKey) Name() string { return "NoKey" }

var _ schema.Annotation = NoKey{}
