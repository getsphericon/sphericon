package entgen

import (
	"encoding/json"
	"fmt"
	"slices"

	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/entc/gen"
	entschema "entgo.io/ent/schema"

	"github.com/getsphericon/sphericon/ent/schema"
)

// Entity is one entity of the schema, its table and its kind: a line of the manifest of kinds.
type Entity struct {
	schema.Kind

	Name, Table string
}

// Audit is the decoded schema.Audited annotation of an entity.
type Audit struct {
	Action    string
	NameField *gen.Field
	NamesOnly bool
	NameIsURL bool
	// Always lists field names an update's diff carries even when unchanged.
	Always []string
}

// Schema is the classification of a graph: every entity's kind and its decoded annotations, which
// the templates read through Funcs.
type Schema struct {
	graph    *gen.Graph
	entities map[*gen.Type]*entity
	fields   map[*gen.Field]*fieldAnnotations
	owners   []schema.OwnerKeyColumns
}

// OwnerKeys lists the owner keys the schema declares, in the graph's order: what the migration
// generator writes beside the Workspace keys.
func (s *Schema) OwnerKeys() []schema.OwnerKeyColumns { return s.owners }

// entity is what the classification knows of one node.
type entity struct {
	kind schema.Kind
	// workspace is the Workspace column of a Workspace-owned entity, revision the revision of one
	// with a revision, timestamps the moments of TimeMixin.
	workspace  *gen.Field
	revision   *gen.Field
	timestamps []*gen.Field
	audit      *Audit
	// authors is the author table of an authored object (schema.AuthorsOf names it), and authorsOf
	// the entity an author table keeps the authors of.
	authors, authorsOf *gen.Type
	// through is the edge schema.AuthoredThrough names, and path how a write of an entity with
	// Authored fields reaches the object whose authors it records.
	through *gen.Edge
	path    *AuthorPath
	// version and versionOwner are, for a Versioned definition, its version entity and the
	// version's column that names its owner.
	version      *gen.Type
	versionOwner *gen.Field
}

// fieldAnnotations are the annotations of one field, decoded into their ent/schema types.
type fieldAnnotations struct {
	state     *schema.State
	noKey     *schema.NoKey
	unique    *schema.UniqueOverAll
	notOwned  *schema.NotWorkspaceOwned
	givenUp   bool
	authored  bool
	sensitive bool
	derived   bool
	// workspaceColumn, revisionColumn and timestamp say the field is its entity's workspace,
	// revision or one of its timestamps.
	workspaceColumn, revisionColumn, timestamp bool
}

// Classify classifies every entity of the graph and checks the graph against every rule of the
// generation, returning each problem it finds.
func Classify(g *gen.Graph) (*Schema, []Problem) {
	c := &checker{s: &Schema{
		graph:    g,
		entities: map[*gen.Type]*entity{},
		fields:   map[*gen.Field]*fieldAnnotations{},
	}}
	for _, n := range g.Nodes {
		e := c.classify(n)
		c.s.entities[n] = e
		for _, f := range n.Fields {
			a := c.fieldAnnotations(n, f)
			a.workspaceColumn, a.revisionColumn = f == e.workspace, f == e.revision
			a.timestamp = slices.Contains(e.timestamps, f)
			c.s.fields[f] = a
		}
	}
	for _, n := range g.Nodes {
		c.relate(n)
	}
	c.resolveAuthors()
	for _, n := range g.Nodes {
		c.resolveOwnerKeys(n)
	}
	for _, n := range g.Nodes {
		c.check(n)
	}
	return c.s, c.problems
}

// Entities lists every entity of the schema with its table and kind, in the graph's order.
func (s *Schema) Entities() []Entity {
	out := make([]Entity, 0, len(s.graph.Nodes))
	for _, n := range s.graph.Nodes {
		out = append(out, Entity{Name: n.Name, Table: n.Table(), Kind: s.entities[n].kind})
	}
	return out
}

// checker gathers the problems of a classification.
type checker struct {
	s        *Schema
	problems []Problem
}

func (c *checker) add(p Problem) { c.problems = append(c.problems, p) }

// classify reads the kind of n from its markers and its structure.
func (c *checker) classify(n *gen.Type) *entity {
	e := &entity{}
	e.kind.WorkspaceOwned = marked(n, schema.WorkspaceOwned{})
	e.kind.Archivable = marked(n, schema.Archivable{})
	e.kind.Discardable = marked(n, schema.Discardable{})
	e.kind.Versioned = marked(n, schema.Versioned{})
	e.kind.Revised = marked(n, schema.Revised{})
	e.kind.Streamed = marked(n, schema.Streamed{})
	for _, f := range n.Fields {
		mixedIn := f.Position != nil && f.Position.MixedIn
		switch {
		case e.kind.WorkspaceOwned && mixedIn && f.Name == schema.WorkspaceColumn:
			e.workspace = f
		case e.kind.Revised && mixedIn && f.Name == schema.RevisionColumn:
			e.revision = f
		case mixedIn && (f.Name == schema.CreatedColumn || f.Name == schema.UpdatedColumn):
			e.timestamps = append(e.timestamps, f)
		}
	}
	e.kind.Singleton = e.workspace != nil && slices.ContainsFunc(n.Indexes, func(idx *gen.Index) bool {
		return idx.Unique && slices.Equal(idx.Columns, []string{e.workspace.StorageKey()}) && !c.partial(n, idx)
	})
	return e
}

// marked reports whether n carries the marker.
func marked(n *gen.Type, marker entschema.Annotation) bool {
	_, ok := n.Annotations[marker.Name()]
	return ok
}

// partial reports whether the index has a WHERE clause.
func (c *checker) partial(n *gen.Type, idx *gen.Index) bool {
	where, ok := decode[entsql.IndexAnnotation](c, n.Name, idx.Annotations)
	return ok && where.Where != ""
}

// fieldAnnotations decodes the annotations of the field f of n.
func (c *checker) fieldAnnotations(n *gen.Type, f *gen.Field) *fieldAnnotations {
	a := &fieldAnnotations{}
	where := n.Name + "." + f.Name
	if v, ok := decode[schema.State](c, where, f.Annotations); ok {
		a.state = &v
	}
	if v, ok := decode[schema.NoKey](c, where, f.Annotations); ok {
		a.noKey = &v
	}
	if v, ok := decode[schema.UniqueOverAll](c, where, f.Annotations); ok {
		a.unique = &v
	}
	if v, ok := decode[schema.NotWorkspaceOwned](c, where, f.Annotations); ok {
		a.notOwned = &v
	}
	_, a.givenUp = f.Annotations[schema.GivenUpOnDiscard{}.Name()]
	_, a.authored = f.Annotations[schema.Authored{}.Name()]
	a.sensitive = f.Sensitive() || f.Annotations[schema.Sensitive{}.Name()] != nil
	_, a.derived = f.Annotations[schema.Derived{}.Name()]
	return a
}

// decode reads the annotation of type T from anns, as ent decoded it from the schema; a value it
// cannot read is a problem of where.
func decode[T entschema.Annotation](c *checker, where string, anns gen.Annotations) (T, bool) {
	var v T
	raw, ok := anns[v.Name()]
	if !ok {
		return v, false
	}
	b, err := json.Marshal(raw)
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	if err != nil {
		c.add(Problem{Entity: where, Rule: RuleAnnotation, Message: fmt.Sprintf("annotation %s cannot be read: %v", v.Name(), err)})
		return v, false
	}
	return v, true
}

// relate resolves what n's annotations name in the rest of the graph: its audit, its references and
// the versions of a Versioned definition.
func (c *checker) relate(n *gen.Type) {
	e := c.s.entities[n]
	if a, ok := decode[schema.Audited](c, n.Name, n.Annotations); ok {
		e.audit = c.audit(n, a)
	}
	if of, ok := decode[schema.AuthorsOf](c, n.Name, n.Annotations); ok {
		c.relateAuthors(n, of)
	}
	if through, ok := decode[schema.AuthoredThrough](c, n.Name, n.Annotations); ok {
		e.through = c.authoredThrough(n, through)
	}
	if !e.kind.Versioned {
		return
	}
	for _, edge := range n.Edges {
		if edge.Name != schema.VersionsEdge {
			continue
		}
		e.version = edge.Type
		if edge.Ref != nil {
			e.versionOwner = edge.Ref.Field()
		}
	}
	if e.version == nil {
		c.add(Problem{Entity: n.Name, Rule: RuleVersionedEdge,
			Message: "a Versioned definition needs the versions edge of VersionedMixin: take the mixin rather than its marker"})
	}
	if e.versionOwner == nil {
		c.add(Problem{Entity: n.Name, Rule: RuleVersionedOwner,
			Message: "a Versioned definition needs the versions edge of VersionedMixin, and its version the owner edge of VersionMixin"})
		return
	}
	if !c.publication(e.version, e.versionOwner) {
		c.add(Problem{Entity: e.version.Name, Rule: RuleVersionedPublication, Message: fmt.Sprintf(
			"the version of a Versioned definition needs VersionMixin's machine %s (draft, live, superseded) and its "+
				"unique indexes on (%s, %s) WHERE %s = 'live' and = 'draft': the database keeps one live and one draft per owner",
			schema.PublicationStateColumn, schema.WorkspaceColumn, e.versionOwner.Name, schema.PublicationStateColumn)})
	}
}

// publication reports whether the version v has VersionMixin's publication state: the machine
// enum draft, live, superseded, and one partial unique index per owner for live and for draft.
func (c *checker) publication(v *gen.Type, owner *gen.Field) bool {
	f := fieldNamed(v, schema.PublicationStateColumn)
	// contractcopy-ignore-next-line -- the publication machine includes superseded, which Path preview cannot select.
	if f == nil || !f.IsEnum() || !slices.Equal(f.EnumValues(), []string{"draft", "live", "superseded"}) {
		return false
	}
	if a := c.s.fields[f]; a == nil || a.state == nil || a.state.Form != schema.FormMachine {
		return false
	}
	columns := []string{schema.WorkspaceColumn, owner.StorageKey()}
	one := func(state string) bool {
		want := fmt.Sprintf("%s = '%s'", schema.PublicationStateColumn, state)
		return slices.ContainsFunc(v.Indexes, func(idx *gen.Index) bool {
			where, ok := decode[entsql.IndexAnnotation](c, v.Name, idx.Annotations)
			return idx.Unique && slices.Equal(idx.Columns, columns) && ok && where.Where == want
		})
	}
	return one("live") && one("draft")
}

// relateAuthors makes the author table n the authors of the entity its marker names, a problem when
// that is no Workspace-owned entity or already has an author table. Whether anything records in it
// is resolveAuthors'.
func (c *checker) relateAuthors(n *gen.Type, of schema.AuthorsOf) {
	for _, t := range c.s.graph.Nodes {
		if t.Name != of.Entity {
			continue
		}
		owner := c.s.entities[t]
		switch {
		case !owner.kind.WorkspaceOwned:
			c.authorsProblem(n, of.Entity, "is not Workspace-owned")
		case owner.authors != nil:
			c.authorsProblem(n, of.Entity, "has an author table already: "+owner.authors.Name)
		default:
			owner.authors = n
			c.s.entities[n].authorsOf = t
		}
		return
	}
	c.authorsProblem(n, of.Entity, "is no entity of the schema")
}

func (c *checker) authorsProblem(n *gen.Type, object, why string) {
	c.add(Problem{Entity: n.Name, Rule: RuleAuthorsWithoutAuthored, Message: fmt.Sprintf(
		"an author table keeps the authors of a Workspace-owned entity with schema.Authored fields: %q %s", object, why)})
}

// authoredThrough resolves the edge schema.AuthoredThrough names on n: a unique, required edge
// with a field, so that every row names the entity it is authored through.
func (c *checker) authoredThrough(n *gen.Type, through schema.AuthoredThrough) *gen.Edge {
	for _, edge := range n.Edges {
		if edge.Name != through.Edge {
			continue
		}
		if !edge.Unique || edge.Optional || edge.Field() == nil {
			c.add(Problem{Entity: n.Name, Rule: RuleAuthoredThrough, Message: fmt.Sprintf(
				"schema.AuthoredThrough names the edge %q, which is not a required unique edge with a field: "+
					"a row without the entity it is authored through has nowhere to record its author", through.Edge)})
			return nil
		}
		return edge
	}
	c.add(Problem{Entity: n.Name, Rule: RuleAuthoredThrough, Message: fmt.Sprintf(
		"schema.AuthoredThrough names the edge %q, which %s does not have", through.Edge, n.Name)})
	return nil
}

// AuthorPath is how a write of an entity with Authored fields reaches the object whose authors it
// records (ADR 0132): the object, its author table, and the edges it is authored through, the
// entity's own first; no edges when the entity is the object itself.
type AuthorPath struct {
	Object, Table *gen.Type
	Hops          []AuthorHop
}

// AuthorHop is one edge of an AuthorPath: From's Field names a row of To.
type AuthorHop struct {
	From  *gen.Type
	Field *gen.Field
	To    *gen.Type
}

// resolveAuthors gives every entity with Authored fields its AuthorPath, after relate has linked
// every author table to its object and read every schema.AuthoredThrough, and finds an author
// table nothing records in.
func (c *checker) resolveAuthors() {
	recorded := map[*gen.Type]bool{}
	for _, n := range c.s.graph.Nodes {
		if len(c.s.fieldsOf(n, func(a *fieldAnnotations) bool { return a.authored })) == 0 {
			continue
		}
		if p := c.authorPath(n, map[*gen.Type]bool{}); p != nil {
			c.s.entities[n].path = p
			recorded[p.Object] = true
		}
	}
	for _, n := range c.s.graph.Nodes {
		if object := c.s.entities[n].authorsOf; object != nil && !recorded[object] {
			c.authorsProblem(n, object.Name, "has no schema.Authored field, nor an entity authored through it: annotate its content fields or drop the table")
		}
	}
}

// authorPath is the path from n to the object it records its authors on, nil when its edges reach
// no author table (or come back to n).
func (c *checker) authorPath(n *gen.Type, seen map[*gen.Type]bool) *AuthorPath {
	e := c.s.entities[n]
	if e.authors != nil {
		return &AuthorPath{Object: n, Table: e.authors}
	}
	if e.through == nil || seen[n] {
		return nil
	}
	seen[n] = true
	next := c.authorPath(e.through.Type, seen)
	if next == nil {
		return nil
	}
	hop := AuthorHop{From: n, Field: e.through.Field(), To: e.through.Type}
	return &AuthorPath{Object: next.Object, Table: next.Table, Hops: append([]AuthorHop{hop}, next.Hops...)}
}

// audit resolves the Audited annotation a of n, a problem for each name it gets wrong.
func (c *checker) audit(n *gen.Type, a schema.Audited) *Audit {
	out := &Audit{Action: a.Action, NamesOnly: a.NamesOnly, NameIsURL: a.NameIsURL}
	if a.Action == "" {
		c.add(Problem{Entity: n.Name, Rule: RuleAuditAction, Message: "schema.Audited needs an Action"})
	}
	for _, name := range a.Always {
		if fieldNamed(n, name) == nil {
			c.add(Problem{Entity: n.Name, Rule: RuleAuditAlways, Message: fmt.Sprintf("schema.Audited.Always names an unknown field %q", name)})
			continue
		}
		out.Always = append(out.Always, name)
	}
	if a.NameField != "" {
		out.NameField = fieldNamed(n, a.NameField)
		if out.NameField == nil {
			c.add(Problem{Entity: n.Name, Rule: RuleAuditNameField, Message: fmt.Sprintf("schema.Audited names an unknown field %q", a.NameField)})
		}
	}
	return out
}

// mixedInField is the field of n named name that a mixin declares, or nil.
func mixedInField(n *gen.Type, name string) *gen.Field {
	f := fieldNamed(n, name)
	if f == nil || f.Position == nil || !f.Position.MixedIn {
		return nil
	}
	return f
}

func fieldNamed(n *gen.Type, name string) *gen.Field {
	for _, f := range n.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// resolveOwnerKeys reads the schema.OwnerKey of every edge of n that holds a foreign key, and finds
// the owner column of the row and the child's.
func (c *checker) resolveOwnerKeys(n *gen.Type) {
	for _, edge := range n.Edges {
		where := n.Name + "." + edge.Name
		key, ok := decode[schema.OwnerKey](c, where, edge.Annotations)
		if !ok {
			continue
		}
		problem := func(format string, args ...any) {
			c.add(Problem{Entity: n.Name, Field: edge.Name, Rule: RuleOwnerKeyField, Message: fmt.Sprintf(format, args...)})
		}
		fk := edge.Field()
		if fk == nil || !edge.Unique {
			problem("schema.OwnerKey is on a unique edge with a field of its entity, the column the key is on")
			continue
		}
		if !c.s.kind(n).WorkspaceOwned || !c.s.kind(edge.Type).WorkspaceOwned {
			problem("schema.OwnerKey is on an edge between Workspace-owned entities, whose keys are composite (ADR 0017)")
			continue
		}
		var owner *gen.Edge
		for _, other := range n.Edges {
			if f := other.Field(); f != nil && f.Name == key.Field && other != edge {
				owner = other
			}
		}
		if owner == nil {
			problem("schema.OwnerKey names %q, which is no edge field of %s: name the column of the row that holds the owner's id", key.Field, n.Name)
			continue
		}
		var childOwners []*gen.Field
		for _, other := range edge.Type.Edges {
			if f := other.Field(); f != nil && other.Type == owner.Type {
				childOwners = append(childOwners, f)
			}
		}
		if len(childOwners) != 1 {
			problem("schema.OwnerKey needs %s to have exactly one edge field that names a %s, the owner %q refers to (it has %d)",
				edge.Type.Name, owner.Type.Name, key.Field, len(childOwners))
			continue
		}
		c.s.owners = append(c.s.owners, schema.OwnerKeyColumns{
			Table: n.Table(), Field: fk.StorageKey(), Owner: owner.Field().StorageKey(), Child: edge.Type.Table(), ChildOwner: childOwners[0].StorageKey(), OnUpdateCascade: key.OnUpdateCascade,
		})
	}
}
