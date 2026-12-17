package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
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
		field.Enum("format").Values("popup", "slide-in", "bar", "embedded").Immutable(),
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
		// Provenance survives removal of the Segment once its Condition has been copied.
		field.Int64("segment_id").Optional().Nillable().Annotations(Authored{}, NoKey{Reason: "provenance for a copied Segment Condition"}),
		field.JSON("audience_condition", &conditiontree.Segment{}).Optional(),
	}
}
