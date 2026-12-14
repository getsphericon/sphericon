package entgen

import (
	"entgo.io/ent/entc/gen"

	"github.com/getsphericon/sphericon/ent/schema"
)

// OwnerPair is a pair of references of one entity where one names a child of the other's entity
// (ADR 0250): an Enrollment's version and its Automation, a message's recipient and its Broadcast.
// Declared says the child's edge carries a schema.OwnerKey that names the parent's column.
type OwnerPair struct {
	Entity   string // the entity that holds both references
	Parent   string // the edge to the owner
	Child    string // the edge to the owner's child
	Declared bool
}

// String names the pair as "Entity.parent+child", which a test lists with its reason.
func (p OwnerPair) String() string { return p.Entity + "." + p.Parent + "+" + p.Child }

// OwnerPairs walks the graph for every entity with edges, each with a field of its own, to a parent
// and to one of that parent's children, and says whether the child's edge declares its owner. The
// Workspace is the parent of every entity and has composite keys of its own, so it makes no pair.
func OwnerPairs(g *gen.Graph) []OwnerPair {
	var pairs []OwnerPair
	for _, n := range g.Nodes {
		for _, parent := range n.Edges {
			pf := parent.Field()
			if pf == nil || !parent.Unique || pf.Name == "workspace_id" {
				continue
			}
			for _, child := range n.Edges {
				cf := child.Field()
				if cf == nil || !child.Unique || child == parent || !namesParent(child.Type, parent.Type) {
					continue
				}
				pairs = append(pairs, OwnerPair{
					Entity: n.Name, Parent: parent.Name, Child: child.Name,
					Declared: declares(child, pf.Name),
				})
			}
		}
	}
	return pairs
}

// namesParent reports whether child has an edge with a field to parent: it is one of its children.
func namesParent(child, parent *gen.Type) bool {
	for _, e := range child.Edges {
		if e.Field() != nil && e.Unique && e.Type == parent {
			return true
		}
	}
	return false
}

// declares reports whether the edge carries a schema.OwnerKey naming the owner's field. A value that
// cannot be read is a problem Classify reports, so it declares nothing here.
func declares(e *gen.Edge, owner string) bool {
	key, ok := decode[schema.OwnerKey](&checker{}, e.Name, e.Annotations)
	return ok && key.Field == owner
}
