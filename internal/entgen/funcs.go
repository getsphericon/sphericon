package entgen

import (
	"fmt"
	"slices"
	"text/template"

	"entgo.io/ent/entc/gen"

	"github.com/getsphericon/sphericon/ent/schema"
)

// Funcs are the helpers the templates of ent/template generate from: they read the classification
// of the one graph it was made from and change nothing.
func (s *Schema) Funcs() template.FuncMap {
	return template.FuncMap{
		// entities lists every entity with its table and kind: the manifest of kinds.
		"entities": s.Entities,
		// ownerKeys lists the owner keys the schema declares (schema.OwnerKey).
		"ownerKeys": s.OwnerKeys,
		// scopedNodes lists the Workspace-owned entities.
		"scopedNodes": func() []*gen.Type { return s.nodes(func(k schema.Kind) bool { return k.WorkspaceOwned }) },
		// kindOf is the kind of n.
		"kindOf": s.kind,
		// discardable reports whether n is a Workspace-owned entity with DiscardMixin (ADR 0049,
		// ADR 0100): its scoped wrapper gets Discard and Purge instead of Delete.
		"discardable": func(n *gen.Type) bool { k := s.kind(n); return k.WorkspaceOwned && k.Discardable },
		// archivable reports whether n is a Workspace-owned entity with ArchiveMixin (ADR 0100): its
		// scoped wrapper gets Archive, Unarchive and Purge instead of Delete.
		"archivable": func(n *gen.Type) bool { k := s.kind(n); return k.WorkspaceOwned && k.Archivable },
		// versioned reports whether n is a Versioned definition (ADR 0065): its scoped wrapper gets
		// the store of its lifecycle (<N>VersionedStore) that internal/domain/orchestration/versioneddefinition runs the lifecycle on.
		"versioned": func(n *gen.Type) bool { return s.kind(n).Versioned },
		// unchangedNodes lists the types with a revision whose update that changes nothing writes
		// nothing (ADR 0119): all but the Versioned definitions, whose compare-and-swap names the
		// revision with the rest of their position.
		"unchangedNodes": func() []*gen.Type { return s.nodes(editable) },
		// editable reports whether n is one of unchangedNodes: its scoped update takes the revision it
		// was made on (EditAt).
		"editable": func(n *gen.Type) bool { return editable(s.kind(n)) },
		// removeVerb names the scoped removal of n: Purge for an entity put aside first (Archive,
		// Discard), Delete for the rest.
		"removeVerb": func(n *gen.Type) string {
			if s.kind(n).PutAside() {
				return "Purge"
			}
			return "Delete"
		},
		// versionedNodes lists the Versioned definitions.
		"versionedNodes": func() []*gen.Type { return s.nodes(func(k schema.Kind) bool { return k.Versioned }) },
		// versionOf returns the version entity of a Versioned definition.
		"versionOf": func(n *gen.Type) *gen.Type { return s.entities[n].version },
		// versionOwnerField returns the version's column that names its owner (automation_id).
		"versionOwnerField": func(n *gen.Type) *gen.Field { return s.entities[n].versionOwner },
		// isWorkspaceField reports whether f is the Workspace column of a Workspace-owned entity,
		// which the scoped client sets itself and never exposes a setter for.
		"isWorkspaceField": s.isWorkspaceField,
		// isRevisionField reports whether f is the revision of a type with one (ADR 0119), which only
		// internal/app/entclient's Revision hook moves on an update: a scoped update has no setter of it.
		"isRevisionField": s.isRevisionField,
		// revisionNoiseField reports whether f is written by an update whatever it changes: the
		// revision, which the hook moves, or a moment of TimeMixin (updated_at, which its default sets),
		// or the transaction that wrote the row (written_xid, which the WrittenXID hook sets), so
		// ent.IfChanged does not condition an update on it.
		"revisionNoiseField": func(f *gen.Field) bool {
			return s.isRevisionField(f) || f.Name == schema.WrittenXIDColumn || slices.ContainsFunc(s.graph.Nodes, func(n *gen.Type) bool {
				return slices.Contains(s.entities[n].timestamps, f)
			})
		},
		"replantFields":     s.replantFields,
		"uniqueString":      uniqueString,
		"scopedEdges":       s.scopedEdges,
		"builderEdge":       s.builderEdge,
		"scopedEdgeMutable": scopedEdgeMutable,
		// auditOf returns the Audited annotation of n (ADR 0022), or nil when the entity has not
		// opted into the Audit log.
		"auditOf": func(n *gen.Type) *Audit { return s.entities[n].audit },
		// tenant is the Workspace, the tenant root every Workspace-owned entity belongs to: the scoped
		// client edits its own row of it (scoped_tenant.tmpl).
		"tenant": s.tenant,
		// workspaceColumn is the column of the tenant every Workspace-owned row carries.
		"workspaceColumn": func() string { return schema.WorkspaceColumn },
		// auditedNodes lists the entities the scoped client records in the Audit log: the audited
		// Workspace-owned ones, then the tenant when it is audited.
		"auditedNodes": func() []*gen.Type {
			out := s.nodes(func(k schema.Kind) bool { return k.WorkspaceOwned })
			out = slices.DeleteFunc(out, func(n *gen.Type) bool { return s.entities[n].audit == nil })
			if t := s.tenant(); t != nil && s.entities[t].audit != nil {
				out = append(out, t)
			}
			return out
		},
		// auditVerbs lists the verbs of the actions an audited entity's entries record (Verbs), none
		// for an entity that has not opted into the Audit log.
		"auditVerbs": func(n *gen.Type) []string {
			if s.entities[n].audit == nil {
				return nil
			}
			return Verbs(s.kind(n))
		},
		// verb names a write of n by one of its Verbs, and fails the generation on a verb n has not.
		"verb": func(n *gen.Type, verb string) (string, error) {
			if !slices.Contains(Verbs(s.kind(n)), verb) {
				return "", fmt.Errorf("%s has no verb %q", n.Name, verb)
			}
			return verb, nil
		},
		"auditFields": s.auditFields,
		// authorPath returns how a write of n reaches the object whose authors it records (ADR 0132):
		// the object, its author table and the edges n is authored through; nil when n has no
		// Authored field.
		"authorPath": func(n *gen.Type) *AuthorPath { return s.entities[n].path },
		// authoredNodes lists the entities whose writes record an author, in the graph's order.
		"authoredNodes": func() []*gen.Type {
			return slices.DeleteFunc(slices.Clone(s.graph.Nodes), func(n *gen.Type) bool { return s.entities[n].path == nil })
		},
		// authorObject returns the entity the author table n keeps the authors of, or nil when n is no
		// author table.
		"authorObject": func(n *gen.Type) *gen.Type { return s.entities[n].authorsOf },
		// authorTables lists the author tables, in the graph's order.
		"authorTables": func() []*gen.Type {
			return slices.DeleteFunc(slices.Clone(s.graph.Nodes), func(n *gen.Type) bool { return s.entities[n].authorsOf == nil })
		},
		// authoredFields lists the fields of n whose change records an author (schema.Authored).
		"authoredFields": func(n *gen.Type) []*gen.Field {
			return s.fieldsOf(n, func(a *fieldAnnotations) bool { return a.authored })
		},
		"auditSensitive": func(f *gen.Field) bool { return s.fields[f].sensitive },
		"stateForm":      s.stateForm,
		// discardClears lists the bools of n a Discard gives up (schema.GivenUpOnDiscard), which the
		// generated Discard sets to false.
		"discardClears": func(n *gen.Type) []*gen.Field {
			return s.fieldsOf(n, func(a *fieldAnnotations) bool { return a.givenUp })
		},
		"scopedRefTarget": s.scopedRefTarget,
		"scopedRefEdge":   s.scopedRefEdge,
	}
}

// Verbs are the verbs of the writes of an entity of the kind, which the action of an Audit entry
// names (`<entity>.<verb>`, ADR 0022): create, update and delete, then discard for a discardable
// entity and archive and unarchive for an archivable one (ADR 0100), then publish, revert and
// deactivate for a Versioned definition, whose moves change no column the log shows but are the
// actions its owner sees (ADR 0065). The scoped wrappers, the Versioned definitions' stores and
// the registry of the scoped client name their verbs from here.
func Verbs(k schema.Kind) []string {
	verbs := []string{"create", "update", "delete"}
	if k.Discardable {
		verbs = append(verbs, "discard")
	}
	if k.Archivable {
		verbs = append(verbs, "archive", "unarchive")
	}
	if k.Versioned {
		verbs = append(verbs, "publish", "revert", "deactivate")
	}
	return verbs
}

// kind is the kind of n.
func (s *Schema) kind(n *gen.Type) schema.Kind {
	if e, ok := s.entities[n]; ok {
		return e.kind
	}
	return schema.Kind{}
}

// nodes lists the entities whose kind matches, in the graph's order.
func (s *Schema) nodes(match func(schema.Kind) bool) []*gen.Type {
	var out []*gen.Type
	for _, n := range s.graph.Nodes {
		if match(s.entities[n].kind) {
			out = append(out, n)
		}
	}
	return out
}

// fieldsOf lists the fields of n whose annotations match.
func (s *Schema) fieldsOf(n *gen.Type, match func(*fieldAnnotations) bool) []*gen.Field {
	var out []*gen.Field
	for _, f := range n.Fields {
		if match(s.fields[f]) {
			out = append(out, f)
		}
	}
	return out
}

func (s *Schema) isWorkspaceField(f *gen.Field) bool {
	for _, e := range s.entities {
		if e.workspace == f {
			return true
		}
	}
	return false
}

// tenant is the entity the Workspace column of every Workspace-owned entity references: the type of
// the edge that column belongs to. Nil in a schema that has none.
func (s *Schema) tenant() *gen.Type {
	for _, n := range s.graph.Nodes {
		e := s.entities[n]
		for _, edge := range n.Edges {
			if e.workspace != nil && edge.Field() == e.workspace {
				return edge.Type
			}
		}
	}
	return nil
}

func (s *Schema) isRevisionField(f *gen.Field) bool {
	for _, e := range s.entities {
		if e.revision == f {
			return true
		}
	}
	return false
}

// replantFields lists the fields of n a re-created row copies: all but its Workspace column and
// TimeMixin's moments.
func (s *Schema) replantFields(n *gen.Type) []*gen.Field {
	e := s.entities[n]
	return slices.DeleteFunc(slices.Clone(n.Fields), func(f *gen.Field) bool {
		return f == e.workspace || slices.Contains(e.timestamps, f)
	})
}

// uniqueString reports whether f is a string column of n that two rows may not share: a unique
// field, or the one column of a unique index, partial ones included (Image's key, a verified
// Tracking domain's host), so a re-created row makes its value unique again.
func uniqueString(n *gen.Type, f *gen.Field) bool {
	if f.Type.String() != "string" {
		return false
	}
	return f.Unique || slices.ContainsFunc(n.Indexes, func(i *gen.Index) bool {
		return i.Unique && slices.Equal(i.Columns, []string{f.StorageKey()})
	})
}

// scopedEdges lists the edges of n that point at another Workspace-owned entity and are set on n's
// builders (builderEdge).
func (s *Schema) scopedEdges(n *gen.Type) []*gen.Edge {
	var out []*gen.Edge
	for _, e := range n.EdgesWithID() {
		if s.kind(e.Type).WorkspaceOwned && s.builderEdge(e) {
			out = append(out, e)
		}
	}
	return out
}

// builderEdge reports whether a scoped builder sets the edge: not the Workspace edge, which the
// scoped client sets itself, nor a many-to-many edge through a Workspace-owned edge table, whose rows
// carry workspace_id, which ent's edge setters cannot fill, so they are written as rows of their own.
func (s *Schema) builderEdge(e *gen.Edge) bool {
	f := e.Field()
	return (f == nil || !s.isWorkspaceField(f)) && (e.Through == nil || !s.kind(e.Through).WorkspaceOwned)
}

// editable is the kind whose update that changes nothing writes nothing (ADR 0119): a type with a
// revision, but not a Versioned definition, whose compare-and-swap names the revision with the rest
// of its position.
func editable(k schema.Kind) bool { return k.Revised && !k.Versioned }

// scopedEdgeMutable reports whether the edge can be changed on update.
func scopedEdgeMutable(e *gen.Edge) bool {
	if e.Immutable {
		return false
	}
	f := e.Field()
	return f == nil || !f.Immutable
}

// auditFields lists the fields of an audited entity that appear in a diff: not the Workspace
// column, TimeMixin's moments, the revision, the transaction that wrote the row (written_xid moves
// on every write and carries no change) or a schema.Derived field.
func (s *Schema) auditFields(n *gen.Type) []*gen.Field {
	e := s.entities[n]
	return slices.DeleteFunc(slices.Clone(n.Fields), func(f *gen.Field) bool {
		return f == e.workspace || f == e.revision || slices.Contains(e.timestamps, f) || f.Name == schema.WrittenXIDColumn || s.fields[f].derived
	})
}

// stateForm returns the form schema.State declares for a machine or latch field (ADR 0109), and ""
// for an attribute or an unannotated field.
func (s *Schema) stateForm(f *gen.Field) string {
	st := s.fields[f].state
	if st == nil || st.Form != schema.FormMachine && st.Form != schema.FormLatch {
		return ""
	}
	return string(st.Form)
}

// scopedRefEdge returns the name of the edge an edge field is the column of.
func (s *Schema) scopedRefEdge(f *gen.Field) string {
	e, err := f.Edge()
	if err != nil {
		return ""
	}
	return e.Name
}

// scopedRefTarget returns the Workspace-owned entity an edge field references, or nil.
func (s *Schema) scopedRefTarget(f *gen.Field) *gen.Type {
	if f.IsEdgeField() {
		if e, err := f.Edge(); err == nil && s.kind(e.Type).WorkspaceOwned {
			return e.Type
		}
		return nil
	}
	return nil
}
