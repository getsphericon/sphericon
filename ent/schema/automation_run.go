package schema

import (
	"encoding/json"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// AutomationRun is one contact's progress through an Automation, an Enrollment. A Contact may have
// several in an Automation, one after another (ADR 0127): at most one active per key value, the
// partial unique index over active Enrollments, and each numbered by its ordinal. Whether a Contact
// enrolls again is the Entry policy of the version, judged under the Contact's lock. One Event, or
// one Rule Firing, enrolls a Contact in an Automation at most once (ADR 0127): the unique indexes on
// the triggering Event's source id and on the Firing. chain names the Automations the chain that
// made it passed through, its own included. current_step_id names the Step it stands on; resume_at
// is when the wait it stands on is due.
type AutomationRun struct {
	ent.Schema
}

func (AutomationRun) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "automation_runs"}, entsql.WithUpsert(true)}
}

func (AutomationRun) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "automation_runs"}}
}

func (AutomationRun) Fields() []ent.Field {
	return []ent.Field{
		// The Automation, a copy of the version's Automation: the unique indexes below that allow
		// one Enrollment per Automation need it as a column. Written once at Enroll, and a version
		// never changes its Automation, so the copy cannot drift.
		field.Int64("automation_id").Immutable(),
		// The Enrollment dies with its Contact (ON DELETE CASCADE; Erasure deletes it).
		field.Int64("contact_id"),
		// The Automation version the Enrollment began on (ADR 0049): current_step_id names one
		// of its Steps, and the worker reads them from it, so an edit never moves the Step an
		// Enrollment stands on. Written once at Enroll.
		field.Int64("version_id").Immutable(),
		// exited: the enrollment left early (e.g. an unsubscribe, a suppression or an exit
		// event mid-run) — distinct from completing the sequence. goal_reached: the Contact
		// did what the Automation was for (its goal event) before the steps ran out.
		field.Enum("progress_state").
			GoType(runstate.ProgressState("")).
			Annotations(Machine()),
		// The reason and action of the winning terminal transition, for the Enrollment path.
		field.Enum("exit_reason").
			GoType(runstate.ExitReason("")).
			Optional().
			Nillable(),
		field.String("deciding_action").Optional().Nillable(),
		// When the Enrollment began (#751): the occurred_at of the Event that triggered it, or of
		// the Event a Rule fired on when a Rule's Action enrolled. An exit or goal Event ends it
		// only when it occurred at this moment or later, so loaded or late history does not.
		field.Time("began_at").
			Annotations(Attribute(reasonWithMachine)).
			Default(time.Now).
			Immutable().
			Annotations(entsql.Default("CURRENT_TIMESTAMP")),
		// The triggering Event the steps bind as `event` (#752): its action and its properties,
		// copied at Enroll from the Event that began the Enrollment (the Event a Rule fired on,
		// when a Rule's Action enrolled). Only an Erasure of an address the Contact had before changes
		// the copy: it takes the address out (ADR 0021). A snapshot, not a reference to the
		// Event: an Erasure may remove the Event during a long wait, and the copy stays.
		// The properties are bounded as a Rule sees them (events.BoundedProperties): none when the
		// Event weighed more. A number in them keeps the digits it was sent with. Both are empty for an
		// Enrollment no Event began. Personal data: they go with the row on Erasure (ADR 0021).
		field.String("event_action").
			Optional().
			Nillable().
			Immutable(),
		field.JSON("event_properties", exactjson.Object{}).
			Optional(),
		// The source id of the Event whose Trigger began the Enrollment (events.Envelope.SourceID,
		// ADR 0127): one Event enrolls a Contact in an Automation once. A snapshot, without a key:
		// an Erasure removes the Event, and the Enrollment keeps its id.
		// Null for an Enrollment a Rule made.
		field.String("trigger_source_id").
			Optional().
			Nillable().
			Immutable(),
		// The Rule Firing whose Enroll Action made the Enrollment (ADR 0127): one Firing enrolls a
		// Contact in an Automation once. Cleared when the Firing is deleted (SET NULL), and
		// null for an Enrollment a Trigger began.
		field.Int64("firing_id").
			Optional().
			Nillable().
			Immutable(),
		// The occurrence of a date Trigger the Enrollment was made for (ADR 0126): the anniversary
		// year of a yearly date or a once date's one (datetrigger.Occurrence, an int column). It belongs to the Automation,
		// not the version: one Enrollment per Contact and occurrence, whatever field a later version
		// names. Null for an Enrollment an Event or a Rule began.
		field.Int("occurrence").
			GoType(datetrigger.StoredOccurrence(0)).
			Optional().
			Nillable().
			Immutable(),
		// The Enrollment and the Step whose Enroll step made this Enrollment (ADR 0125): one Enroll
		// step enrolls a Contact in an Automation once, so a Step job delivered again makes nothing.
		// Both are null for an Enrollment an Event, a Firing or an occurrence made, and both set for
		// one a Step made. A snapshot, without a key: they say where it came from, and the
		// Enrollment they name is the Contact's own and goes with it on Erasure.
		field.Int64("enrolling_run_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{Reason: "a snapshot of the Enrollment whose Enroll step made this one, in the same Workspace and of the same Contact: both go with the Contact on Erasure"}),
		field.UUID("enrolling_step_id", automationstep.ID{}).
			Optional().
			Nillable().
			Immutable(),
		// The ids of the Automations the chain that made the Enrollment passed through, its own
		// included, ascending (ADR 0127): the list of the Event or the Firing's Event that caused
		// it, and its Automation. Everything published on behalf of the Enrollment carries it
		// (events.Envelope.Automations), and an entry whose cause names the Automation is skipped
		// as `cycle`; a Step resumed after a wait reads it here. A snapshot, without keys: an
		// Automation it names may be archived or gone, and the list still says where the chain
		// went.
		field.JSON("chain", []int64{}).
			Default([]int64{}).
			Immutable().
			Annotations(entsql.Default("[]")),
		// Which of the Contact's Enrollments in the Automation it is (ADR 0127): 1 for the first,
		// plus one for each after it, counted under the Contact's lock when it is made. An
		// Enrollment made already ended counts like any other. A Split's draw reads it, so a
		// Contact is not held on one path for good.
		field.Int("ordinal").
			Immutable(),
		// The value of the version's Enrollment key the triggering Event carried (ADR 0165), the
		// property's string form as Postgres reads it (properties ->> key): one active Enrollment
		// per value, the partial unique index. Null for a version with no key, so a Contact has one
		// active Enrollment in the Automation (NULLS NOT DISTINCT). An exit or goal Event carrying
		// the property ends only the Enrollment of its value. Personal data: it goes with the row
		// on Erasure (ADR 0021), and becomes a digest when it repeats an erased address the Contact had before.
		field.String("key_value").
			Optional().
			Nillable(),
		// When the Enrollment left `active` (#753): written by the one move out of it
		// (internal/automations, runstate.go), together with the terminal progress state, and never again.
		// An exit or goal Event ends it when that Event occurred, on began_at's clock; a step or an
		// unsubscribe ends it at its caller's clock. Null while it is active. The Automation report
		// counts an outcome on the Report day of this moment and measures a duration from began_at.
		field.Time("ended_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// The id of the Step of its version the Enrollment stands on, the Step its next job
		// executes (ADR 0122): an id every version keeps, so a Step inserted above it in a later
		// version moves nothing. A wait holds the Enrollment on itself until it is due (resume_at,
		// ADR 0124), and the move that leaves the last Step completes the Enrollment there, so a
		// terminal Enrollment keeps the Step it ended on. Null only for a version of no Steps.
		field.UUID("current_step_id", automationstep.ID{}).
			Optional().
			Nillable(),
		// When the wait the Enrollment stands on is due: a wait Step's due moment, or, while its send
		// Step is deferred, when the send is tried again (ADR 0178).
		field.Time("resume_at").
			Annotations(Attribute("the wake-up time of a waiting run, written with its progress state by its machine")).
			Optional().
			Nillable(),
		// Since when and why the send of the Step it stands on waits (ADR 0178): the moment of the
		// first Deferral at the Step, kept by every later one, and the cause of the latest. Both
		// are cleared by the write that moves the Enrollment off the Step, and are null while its
		// send is not deferred.
		field.Time("deferred_since").
			Annotations(Attribute("records since when the send of the current Step waits; set as it enters the backlog and by its Deferral, cleared by the move off the Step")).
			Optional().
			Nillable(),
		field.Enum("deferral_cause").
			GoType(deferralcause.Cause("")).
			Annotations(Attribute("records why the send of the current Step waits; set as it enters the backlog and by its Deferral, cleared by the move off the Step")).
			Optional().
			Nillable(),
		// From when the Enrollment waits in the backlog of its sending account for a job (ADR 0419): set
		// while it stands on a Step that sends and no job is queued for it, to the moment it may be
		// queued from (its arrival, or the end of a Deferral), and cleared when its job is
		// inserted and by every move off the Step.
		field.Time("queue_at").
			Annotations(Attribute("the Enrollment's place in the backlog: set as it reaches a Step that sends or waits there, cleared as its job is queued and by the move off the Step")).
			Optional().
			Nillable(),
		// What the Step sends through, written with queue_at and kept after its job is queued, whose end
		// gives its place to the next of the same account: the Channel, and the Integration the Step names,
		// 0 for the Channel's default, which is read as it is then. Zero and not null, so that the backlog's
		// index gives the Enrollments of a route in their order.
		field.Enum("queue_channel").
			GoType(channels.Channel("")).
			Optional().
			Nillable(),
		field.Int64("queue_integration_id").
			Optional().
			Nillable().
			Annotations(NoKey{Reason: "a copy of the Integration the Step names, 0 for the Channel's default: one that is gone sends nothing and holds the send, as it does for the Step"}),
		// The chain its job is queued in (events.ChainMetadata): the job is inserted while another Enrollment's
		// ends, and must carry its own.
		field.JSON("queue_chain", json.RawMessage{}).
			Optional(),
		// Why a failed enrollment failed, set by an HTTP step (ADR 0039): the closed error
		// kind, the receiver's status for http_status, and the first 1 KiB of its answer.
		// Erased with the row (ADR 0021).
		field.Enum("failure_kind").
			GoType(runstate.FailureKind("")).
			Optional().
			Nillable(),
		field.Int("failure_status").
			Optional().
			Nillable(),
		field.String("failure_excerpt").
			Optional().
			Nillable(),
	}
}

func (AutomationRun) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("automation", Automation.Type).
			Ref("runs").
			Field("automation_id").
			Required().
			Unique().
			Immutable(),
		edge.From("version", AutomationVersion.Type).
			Ref("runs").
			Field("version_id").
			Required().
			Unique().
			Immutable().
			// The version belongs to the Enrollment's Automation (ADR 0250).
			Annotations(OwnerKey{Field: "automation_id"}),
		edge.To("contact", Contact.Type).Field("contact_id").Required().Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("firing", RuleFiring.Type).Field("firing_id").Unique().Immutable().
			// The Firing belongs to the Enrollment's Contact (ADR 0250); a Contact merge moves a
			// Firing to the survivor and the Enrollment's Contact follows it (ADR 0128).
			Annotations(entsql.OnDelete(entsql.SetNull), OwnerKey{Field: "contact_id", OnUpdateCascade: true}),
		// What the Enrollment kept of each Step it reached (ADR 0124); their key is theirs.
		edge.From("step_records", AutomationStepRecord.Type).Ref("run"),
		edge.From("outbound_messages", OutboundMessage.Type).Ref("automation_run"),
	}
}

func (AutomationRun) Indexes() []ent.Index {
	return []ent.Index{
		// One active Enrollment per Automation, Contact and key value (ADR 0127, ADR 0165), a null
		// key value one value (NULLS NOT DISTINCT): the entry checks find none under the Contact's
		// lock before they make one.
		index.Fields("workspace_id", "automation_id", "contact_id", "key_value").
			Unique().
			Annotations(entsql.IndexWhere("progress_state = 'active'"), entsql.IndexNullsNotDistinct()).
			StorageKey(automationindex.ActiveEnrollment),
		// The Contact's Enrollments in the Automation, numbered: the entry checks read them, and
		// one ordinal is one Enrollment.
		index.Fields("workspace_id", "automation_id", "contact_id", "ordinal").
			Unique().
			StorageKey("automation_runs_workspace_automation_contact_ordinal"),
		// One Enrollment per Automation and triggering Event, and per Automation and Rule Firing
		// (ADR 0127): a redelivered Event or a Firing run again makes nothing.
		index.Fields("workspace_id", "automation_id", "trigger_source_id").
			Unique().
			StorageKey("automation_runs_workspace_automation_trigger_source"),
		index.Fields("workspace_id", "automation_id", "firing_id").
			Unique().
			StorageKey("automation_runs_workspace_automation_firing"),
		// One Enrollment per Automation, Contact and occurrence of its date Trigger (ADR 0126).
		index.Fields("workspace_id", "automation_id", "contact_id", "occurrence").
			Unique().
			Annotations(entsql.IndexWhere("occurrence IS NOT NULL")).
			StorageKey(automationindex.OccurrenceEnrollment),
		// One Enrollment per Automation, enrolling Enrollment and Enroll step (ADR 0125): a Step job
		// delivered again makes nothing. Both columns are null for any other Enrollment, and a null
		// is distinct, so no other Enrollment meets it.
		index.Fields("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id").
			Unique().
			StorageKey("automation_runs_workspace_automation_enrolling_step"),
		// The firing foreign key's index: deleting a Firing finds its Enrollments by it.
		index.Fields("workspace_id", "firing_id"),
		// The firing's owner key's index (ADR 0250); it leads with the Contact's columns, so Erasure
		// reaches runs by contact, and deleting a Contact finds its runs by its foreign key.
		index.Fields("workspace_id", "contact_id", "firing_id"),
		// "Does an Enrollment stand on this version" decides rewrite or supersede. The index of both of
		// the version's keys too: a version is of one Automation, so its id finds its Enrollments.
		index.Fields("workspace_id", "version_id"),
		// Back an Automation's Results: its Enrollments that began, and those that ended, in a
		// window, so the report reads the window and not every Enrollment the Automation ever had.
		// The leading workspace_id and automation_id also serve the Automation's composite foreign
		// key.
		index.Fields("workspace_id", "automation_id", "began_at"),
		index.Fields("workspace_id", "automation_id", "ended_at"),
		// The backlog of a sending account, the Enrollments waiting longest first in each of its routes
		// (ADR 0419). An Enrollment that ended is not in it, whatever release ended it.
		index.Fields("workspace_id", "queue_channel", "queue_integration_id", "queue_at", "id").
			Annotations(entsql.IndexWhere(automationindex.BacklogWhere)).
			StorageKey(automationindex.Backlog),
	}
}
