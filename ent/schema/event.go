package schema

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type Event struct {
	ent.Schema
}

func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "events"},
		entsql.WithUpsert(true),
	}
}

func (Event) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "events"}}
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		// source_id is the event's natural upstream id (its DedupKey), else its envelope id
		// (ULID), written by Publish. Unique within a Workspace, so a redelivery finds its row
		// and is not published again. Nillable: rows written outside the bus (fixtures)
		// leave it null, and Postgres treats nulls as distinct.
		field.String("source_id").
			Optional().
			Nillable(),
		// The authoritative link to the Contact, resolved by stable identity at ingest
		// (never by email). A nullable FK with ON DELETE SET NULL: Events are append-only
		// and outlive the Contact they were about. Unlike what happened (action, time),
		// it may change: null for anonymous events before Identify, stitched onto the
		// Contact at Identify, cleared when Erasure anonymizes the Event.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		// The anonymous device this event came from. Kept so pre-Identify anonymous
		// events can be stitched onto a Contact by visitor_id when Identify arrives.
		field.String("visitor_id").
			Optional().
			Nillable(),
		// The Event source whose Visitor the visitor_id is (ADR 0236), null for the tracker's: the
		// two are separate namespaces, as a Visitor's own key (workspace_id, event_source_id,
		// visitor_id) is, so stitching never mixes an anonymousId with a tracker's id of the same text.
		field.Int64("event_source_id").
			Optional().
			Nillable(),
		// The originating platform input, including for named Events.
		field.Int64("event_source_input_id").Optional().Nillable().Immutable(),
		// Denormalized identity snapshot, for debugging only — the authoritative link
		// is contact_id. May be empty for anonymous events.
		field.String("subject_id").
			Optional(),
		field.String("email").
			GoType(emailaddress.Address("")).
			Optional().
			Nillable(),
		field.String("phone").
			Optional().
			Nillable(),
		field.String("action").
			NotEmpty().
			Immutable(),
		field.JSON("properties", map[string]any{}).
			Optional(),
		// When the Event happened (ADR 0044): the source's time, or the publish time when the
		// source named none. Every report and window reads an Event's time from it.
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Default(time.Now).
			Immutable().
			Annotations(entsql.Default("CURRENT_TIMESTAMP")),
		// The facts of an email.* Event that reports filter and group on, written at ingest from
		// the same projection as the keys of the same name in properties, which segment
		// conditions read. Typed columns, so a query states them with ent's predicates.
		//
		// The time of a delivery or qualifying soft bounce used to order a Destination's run:
		// the message's sending time when known, otherwise the time of the notice (ADR 0186).
		field.Time("email_run_at").
			Annotations(Attribute(reasonHistory)).
			Optional().
			Nillable().
			Immutable(),
		// Whether the Complaint rate counts an email.delivered or email.complained Event (ADR 0232):
		// its notice came through a source that reported both complaints and deliveries when the
		// notice arrived, so the same mail is on both sides of the rate. False on every other
		// kind. Decided once, so a later change of an Inbound adapter changes no past figure.
		field.Bool("email_in_complaint_rate").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// An open or click made by software (ADR 0053, GLOSSARY: Machine engagement): in the log,
		// counted only in machine open figures.
		field.Bool("machine").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// About a send through a sender that delivers nowhere outside (a Test inbox): captured,
		// not delivered, so it moves no deliverability rate.
		field.Bool("captured").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// The Broadcast whose email the Event is about (the broadcast edge). Like the url, cleared
		// when an Erasure anonymizes the Event (eventsunchecked.Module.EraseSubject), as the properties drop their copy.
		field.Int64("broadcast_id").
			Optional().
			Nillable(),
		// The Automation whose email the Event is about (the automation edge). Not a copy of the
		// version's: an Event about an Automation and no message (an enrollment, an unsubscribe) has
		// no version. When the version is set it is the same message's pair, and an Erasure clears
		// both together.
		field.Int64("automation_id").
			Optional().
			Nillable(),
		// The version and the Step id of the Automation message the Event is about (ADR 0122), as
		// the message holds them, so the credit a click earns carries its Step (ADR 0191). Cleared
		// with the Automation when an Erasure anonymizes the Event.
		field.Int64("automation_version_id").
			Optional().
			Nillable(),
		field.UUID("automation_step_id", automationstep.ID{}).
			Optional().
			Nillable(),
		// The link of a click.
		field.String("url").
			Optional().
			Nillable(),
		// History (a Backfill or an import's, ADR 0138): recorded, but no Automation enrolls, no
		// Webhook receives it and no Rule fires on it. Set from the envelope's cause and read only
		// through events.IsHistory's stored forms (events.Live, events.WasHistory).
		field.Bool("backfill").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// Written through an Agent connection without mcp:send (ADR 0132), from its envelope's mark:
		// recorded, but no Automation enrolls and no Rule fires on it. It still ends an Enrollment
		// as an exit or goal event and still reaches the Webhook endpoints.
		field.Bool("send_locked").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// Linkage at recording is immutable even when Identify later stitches the Event.
		field.Bool("linked_on_recording").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// Operational evidence can remain live and linked without driving reactions.
		field.Bool("reaction_suppressed").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// Set by the Erasure that anonymizes the Event (eventsunchecked.Module.EraseSubject), in the
		// same update that clears its references, so the history reports it redacted from the fact
		// itself and not from references that happen to be absent.
		field.Bool("anonymized").
			Annotations(Attribute("fixed by the Erasure that anonymizes the row, never cleared")).
			Default(false),
		field.Bool("rule_caused").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		// The Contact the Event is about; backs the has-event segment conditions
		// (contact.HasEventsWith).
		edge.From("contact", Contact.Type).
			Ref("events").
			Field("contact_id").
			Unique(),
		// The Event source whose Visitor the Event is of. A row of it is never deleted before its
		// Workspace's erase, which deletes the Events first; NO ACTION (never SET NULL, which would
		// leave an Event of an Event source's Visitor to the tracker's namespace) refuses a stray delete.
		edge.To("event_source", EventSource.Type).
			Field("event_source_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("event_source_input", EventSourceInput.Type).Field("event_source_input_id").
			Unique().Immutable().Annotations(entsql.OnDelete(entsql.NoAction)),
		// The Broadcast and the Automation whose email the Event is about. Only a Workspace's erase
		// deletes either, after its Events; a late Event written in between loses the reference
		// (ON DELETE SET NULL) and goes with the next pass.
		edge.To("broadcast", Broadcast.Type).
			Field("broadcast_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("automation", Automation.Type).
			Field("automation_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// The version goes with its Automation, so the same holds for it: a version that sent a
		// message is never deleted (only a draft is), and the Workspace erase deletes the Events first.
		edge.To("automation_version", AutomationVersion.Type).
			Field("automation_version_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (Event) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the Event log's order, newest first by id (ADR 0342), and a count of all of a
		// Workspace's Events; the list's own count also filters on machine and reads the rows.
		index.Fields("workspace_id", "id"),
		// Backs the Analytics store's loader (ADR 0347): the Events written between two transactions.
		index.Fields("workspace_id", "written_xid", "id"),
		// An upstream identifier belongs to its Workspace, not to another customer's source.
		index.Fields("workspace_id", "source_id").Unique(),
		// Backs event-based segment conditions: the correlated EXISTS joins the
		// Contact to its Events by the stable contact_id (not email) and filters by
		// the event type.
		index.Fields("workspace_id", "contact_id", "action"),
		// Backs the analytics reports over a window of time (opens by hour, events by action,
		// subscriptions by day): a Workspace's Events of an action in [since, until), so a report
		// reads its window, not the Workspace's whole history.
		index.Fields("workspace_id", "action", "occurred_at"),
		// Counts a Destination's qualifying soft bounces after its latest delivery or lift.
		index.Fields("workspace_id", "email", "action", "email_run_at").
			Annotations(entsql.IndexWhere("email_run_at IS NOT NULL")),
		// Back the Consent history of a Contact's Destinations (ADR 0141): every consent Event that
		// names one of its addresses or phones, whoever's it was, read on each load of its page.
		// Partial: the consent Events are few beside the opens and clicks that carry an email too.
		index.Fields("workspace_id", "email").
			Annotations(entsql.IndexWhere(systemevent.ConsentFactPredicate)),
		index.Fields("workspace_id", "phone").
			Annotations(entsql.IndexWhere(systemevent.ConsentFactPredicate)),
		// Back the Erasure of an address and of a phone (ADR 0021), which finds every Event that
		// carries it, whatever its action, once per Contact of an erased Segment.
		index.Fields("workspace_id", "email").StorageKey("event_workspace_id_email_erasure").
			Annotations(entsql.IndexWhere("email IS NOT NULL")),
		index.Fields("workspace_id", "phone").StorageKey("event_workspace_id_phone_erasure").
			Annotations(entsql.IndexWhere("phone IS NOT NULL")),
		// Backs stitching anonymous events onto a Contact at Identify time, by the Visitor's key
		// (the Event source or none, the id), and the Event source's foreign key.
		index.Fields("workspace_id", "event_source_id", "visitor_id"),
		index.Fields("workspace_id", "event_source_input_id").
			Annotations(entsql.IndexWhere("event_source_input_id IS NOT NULL")),
		// Back the reports of a Broadcast's and an Automation's email (its opens, its clicks by
		// link) and the foreign keys' check when either is deleted. Partial: most Events are about
		// no email.
		index.Fields("workspace_id", "broadcast_id").
			Annotations(entsql.IndexWhere("broadcast_id IS NOT NULL")),
		index.Fields("workspace_id", "automation_id").
			Annotations(entsql.IndexWhere("automation_id IS NOT NULL")),
		// The version's foreign key's check when it is deleted, and the Events of one Step of a
		// version. Partial, as the Automation's.
		index.Fields("workspace_id", "automation_version_id", "automation_step_id").
			Annotations(entsql.IndexWhere("automation_version_id IS NOT NULL")),
		// Backs the hourly Mailbox provider lookup (mailboxproviders.Module.named): the delivery
		// Events of every Workspace recorded in the last few hours, so it reads them, not the
		// whole table that facts never leave by age (ADR 0215).
		index.Fields("created_at"),
	}
}
