package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// IntegrationKeyRotation is a replacement of an Integration's hook key (ADR 0344), modelled as the
// Event source's Key rotation is: it holds the key the rotation replaced, when the rotation started
// and when that previous key stops reading callbacks (a 24 hour overlap). The Integration's own
// ingest_key is always the current key. A rotation refused while another one's overlap runs.
type IntegrationKeyRotation struct {
	ent.Schema
}

func (IntegrationKeyRotation) Annotations() []schema.Annotation {
	return []schema.Annotation{Audited{Action: "integration_key_rotation"}}
}

func (IntegrationKeyRotation) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "integration_key_rotations"}}
}

func (IntegrationKeyRotation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("integration_id").Immutable(),
		// The hook key this rotation replaced. Like ingest_key it is an address, so one is never served
		// for another Integration.
		field.String("previous_ingest_key").
			NotEmpty().
			Unique().
			Immutable().
			Sensitive().
			Annotations(Sensitive{}),
		// When the rotation started: the new key took over then.
		field.Time("started_at").
			Immutable().
			Annotations(Attribute(reasonHistory)),
		// When the previous hook URL stops reading callbacks; a read compares it with the clock.
		field.Time("previous_key_expires_at").
			Immutable().
			Annotations(Attribute(reasonExpiry)),
	}
}

func (IntegrationKeyRotation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).Ref("key_rotations").Field("integration_id").
			Unique().Required().Immutable().Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (IntegrationKeyRotation) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "integration_id")}
}
