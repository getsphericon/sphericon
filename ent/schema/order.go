package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// Order is the read model of a shop's order Events (ADR 0064): one per (Workspace, origin, order_id).
// It holds who and in which currency, never an amount: revenue is the sum of its Movements.
type Order struct {
	ent.Schema
}

func (Order) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "orders"},
		entsql.WithUpsert(true),
	}
}

func (Order) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "orders"}}
}

func (Order) Fields() []ent.Field {
	return []ent.Field{
		// The shop's own id, as the spec's `order_id` carries it.
		field.String("order_id").
			NotEmpty().
			Immutable(),
		// The digest of the issuing system and stable store. Empty for the original single-store scope.
		field.String("origin_key").Default("").Immutable(),
		// The Contact the Event resolved to, null for an Order of nobody known. A nullable FK
		// with ON DELETE SET NULL, like an Event's: Erasure removes the identity, and the
		// amounts stay, so past revenue does not shrink.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		// ISO 4217 code, in capitals: the `currency` of the Order Completed, which must name one.
		// A later Event that names none is in this currency.
		field.String("currency").
			NotEmpty().
			Immutable(),
		// The lines of the Order (ADR 0162): copies of the products of its latest Order Completed or
		// Order Updated in source order, each with only the keys orders.Line keeps. Null for an Order
		// recorded before it kept lines, or whose Events sent no products. The domain module that
		// writes it keeps the shape (ADR 0107).
		field.JSON("lines", []map[string]any{}).
			Optional(),
		// The credit (ADR 0064, ADR 0083): the Broadcast or Automation whose message the Contact
		// last clicked inside the Attribution window, the time of that click, the Outbound message
		// it was on and the Channel of that message, and for an Automation message the version and
		// the Step that sent it.
		// Found once when the Order is created and never looked for again; all of it is null for an
		// unattributed Order, and at most one of the two references is set. A refusal of tracking by
		// the message's Destination clears all of it together (ADR 0120), and a withdrawal by the
		// default marks it (credited_tracking_withdrawn_at): the two changes the credit takes.
		field.Int64("broadcast_id").
			Optional().
			Nillable(),
		// On an Automation's credit, a copy of the credited version's Automation, so the revenue
		// filters and groups by it without a join through the version. Set and cleared with the rest
		// of the credit, never alone, so it always agrees with credited_version_id.
		field.Int64("automation_id").
			Optional().
			Nillable(),
		field.Time("credited_click_at").
			Annotations(Attribute(reasonHistory)).
			Optional().
			Nillable(),
		// The Outbound message whose click earned the credit, copied from the click Event's
		// outboundMessageId, so a refusal of tracking clears exactly the credits that its
		// Destination's clicks earned (ADR 0120).
		field.Int64("credited_message_id").
			Optional().
			Nillable().
			Annotations(NoKey{
				Reason: "a snapshot of the clicked message, as the click Event names it in its properties, " +
					"which hold no key (ADR 0064)",
			}),
		// The version and the Step id of the clicked Automation message (ADR 0122), copied from the
		// click Event when the credit is set, so a Step's revenue is read from the Order alone
		// (ADR 0191). Set on every Automation's credit, null on a Broadcast's.
		field.Int64("credited_version_id").
			Optional().
			Nillable(),
		field.UUID("credited_step_id", automationstep.ID{}).
			Optional().
			Nillable(),
		// The Channel of the clicked message (ADR 0211), taken from the click Event's action when the
		// credit is set, so the revenue split by Channel is read from the Order alone.
		field.Enum("credited_channel").
			GoType(channels.Channel("")).
			Optional().
			Nillable(),
		// When the Workspace's default turned to `dont_track` withdrew the tracking of the clicked
		// message (ADR 0120): the credit stays, so the attributed revenue keeps the Order, but a
		// Revenue per recipient counts it no more, as its message counts in no rate (ADR 0191).
		// Recorded once in the transaction that withdraws the message, and never cleared: a refusal
		// that clears the credit afterwards leaves it on an Order that is credited no more, where
		// nothing reads it. Read only through the Orders module's predicate of the credits a
		// per-recipient amount counts.
		field.Time("credited_tracking_withdrawn_at").
			Optional().
			Nillable().
			Annotations(Latch()),
	}
}

func (Order) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("contact", Contact.Type).
			Ref("orders").
			Field("contact_id").
			Unique(),
		// A Broadcast and an Automation are discarded, never deleted (ADR 0049), so the credit
		// always resolves; RESTRICT, like an Outbound message's.
		edge.To("broadcast", Broadcast.Type).
			Field("broadcast_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("automation", Automation.Type).
			Field("automation_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// A version that sent a message is never deleted (only a draft is), so the credit's version
		// always resolves; RESTRICT.
		edge.To("credited_version", AutomationVersion.Type).
			Field("credited_version_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("movements", OrderMovement.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Order) Indexes() []ent.Index {
	return []ent.Index{
		// An Order Completed repeats a purchase only inside its origin.
		index.Fields("workspace_id", "origin_key", "order_id").
			Unique(),
		// Backs the Analytics store's loader (ADR 0347): the Orders written between two transactions,
		// of every Workspace it keeps, in the order they were written.
		index.Fields("written_xid", "id"),
		// The contact foreign key's index: deleting a Contact finds its Orders by it.
		index.Fields("workspace_id", "contact_id"),
		// The credit's foreign keys' indexes, and the revenue of one Broadcast or Automation.
		index.Fields("workspace_id", "broadcast_id"),
		index.Fields("workspace_id", "automation_id"),
		// The Orders a message's click credited, which a refusal of tracking clears (ADR 0120).
		index.Fields("workspace_id", "credited_message_id"),
		// The credited version's foreign key's index, and the revenue of one Step of a version.
		index.Fields("workspace_id", "credited_version_id", "credited_step_id"),
	}
}

// OrderMovement is one signed change of an Order's revenue on one day (ADR 0064): its total when
// completed, the difference of an update, minus a refund or what a cancellation takes back.
// Revenue is the sum of Movements in the Reporting currency, each on the Report day of its Event.
type OrderMovement struct {
	ent.Schema
}

func (OrderMovement) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "order_movements"},
	}
}

func (OrderMovement) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "order_movements"}}
}

func (OrderMovement) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("order_id").
			Immutable(),
		field.Enum("kind").
			GoType(orderfactkind.Kind("")).
			Immutable(),
		// Copied from the Order whenever its Movements are written (ADR 0064).
		field.String("currency").
			NotEmpty().
			Immutable(),
		// Signed, exact, in the main unit of the Order's currency (ADR 0405).
		field.Other("change", decimal.Decimal{}).
			SchemaType(exactDecimal).
			Annotations(entsql.Default("0")).
			Immutable(),
		field.Int64("amount").
			Optional().
			Immutable().
			Deprecated("the minor unit; change holds the main unit (ADR 0405)"),
		// The time of the Event that caused it (its `occurredAt`).
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
	}
}

func (OrderMovement) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("order", Order.Type).
			Ref("movements").
			Field("order_id").
			Required().
			Immutable().
			Unique(),
	}
}

func (OrderMovement) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the Analytics store's loader (ADR 0347): the Movements written between two transactions,
		// of every Workspace it keeps, in the order they were written.
		index.Fields("written_xid", "id"),
		// Backs the revenue reads: the movements of one Workspace in a window of time.
		index.Fields("workspace_id", "occurred_at"),
		// The order foreign key's index: an Order's Movements, and the cascade.
		index.Fields("workspace_id", "order_id"),
	}
}

// HeldOrderEvent keeps the financial properties of an adjustment until its Order exists (ADR 0064).
// Its Event and refund identities are scoped opaque keys. An Order Updated, Refunded or Cancelled that arrived
// before the Order Completed of its order_id waits here and is applied, in the time order of the
// Events, when the Order is created, and is then deleted; one that never gets its Completed counts
// nothing. It is kept as sent, not as an amount: one that names no currency is read in its
// Order's, which is not known yet. An Order Completed is never held: it names its currency and is
// read at once.
type HeldOrderEvent struct {
	ent.Schema
}

func (HeldOrderEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "held_order_events"},
		entsql.WithUpsert(true),
	}
}

func (HeldOrderEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "held_order_events"}}
}

func (HeldOrderEvent) Fields() []ent.Field {
	return []ent.Field{
		// The shop's order_id; not a reference, the Order does not exist yet.
		field.String("order_id").
			NotEmpty().
			Immutable(),
		// The digest of the issuing system and stable store. Empty for the original single-store scope.
		field.String("origin_key").Default("").Immutable(),
		field.Enum("kind").
			GoType(orderfactkind.Held("")).
			Immutable(),
		// The shop order ID, amount and currency, plus the scoped refund key when given.
		field.JSON("properties", map[string]any{}).
			Immutable(),
		// The scoped Event key that will identify the financial fact.
		field.String("event_id").
			NotEmpty().
			Immutable(),
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
		orderSubmicroNanos(),
	}
}

func (HeldOrderEvent) Indexes() []ent.Index {
	return []ent.Index{
		// An Event is held once, however often the bus delivers it.
		index.Fields("workspace_id", "event_id").
			Unique(),
		// The Order Completed finds what waits for it.
		index.Fields("workspace_id", "origin_key", "order_id"),
	}
}
