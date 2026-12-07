package schema

import (
	"strings"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// ExpirableEventPredicate selects the Events that expire by age (ADR 0019): every
// Event except the evidentiary ones (systemevent.KeptActions: consent proof, Engagement tracking
// consent, complaints, unsubscribes and returns, Telegram Bindings) and hard bounces. A bounce with no bounceKind counts as soft.
// It is the single source of truth for both the partial index below and the retention
// delete (internal/infra/events.PruneEvents), so the delete can always use the index.
var ExpirableEventPredicate = "action NOT IN ('" + strings.Join(systemevent.KeptActions, "', '") +
	"') AND NOT (action = '" +
	systemevent.EmailBounced + "' AND COALESCE(properties->>'" + systemevent.BounceKindProperty + "', '') = '" +
	systemevent.BounceKindHard + "')"

// ConsentFactEventPredicate selects the consent Events (systemevent.ConsentFactActions) a
// Destination's Consent history is read from (ADR 0141). It is the single source of truth for the
// partial indexes on their email and phone below and for the history's read
// (internal/infra/events.IsConsentFact), so the read can always use them.
var ConsentFactEventPredicate = "action IN ('" +
	strings.Join(systemevent.ConsentFactActions, "', '") + "')"

type Event struct {
	ent.Schema
}

func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "events"},
	}
}

func (Event) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "events"}}
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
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
		// Denormalized identity snapshot, for debugging only — the authoritative link
		// is contact_id. May be empty for anonymous events.
		field.String("subject_id").
			Optional(),
		field.String("email").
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
		// An open or click made by software (ADR 0053, GLOSSARY: Machine engagement): in the log,
		// counted only in machine open figures.
		field.Bool("machine").
			Annotations(Attribute(reasonFact)).
			Default(false).
			Immutable(),
		// The tracking of a Broadcast's machine open's message (outboundmessages.IsTracked), copied
		// in the transaction where message retention deletes the message (ADR 0143), so the machine
		// count keeps its tracked cohort (ADR 0189). Unset while the message exists.
		field.Enum("pruned_message_tracking").
			Values("tracked", "untracked").
			Annotations(Attribute("a copy of its deleted message's tracking, written once while unset; no move depends on it")).
			Optional().
			Nillable(),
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
		// The Automation whose email the Event is about (the automation edge).
		field.Int64("automation_id").
			Optional().
			Nillable(),
		// The version and the Step id of the Automation message the Event is about (ADR 0122), as
		// the message holds them, so a click names its Step after message retention deleted the
		// message (ADR 0143) and the credit it earns carries it (ADR 0191). Cleared with the
		// Automation when an Erasure anonymizes the Event.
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
		// Written through a Connection without mcp:send (ADR 0132), from its envelope's mark:
		// recorded, but no Automation enrolls and no Rule fires on it. It still ends an Enrollment
		// as an exit or goal event and still reaches the Webhook endpoints.
		field.Bool("send_locked").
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
			Annotations(entsql.IndexWhere(ConsentFactEventPredicate)),
		index.Fields("workspace_id", "phone").
			Annotations(entsql.IndexWhere(ConsentFactEventPredicate)),
		// Backs stitching anonymous events onto a Contact at Identify time.
		index.Fields("workspace_id", "visitor_id"),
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
		// Backs the Events Export stream (ADR 0045): the keyset page over
		// (updated_at, id) inside one Workspace, so a deep back-fill never scans.
		index.Fields("workspace_id", "updated_at", "id"),
		// Backs the Event retention delete (ADR 0019): created_at is the age
		// column (when the Event was stored, not when it happened). Partial: evidentiary Events are
		// never deleted by age, so they stay out of the index. The predicate is shared
		// with the retention delete (ExpirableEventPredicate).
		index.Fields("created_at").
			StorageKey("events_created_at_analytical_idx").
			Annotations(entsql.IndexWhere(ExpirableEventPredicate)),
	}
}
