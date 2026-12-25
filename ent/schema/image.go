package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/imagetype"
)

// Image is a picture of a Workspace's image library (ADR 0078): the record of a file a Member
// uploaded, which the storage the operator configures holds under its key, and the public address
// it is served at. The bytes are never in the database. Only internal/domain/content/images writes
// it.
type Image struct {
	ent.Schema
}

func (Image) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "images"}}
}

func (Image) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "images"}}
}

func (Image) Fields() []ent.Field {
	return []ent.Field{
		// The Membership of the Member who uploaded the file. Null when an API token uploaded it, and
		// once the Member left the Workspace (SET NULL): the picture stays, it may be in mail already
		// sent.
		field.Int64("membership_id").
			Optional().
			Nillable(),
		// The file's type, read from its bytes at upload, never from its name or the request.
		field.Enum("type").
			GoType(imagetype.Type("")).
			Immutable(),
		// The file's size in bytes.
		field.Int64("size").
			Immutable(),
		// The object key the storage holds the file under: random, with the type's extension and
		// nothing else. A key is part of mail already sent, so it never changes.
		field.String("key").
			Immutable(),
		// The public address the picture is served at, chosen once at upload and never recomputed:
		// a later change of where pictures are served changes only new uploads' addresses.
		field.String("url").
			Immutable(),
	}
}

func (Image) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("membership", Membership.Type).
			Ref("images").
			Field("membership_id").
			Unique(),
	}
}

func (Image) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "membership_id"),
		// The library newest first.
		index.Fields("workspace_id", "created_at"),
		// A key names one file across the Instance's storage.
		index.Fields("key").Unique(),
	}
}
