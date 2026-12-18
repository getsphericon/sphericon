package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmenttrigger"
)

// AutomationSkippedEntry is an entry into an Automation that its entry checks refused (ADR 0127):
// the Contact, the triggering Event's source id, the Rule Firing whose Enroll Action tried or the Enrollment and Step whose Enroll step did, why
// it was refused and when the entry would have begun. It is unique per Automation and Event (or
// Firing), so a redelivery records nothing new. It is never deleted for its age (ADR 0215), and it
// goes with its Contact on Erasure.
type AutomationSkippedEntry struct {
	ent.Schema
}

func (AutomationSkippedEntry) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "automation_skipped_entries"}, entsql.WithUpsert(true)}
}

func (AutomationSkippedEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "automation_skipped_entries"}}
}

func (AutomationSkippedEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.JSON("segment_entry", &segmenttrigger.Entry{}).Optional().Immutable(),
		field.Int64("automation_id").
			Immutable(),
		// The skipped entry dies with its Contact (ON DELETE CASCADE; Erasure deletes it).
		field.Int64("contact_id").
			Immutable(),
		// The source id of the triggering Event (events.Envelope.SourceID). A snapshot, without a
		// key: an Erasure removes the Event. Null for a Rule's entry.
		field.String("source_id").
			Optional().
			Nillable().
			Immutable(),
		// The live version whose Event Trigger matched. Null for legacy entries and for other entry causes.
		field.Int64("trigger_version_id").Optional().Nillable().Immutable(),
		// The Rule Firing whose Enroll Action was refused; null for a Trigger's entry. The skipped
		// entry goes with it (CASCADE).
		field.Int64("firing_id").
			Optional().
			Nillable().
			Immutable(),
		// The Enrollment and the Step whose Enroll step was refused (ADR 0125); null for an Event's,
		// a Firing's or an occurrence's entry. A snapshot, as the Enrollment's own (automation_runs).
		field.Int64("enrolling_run_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{Reason: "a snapshot of the Enrollment whose Enroll step was refused, of the same Contact: both go with the Contact on Erasure"}),
		field.UUID("enrolling_step_id", automationstep.ID{}).
			Optional().
			Nillable().
			Immutable(),
		// The occurrence of a date Trigger the entry was for (ADR 0126): the anniversary year of a
		// yearly date or a once date's one (datetrigger.Occurrence, an int column). Null for an Event's or a
		// Rule's entry.
		field.Int("occurrence").
			GoType(datetrigger.StoredOccurrence(0)).
			Optional().
			Nillable().
			Immutable(),
		// Why the entry was refused, by the first entry check that refused it, in their order:
		// `no_enrollment_key` (the version has an Enrollment key and the triggering Event lacks the
		// property, ADR 0165), `cycle` (the chain that caused it passed through the Automation
		// already), `active_enrollment` (an Enrollment of the Contact for the key value was active
		// at the Event's moment, or is active still), `once` (the Contact had an Enrollment for the
		// key value in the Automation before, under the `once` Entry policy), `cooldown` (under
		// `again`, the cooldown from another Enrollment's beginning for the key value had not
		// passed) or `enrollment_ceiling` (a keyed version's Contact had 10 active Enrollments, or
		// 10 begun within a day of the entry, ADR 0165). An occurrence of a date Trigger (ADR 0126) runs
		// only `active_enrollment`, and is `missed` when the scheduler reached it 24 hours late or
		// more while its date was written by its moment, or `send_locked` while its date was written
		// through an Agent connection without mcp:send (ADR 0132): such an occurrence is not decided, and a
		// later write may still enroll it.
		field.Enum("reason").
			Values("no_enrollment_key", "cycle", "active_enrollment", "once", "cooldown", "enrollment_ceiling", "missed", "send_locked").
			Immutable(),
		// When the entry would have begun, as an Enrollment's began_at: the occurred_at of its Event
		// (of the Event the Rule fired on). The report counts it on this moment's Report day.
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
	}
}

func (AutomationSkippedEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("automation", Automation.Type).Field("automation_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("trigger_version", AutomationVersion.Type).Field("trigger_version_id").Unique().Immutable().
			Annotations(OwnerKey{Field: "automation_id"}),
		edge.To("contact", Contact.Type).Field("contact_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("firing", RuleFiring.Type).Field("firing_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (AutomationSkippedEntry) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external skipped entry list (ADR 0222): the keyset page newest first over (created_at, id) inside one Automation, which costs the same on every page.
		index.Fields("workspace_id", "automation_id", "created_at", "id"),
		// One skipped entry per Automation and Event, and per Automation and Firing.
		index.Fields("workspace_id", "automation_id", "source_id").
			Unique().
			StorageKey("automation_skipped_entries_workspace_automation_source"),
		index.Fields("workspace_id", "automation_id", "firing_id").
			Unique().
			StorageKey("automation_skipped_entries_workspace_automation_firing"),
		// One skipped entry per Automation, enrolling Enrollment and Enroll step (ADR 0125).
		index.Fields("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id").
			Unique().
			StorageKey("automation_skipped_entries_workspace_automation_enrolling_step"),
		// One decided skip per Automation, Contact and occurrence (ADR 0126), and one record of an
		// occurrence held by the send lock, which is not decided.
		index.Fields("workspace_id", "automation_id", "contact_id", "occurrence").
			Unique().
			Annotations(entsql.IndexWhere(automationindex.OccurrenceSkipWhere)).
			StorageKey(automationindex.OccurrenceSkip),
		index.Fields("workspace_id", "automation_id", "contact_id", "occurrence").
			Unique().
			Annotations(entsql.IndexWhere(automationindex.OccurrenceSendLockedWhere)).
			StorageKey(automationindex.OccurrenceSendLocked),
		// The report counts an Automation's skipped entries in a window; the list reads them newest
		// first.
		index.Fields("workspace_id", "automation_id", "occurred_at"),
		// Both version keys select a version within its Workspace.
		index.Fields("workspace_id", "trigger_version_id", "automation_id").
			StorageKey("automation_skipped_entries_trigger_version_owner_idx").
			Annotations(entsql.IndexWhere("trigger_version_id IS NOT NULL")),
		// The contact foreign key's index: deleting a Contact finds its skipped entries by it.
		index.Fields("workspace_id", "contact_id"),
		// The firing foreign key's index.
		index.Fields("workspace_id", "firing_id"),
	}
}
