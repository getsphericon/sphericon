package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// OnsiteForm owns the identity and publication lifecycle of an On-site form (ADR 0085).
type OnsiteForm struct{ ent.Schema }

func (OnsiteForm) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "onsite_forms"},
		Audited{Action: "onsite_form", NameField: NameColumn},
	}
}

func (OnsiteForm) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "onsite_forms"}, ArchiveMixin{},
		RevisionMixin{}, VersionedMixin{Version: OnsiteFormVersion.Type},
	}
}

func (OnsiteForm) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).NotEmpty(),
		field.Enum("format").GoType(onsiteformdef.Format("")).Immutable(),
	}
}

// OnsiteFormVersion is the definition shown to a visitor and retained after replacement.
type OnsiteFormVersion struct{ ent.Schema }

func (OnsiteFormVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "onsite_form_versions"},
		AuthoredThrough{Edge: "onsite_form"},
	}
}

func (OnsiteFormVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "onsite_form_versions"},
		VersionMixin{Owner: "onsite_form", OwnerType: OnsiteForm.Type, Table: "onsite_form_versions"},
	}
}

func (OnsiteFormVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.JSON("content", onsiteformdef.Content{}).Annotations(Authored{}),
		field.JSON("display_rules", onsiteformdef.Rules{}).Annotations(Authored{}),
		field.Time("published_at").Optional().Nillable().Annotations(Attribute("the clock of the publication that made the version available on the customer site")),
		field.Time("completion_deadline").Optional().Nillable(),
		field.Enum("audience").GoType(onsiteformdef.Audience("")).Annotations(Authored{}),
		// The Segment the audience names, a key to it within the Workspace (ADR 0316): a draft naming a missing or
		// foreign Segment is refused at its field. The pin below stays a number, with no key to the version row.
		field.Int64("segment_id").Optional().Nillable().Annotations(Authored{}),
		// The number of the Segment version the form pinned when a version was first published (ADR 0316):
		// the audience reads that version's Condition. Null in a draft, and for a version whose
		// audience names no Segment. It is the system's pin, never authored.
		field.Int64("segment_version").Optional().Nillable().Positive(),
	}
}

func (OnsiteFormVersion) Edges() []ent.Edge {
	return []ent.Edge{
		// A Segment is archived, never deleted (ADR 0100), so the reference always resolves, as history too:
		// only Workspace erasure purges it, after the versions.
		edge.To("segment", Segment.Type).
			Field("segment_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (OnsiteFormVersion) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the key to the Segment: the forms that name one.
		index.Fields("workspace_id", "segment_id"),
	}
}
