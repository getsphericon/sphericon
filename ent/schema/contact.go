package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

type Contact struct {
	ent.Schema
}

func (Contact) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "contacts"},
		entsql.WithUpsert(true),
		Audited{Action: "contact", NamesOnly: true},
	}
}

func (Contact) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "contacts"}, RevisionMixin{}}
}

func (Contact) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// Alias keys: subject_id (the customer's own user id), email, phone. Each is
		// unique per workspace and ANY may be absent — an anonymous Contact has none.
		// Identity is multi-key; the stable anchor is the internal id, not the email.
		field.String("subject_id").
			Optional().
			Nillable(),
		// The User an Internal Contact stands for (ADR 0231). Only the Instance sets it, once, at
		// creation; the foreign key refuses the User's deletion while it is set, so the Contact is
		// erased first. A Workspace holds at most one Contact per User.
		field.Int64("user_id").
			Optional().
			Nillable().
			Immutable(),
		field.String("email").
			GoType(emailaddress.Address("")).
			Optional().
			Nillable(),
		field.String("phone").
			Optional().
			Nillable(),
		field.String("first_name").
			Optional().
			Nillable(),
		field.String("last_name").
			Optional().
			Nillable(),
		field.String("time_zone").
			Optional().
			Nillable(),
		// The ISO 3166-1 alpha-2 code of the Contact's country, upper case.
		field.String("country").
			Optional().
			Nillable(),
		// The Contact locale: a canonical BCP 47 tag (`de`, `pt-BR`).
		field.String("locale").
			Optional().
			Nillable(),
		// The date of birth, a calendar date with no time or zone.
		field.Time("birthday").
			SchemaType(map[string]string{dialect.Postgres: "date"}).
			Optional().
			Nillable(),
		field.String("city").
			Optional().
			Nillable(),
		// The https URL of the Contact's photo.
		field.String("avatar").
			Optional().
			Nillable(),
		// How the Contact first came to exist (GLOSSARY: Contact source). Set once at
		// creation and never rewritten.
		field.Enum("source").
			Values("manual", "api", "tracker", "import", "instance", "event_source").
			Immutable(),
		// Typed Custom field values keyed by the field's machine key. The typed
		// definitions live in CustomField; values are widened to any to carry
		// number/bool/datetime, not only strings.
		field.JSON("custom_fields", map[string]any{}).
			Optional(),
	}
}

func (Contact) Edges() []ent.Edge {
	return []ent.Edge{
		// The anonymous devices seen as this person. A Visitor may belong to no
		// Contact before Identify; once bound, one Contact owns many Visitors.
		edge.To("visitors", Visitor.Type),
		// The User an Internal Contact stands for (ADR 0231): the foreign key refuses the User's
		// deletion while the Contact exists.
		edge.From("user", User.Type).
			Ref("internal_contacts").
			Field("user_id").
			Unique().
			Immutable(),
		// Its Telegram chats and the Start tokens issued for it die with it.
		edge.To("bindings", Binding.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("start_tokens", StartToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The dates it holds, by their keys (ContactDate): derived from its row, they die with it.
		edge.To("dates", ContactDate.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Presence-only labels (GLOSSARY: Tag), many-to-many via contact_tags.
		edge.To("tags", Tag.Type).
			Through("contact_tags", ContactTag.Type),
		// The Contact's Events. An Event outlives its Contact (GLOSSARY: Event), but never by a
		// foreign key: contact_id is an exported column (ADR 0246), so the key is RESTRICT and the
		// Erasure clears or deletes the Events through ent before it deletes the Contact.
		edge.To("events", Event.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// The Contact's Orders (ADR 0064): unlinked like its Events, so an Order and its
		// amounts outlive the Contact.
		edge.To("orders", Order.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (Contact) Indexes() []ent.Index {
	return []ent.Index{
		// Customer alias keys are unique per Workspace; all three are nullable and Postgres
		// treats nulls as distinct, so any may be absent without colliding.
		index.Fields("email", "workspace_id").Unique().StorageKey("contacts_email_workspace_id"),
		index.Fields("subject_id", "workspace_id").Unique().StorageKey("contacts_subject_id_workspace_id"),
		index.Fields("phone", "workspace_id").Unique().StorageKey("contacts_phone_workspace_id"),
		// At most one Internal Contact per User and Workspace (ADR 0231); the nulls of every other
		// Contact are distinct. It leads with user_id, which serves the User's foreign key.
		index.Fields("user_id", "workspace_id").Unique().
			StorageKey("contacts_user_id_workspace_id"),
		// The identified Contacts of a Workspace: the usage peak counts them on every
		// mutation that can move the count, and this keeps that an index-only scan of the
		// Workspace's own rows instead of a scan of the whole table.
		// Backs the Contacts Export stream (ADR 0251): the keyset page over (written_xid, id)
		// inside one Workspace.
		index.Fields("workspace_id", "written_xid", "id"),
		// Backs the external Contact list (ADR 0222): the keyset page newest first over
		// (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		index.Fields("workspace_id").
			StorageKey("contacts_workspace_id_identified").
			Annotations(entsql.IndexWhere("email IS NOT NULL AND email <> ''")),
	}
}
