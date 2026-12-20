package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// AutomationVersion is one copy of an Automation's definition: its Trigger, exit and goal matchers
// and steps (ADR 0049, ADR 0065, GLOSSARY: Automation version). Each send step names its own
// Integration inside the steps (ADR 0081). One version of an Automation is live and one may be
// the draft, the one version above live (VersionMixin's publication_state). An Enrollment begins
// on the live version and stays on it; only the draft is rewritten in place, and nothing ever
// stands on it. The name, activity state and archiving stay on the Automation.
type AutomationVersion struct {
	ent.Schema
}

func (AutomationVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "automation_versions"},
		// Its definition is the Automation's content (ADR 0132): an edit of the draft records its author
		// on the Automation.
		AuthoredThrough{Edge: "automation"},
	}
}

func (AutomationVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "automation_versions"},
		VersionMixin{Owner: "automation", OwnerType: Automation.Type, Table: "automation_versions"},
	}
}

func (AutomationVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The steps (automationstep.Path), a jsonb object (ADR 0169): the root path of Steps
		// (ADR 0122) with the id every version keeps, {"id":<uuid>,"steps":[{"id":<uuid>,
		// "type":"email","subject":..,"body":<html>,"integrationId":N},{"id":<uuid>,"type":"wait",
		// "seconds":N}]}. A send step's integrationId is the Integration it sends through, absent for
		// its Channel's default (ADR 0081). Every version is written with its steps, so the column has
		// no default. Sensitive: HTTP steps carry sealed URL, header values and secret (ADR 0039). The
		// version is not audited itself: the Automation's own entries say it was archived or restored.
		field.JSON("steps", automationstep.Path{}).
			Annotations(Sensitive{}, Authored{}),
		// The version's Trigger is an Event matcher (ADR 0133, eventmatcher.Matcher): the
		// Event.action that enrolls a Contact (e.g. "contact.created", "email.opened", a custom
		// collect event), a column of its own for the hot lookup of the live versions an action
		// starts, and the filter on that Event's own properties (conditiontree.EventFilter), a
		// jsonb object (ADR 0169) that Postgres runs as one SQL/JSON path (ADR 0180). NULL is no
		// filter: every Event of the action enrolls.
		// A date Trigger (ADR 0126) leaves the action empty and stores the date in trigger_date.
		field.String("trigger_action").
			Annotations(Authored{}),
		field.JSON("trigger_channels", []channels.Channel{}).
			Annotations(Authored{}).
			Optional(),
		// Publication freezes the implicit all-Channels selection separately from the authored draft.
		field.JSON("trigger_channel_snapshot", []channels.Channel{}).Optional(),
		field.JSON("trigger_filter", &conditiontree.EventFilter{}).
			Annotations(Authored{}).
			Optional(),
		// A date Trigger (ADR 0126, datetrigger.Date), a jsonb object (ADR 0169): the field (the
		// birthday or a datetime Custom field by its key), the recurrence, the offset in days and the
		// local time of its occurrences. NULL for an Event Trigger.
		field.JSON("trigger_date", &datetrigger.Date{}).
			Annotations(Authored{}).
			Optional(),
		// A Segment entry Trigger names its Segment (ADR 0316, amending ADR 0303); it keeps no copy of
		// the Segment's Condition or name. NULL for an Event or a date Trigger.
		field.Int64("trigger_segment_id").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The number of the Segment version the live version pinned at Publish, which its observation
		// reads; NULL in a draft, which follows the Segment's latest version.
		field.Int64("trigger_segment_version").
			Annotations(Attribute("pinned at Publish with the Segment version the Trigger observes, null in a draft")).
			Positive().
			Optional().
			Nillable(),
		// The Event matchers that end an active Enrollment on this version early (`exited`), a
		// jsonb list (ADR 0169), and the one that ends it as having reached its goal
		// (`goal_reached`), a jsonb object, NULL for none (ADR 0133, eventmatcher.Matcher). Each is
		// an action and an optional filter on that Event's own properties; they may share an action
		// with the Trigger and with each other, and an Event matching the goal and an exit reaches
		// the goal.
		field.JSON("exits", []eventmatcher.Matcher{}).
			Default([]eventmatcher.Matcher{}).
			Annotations(entsql.Default("[]"), Authored{}),
		field.JSON("goal", &eventmatcher.Matcher{}).
			Annotations(Authored{}).
			Optional(),
		// The Entry policy of the Event Trigger (ADR 0127): `once` enrolls a Contact in the
		// Automation at most once, ever; `again` enrolls it again once its previous Enrollment
		// ended and cooldown_seconds passed since that Enrollment began. The policy of the version
		// an Enrollment would begin on decides, for every way in.
		field.Enum("entry_policy").
			GoType(entrypolicy.Policy("")).
			Annotations(Authored{}),
		// The least time in seconds from the beginning of a Contact's previous Enrollment in the
		// Automation to the next under `again`: at least an hour. A write that names none stores
		// the contract's default cooldown (automationversionbounds.TriggerCooldownHoursDefault), in seconds.
		field.Int("cooldown_seconds").
			Annotations(Authored{}),
		// The Enrollment key of the Event Trigger (ADR 0165): the name of a property of the
		// triggering Event (`order_id`) by whose value a Contact may have several active
		// Enrollments in the Automation, one per value, the Entry policy and the cooldown counting
		// per value. NULL is no key: one active Enrollment per Contact. A property name is checked
		// for form only, as a filter's keys are (ADR 0133).
		field.String("enrollment_key").
			Annotations(Authored{}).
			Optional().
			Nillable(),
	}
}

func (AutomationVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("runs", AutomationRun.Type),
		// The Segment of a Segment entry Trigger. A Segment is archived, never deleted (ADR 0100), so
		// the reference always resolves, as history too: only Workspace erasure purges it, after the
		// versions.
		edge.To("trigger_segment", Segment.Type).
			Field("trigger_segment_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (AutomationVersion) Indexes() []ent.Index {
	return []ent.Index{
		// Trigger lookup: the live versions for a given event action. Only a live version
		// enrolls, so the index holds only those.
		index.Fields("workspace_id", "trigger_action").
			Annotations(entsql.IndexWhere(PublicationStateColumn + " = 'live'")).
			StorageKey("automation_versions_live_trigger_action"),
		// The Automations that name a Segment: the Segment use and the Removal check read them.
		index.Fields("workspace_id", "trigger_segment_id"),
		// The date scheduler's tick: the live versions with a date Trigger, across Workspaces, a
		// few among many.
		index.Fields("workspace_id", "automation_id").
			Annotations(entsql.IndexWhere(PublicationStateColumn + " = 'live' AND trigger_date IS NOT NULL")).
			StorageKey("automation_versions_date_trigger"),
	}
}
