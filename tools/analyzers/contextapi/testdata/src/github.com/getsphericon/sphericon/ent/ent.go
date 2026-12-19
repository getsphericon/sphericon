// Package ent is a stand-in of the generated ent package: the entity types and the manifest of the
// entity each type belongs to (EntityOf_<Type>), which is all the analyzer reads.
package ent

type Broadcast struct{ ID int64 }

type BroadcastQuery struct{}

type Tag struct{ ID int64 }

type Workspace struct{ ID int64 }

// Scoped belongs to the Workspace, the tenant root, as the generated one does.
type Scoped struct{}

// Unrelated is a type of no entity.
type Unrelated struct{}

// Contact is an entity the ownership map names an owner of in contacts.
type Contact struct{ ID int64 }

const (
	EntityOf_Broadcast      = "Broadcast"
	EntityOf_BroadcastQuery = "Broadcast"
	EntityOf_Tag            = "Tag"
	EntityOf_Workspace      = "Workspace"
	EntityOf_Scoped         = "Workspace"
	EntityOf_Unrelated      = ""
	EntityOf_Contact        = "Contact"
)
