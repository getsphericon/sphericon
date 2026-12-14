// Package ownerkeyfield is a schema internal/entgen's tests load: owner keys that name no owner the
// child has.
package ownerkeyfield

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/ent/schema"
)

// Workspace is the tenant root the WorkspaceMixin's edge names.
type Workspace struct{ ent.Schema }

func (Workspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("groups", Group.Type),
		edge.To("parts", Part.Type),
		edge.To("items", Item.Type),
	}
}

type Group struct{ ent.Schema }

func (Group) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "groups"}}
}

func (Group) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parts", Part.Type),
		edge.To("items", Item.Type),
	}
}

// Part names no Group, so no Item can name its owner.
type Part struct{ ent.Schema }

func (Part) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "parts"}}
}

func (Part) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("items", Item.Type),
		edge.To("spare_items", Item.Type),
	}
}

type Item struct{ ent.Schema }

func (Item) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "items"}}
}

func (Item) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("group_id"),
		field.Int64("part_id"),
		field.Int64("spare_part_id"),
		field.Int64("size"),
	}
}

func (Item) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("group", Group.Type).Ref("items").Field("group_id").Required().Unique(),
		// The Part has no edge to a Group.
		edge.From("part", Part.Type).Ref("items").Field("part_id").Required().Unique().
			Annotations(schema.OwnerKey{Field: "group_id"}),
		// The owner field is no edge field.
		edge.From("spare_part", Part.Type).Ref("spare_items").Field("spare_part_id").Required().Unique().
			Annotations(schema.OwnerKey{Field: "size"}),
	}
}
