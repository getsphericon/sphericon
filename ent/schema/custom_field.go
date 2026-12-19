package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// CustomField is the workspace-scoped, typed, named definition of a Contact
// attribute beyond the core fields (email / phone / subject_id / name). It is the
// one attribute concept — there is no schemaless "trait". An unknown key arriving
// through the API or an import is auto-created here with an inferred type (declared-by-use);
// Identify through the public collect key creates none (ADR 0171). It is a first-class,
// renameable definition from the first sight. Per-contact values live
// in Contact.custom_fields keyed by this field's `key`.
type CustomField struct {
	ent.Schema
}

func (CustomField) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "custom_fields"},
		entsql.WithUpsert(true),
		Audited{Action: "custom_field", NameField: NameColumn},
	}
}

func (CustomField) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "custom_fields"}, RevisionMixin{}}
}

func (CustomField) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// Machine key — how values are addressed in Contact.custom_fields and segment
		// rules. Never changes; the display name is renameable independently.
		field.String("key").
			NotEmpty().
			Immutable(),
		field.String(NameColumn).
			NotEmpty(),
		// Inferred on first sight, changed by a person afterwards. A later value of another
		// shape is stored as it came and never retypes the field; no change of type rewrites
		// a stored value.
		field.Enum("type").
			GoType(customfieldtype.Type("")),
	}
}

func (CustomField) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Custom field list (ADR 0222): the keyset page newest first over (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		index.Fields("workspace_id", "key").Unique().StorageKey("custom_fields_workspace_id_key"),
	}
}
