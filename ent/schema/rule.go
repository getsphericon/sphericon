package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Rule is a stateless reaction to an Event (ADR 0054): when any of its Trigger events is
// recorded for a Contact and its Condition holds, its Actions run at once. The definition
// (Trigger events, Condition, Actions) lives in its Rule versions (ADR 0065): one is live, what
// the Rule does, and one may be the draft, the unpublished one above live. The name and the
// activity state stay on the Rule. A Rule has Firings, which are history: Delete discards a
// Rule with Firings and purges one with none (ADR 0049, ADR 0098).
type Rule struct {
	ent.Schema
}

func (Rule) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "rules"},
		Audited{Action: "rule", NameField: NameColumn},
	}
}

func (Rule) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "rules"}, DiscardMixin{},
		// The activity state and activated_at (an active Rule reacts only to Events recorded at or
		// after it).
		VersionedMixin{Version: RuleVersion.Type}, RevisionMixin{},
	}
}

func (Rule) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			NotEmpty(),
	}
}

func (Rule) Edges() []ent.Edge {
	return []ent.Edge{
		// A Firing dies with its Rule's row (the key cascades, for the Workspace's erasure).
		// Rules.Delete purges only a Rule with no Firings, so in use the cascade removes
		// nothing: a Rule with Firings is discarded and it and its Firings stay readable.
		edge.To("firings", RuleFiring.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// RuleVersion is one copy of a Rule's definition (ADR 0065, GLOSSARY: Rule version): its Trigger
// events (rule_version_triggers), its Condition and its Actions. The live version is never
// rewritten; the draft is rewritten in place until it is published. A Firing references the
// version that fired. Not audited itself: the Rule's own entries say a draft was made, published
// or reverted.
type RuleVersion struct {
	ent.Schema
}

func (RuleVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "rule_versions"},
		// Its definition is the Rule's content (ADR 0132): an edit of the draft records its author on
		// the Rule.
		AuthoredThrough{Edge: "rule"},
	}
}

func (RuleVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "rule_versions"},
		VersionMixin{Owner: "rule", OwnerType: Rule.Type, Table: "rule_versions"},
	}
}

func (RuleVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The Rule's Condition (conditiontree.Rule, internal/domain/contacts/condition), jsonb (ADR
		// 0169); the empty group, with no tests, matches every Contact.
		field.JSON("condition", conditiontree.Rule{}).
			Default(conditiontree.Rule{Group: conditiontree.Empty()}).
			Annotations(entsql.Default(emptyConditionSQL), Authored{}),
		// The Actions (ruleaction.Action), a jsonb array run in order (ADR 0169):
		// [{"type":"apply_tag","tag":"clicked"}]. Sensitive: an http Action holds a sealed URL and
		// signing secret.
		field.JSON("actions", []ruleaction.Action{}).
			Default([]ruleaction.Action{}).
			Annotations(Sensitive{}, entsql.Default("[]"), Authored{}),
	}
}

func (RuleVersion) Edges() []ent.Edge {
	return []ent.Edge{
		// The Trigger events die with their version.
		edge.To("triggers", RuleVersionTrigger.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The Firings of the version. Only a draft is ever deleted alone (Revert), and no Firing
		// stands on a draft, so the key never has to act.
		edge.To("firings", RuleFiring.Type).
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// RuleVersionTrigger is one Trigger event of a Rule version: the Event action that makes it fire.
type RuleVersionTrigger struct {
	ent.Schema
}

func (RuleVersionTrigger) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "rule_version_triggers"},
		// A draft's Trigger events are written as rows of their own: a change to them alone is an
		// author's write of the Rule, through its version (ADR 0132).
		AuthoredThrough{Edge: "version"},
	}
}

func (RuleVersionTrigger) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "rule_version_triggers"}}
}

func (RuleVersionTrigger) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("version_id"),
		// The Event.action that triggers the version (e.g. "message.clicked", a custom event).
		field.String("action").
			NotEmpty().
			Annotations(Authored{}),
		field.JSON("channels", []channels.Channel{}).
			Optional().
			Annotations(Authored{}),
		field.JSON("channel_snapshot", []channels.Channel{}).Optional(),
		field.JSON("filter", &conditiontree.EventFilter{}).
			Optional().
			Annotations(Authored{}),
	}
}

func (RuleVersionTrigger) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("version", RuleVersion.Type).
			Ref("triggers").
			Field("version_id").
			Required().
			Unique(),
	}
}

func (RuleVersionTrigger) Indexes() []ent.Index {
	return []ent.Index{
		// The lookup of an Event: the versions of a Workspace that react to an action.
		index.Fields("workspace_id", "action"),
		// A version names an action once; the leading workspace_id and version_id also serve the
		// composite foreign key.
		index.Fields("workspace_id", "version_id", "action").
			Unique(),
	}
}

// RuleFiring is one execution of a Rule for one Event (ADR 0054): written when the Rule's
// Condition held, unique per Rule and Event so a redelivered Event does nothing twice. It
// records the result of every Action. It belongs to the Contact and goes with it on Erasure.
type RuleFiring struct {
	ent.Schema
}

func (RuleFiring) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "rule_firings"},
		entsql.WithUpsert(true),
	}
}

func (RuleFiring) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "rule_firings"}}
}

func (RuleFiring) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The Rule, a copy of the version's Rule: the unique index of one Firing per Rule and Event
		// needs it as a column. Written once when the Rule fires, and a version never changes its
		// Rule, so the copy cannot drift.
		field.Int64("rule_id").Immutable(),
		// The firing dies with its Contact (ON DELETE CASCADE; Erasure deletes it).
		field.Int64("contact_id"),
		// The Event that fired the Rule: its action, and its source id (the DedupKey, else the
		// envelope id: what persist stores as the Event's source_id).
		field.String("action").
			NotEmpty(),
		field.String("source_id").
			NotEmpty(),
		// The Rule version that fired: its Actions are what this Firing runs and what its results
		// index into. A version that has fired is never rewritten (ADR 0065). Written once when the
		// Rule fires.
		field.Int64("version_id").Immutable(),
		// The Event's properties as JSON, for the Actions to template (an http Action's body sees
		// them as `event.properties`). Personal data: it goes with the Contact on Erasure. Absent
		// when the Event had none or more than events.PropertiesBound, which the Rule's Condition
		// then saw as none too.
		field.JSON("properties", map[string]any{}).
			Optional(),
		// One result per Action run so far, in the Rule's order. The Actions job appends as it goes.
		field.JSON("results", []ruleaction.Result{}).
			Default([]ruleaction.Result{}),
		// When the last Action finished. A moment, not a flag: it is set once by the Actions job.
		field.Time("completed_at").
			Annotations(Attribute(reasonHistory)).
			Optional().
			Nillable(),
	}
}

func (RuleFiring) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("rule", Rule.Type).
			Ref("firings").
			Field("rule_id").
			Required().
			Unique().
			Immutable(),
		edge.To("contact", Contact.Type).Field("contact_id").Required().Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("version", RuleVersion.Type).
			Ref("firings").
			Field("version_id").
			Required().
			Unique().
			Immutable().
			// The version belongs to the Firing's Rule (ADR 0250).
			Annotations(OwnerKey{Field: "rule_id"}),
	}
}

func (RuleFiring) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Rule Firing list (ADR 0222): the keyset page newest first over (created_at, id) inside one Rule, which costs the same on every page.
		index.Fields("workspace_id", "rule_id", "created_at", "id"),
		// At most one Firing per Rule and Event; the leading workspace_id and rule_id also serve the
		// composite foreign key.
		index.Fields("workspace_id", "rule_id", "source_id").
			Unique(),
		// The contact foreign key's index is the unique key the Enrollment's Firing key needs
		// (workspace_id, contact_id, id), which the generator writes beside the Workspace key (ADR 0250).
		// The version foreign key's index.
		index.Fields("workspace_id", "version_id"),
		// The version's owner key's index (ADR 0250): deleting a version finds its Firings by it.
		index.Fields("workspace_id", "rule_id", "version_id"),
	}
}

func (Rule) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Rule list (ADR 0222): the keyset page newest first over
		// (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
	}
}
