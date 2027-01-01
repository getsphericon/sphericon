package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/contactindex"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
)

type Contact struct {
	ent.Schema
}

func (Contact) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "contacts"},
		FeedRead{},
		Audited{Action: "contact", NamesOnly: true},
	}
}

func (Contact) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "contacts"}, RevisionMixin{}}
}

func (Contact) Fields() []ent.Field {
	return []ent.Field{
		// Alias keys: subject_id (the customer's own user id), email, phone. Each is
		// unique per workspace and ANY may be absent — an anonymous Contact has none.
		// Identity is multi-key; the stable anchor is the internal id, not the email.
		field.String("subject_id").
			Optional().
			Nillable(),
		// The User the Contact is of (ADR 0231). Only the Instance sets it, and nothing shows it; the
		// foreign key refuses the User's deletion while it is set, so the Contact is erased first.
		field.Int64("user_id").
			Optional().
			Nillable(),
		// When the User gave the last answer on the operator's mailings that was applied to an address of
		// the Contact (ADR 0231), null while none was. Only the Instance sets it, and nothing shows it.
		field.Time("user_consent_applied_at").
			Optional().
			Nillable().
			Annotations(Attribute("the time of the latest answer applied, which a later one replaces")),
		field.String("email").
			GoType(emailaddress.Address("")).
			Optional().
			Nillable(),
		// When and how the email address was verified (GLOSSARY: Verified address, ADR 0428); both null
		// while it is not. They are about the address the Contact holds now, so the contacts module
		// writes them with it (emailverification.Standing).
		field.Time("email_verified_at").
			Optional().
			Nillable().
			Annotations(Attribute("a fact of the current address: a new address or the customer's server clears it, and no move is conditioned on it")),
		field.Enum("email_verified_via").
			GoType(emailverifiedvia.Via("")).
			Optional().
			Nillable(),
		// The person's click was in a Captured message (ADR 0058), as a Confirmation's captured says: the
		// address is verified only for a send that is captured too, and any proof that is not captured
		// takes this one's place. False while the address is not verified.
		field.Bool("email_verified_captured").
			Default(false).
			Annotations(Attribute("how the proof arrived; a later proof replaces the fact whole")),
		// The Connection an address verified through `connection` rests on, null for any other: it stops being
		// verified when nobody vouches for that Connection's subscribers any more (ADR 0428).
		field.Int64("email_verified_connection_id").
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
		// What the Contact was created through (GLOSSARY: Created via). Set once at
		// creation and never rewritten. The column keeps its name: during an Upgrade and after
		// a rollback two releases read it, and a rule of consent depends on it (ADR 0425).
		field.Enum("created_via").
			StorageKey("source").
			GoType(createdvia.Via("")).
			Immutable(),
		// Typed Custom field values keyed by the field's machine key. The typed
		// definitions live in CustomField; values are widened to any to carry
		// number/bool/datetime, not only strings.
		field.JSON("custom_fields", exactjson.Object{}).
			Optional(),
	}
}

func (Contact) Edges() []ent.Edge {
	return []ent.Edge{
		// The anonymous devices seen as this person. A Visitor may belong to no
		// Contact before Identify; once bound, one Contact owns many Visitors.
		edge.To("visitors", Visitor.Type),
		// The User the Contact is of (ADR 0231): the foreign key refuses the User's deletion while the
		// Contact exists.
		edge.From("user", User.Type).
			Ref("contacts").
			Field("user_id").
			Unique(),
		// A deleted Connection is discarded, and its row goes only with the Workspace, after the Contacts.
		edge.To("email_verified_connection", Connection.Type).Field("email_verified_connection_id").Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// Its Telegram chats and the Start tokens issued for it die with it.
		edge.To("bindings", Binding.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("start_tokens", StartToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The dates it holds, by their keys (ContactDate): derived from its row, they die with it.
		edge.To("dates", ContactDate.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Its first and its last Source (ContactSource): found from its Events, they die with it.
		edge.To("sources", ContactSource.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Presence-only labels (GLOSSARY: Tag), many-to-many via contact_tags.
		edge.To("tags", Tag.Type).
			Through("contact_tags", ContactTag.Type),
		// The Contact's Events. The FK is nullable and SET NULL: an Event outlives its
		// Contact (GLOSSARY: Event), so deleting the Contact only unlinks them.
		edge.To("events", Event.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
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
		// At most one Contact of a User per Workspace (ADR 0231); the nulls of every other
		// Contact are distinct. It leads with user_id, which serves the User's foreign key.
		index.Fields("user_id", "workspace_id").Unique().
			StorageKey("contacts_user_id_workspace_id"),
		// A Workspace's Contacts created in a window of time: the reports of new people and the list's
		// filter by creation.
		index.Fields("workspace_id", "created_at", "id"),
		// The list sorted by email, a Contact without one last in both directions: one index for each,
		// since a scan of either backward puts the empty ones first. ent says which part descends and
		// not where its nulls go, which the migration's diff adds (internal/infra/devdb/nullslast.go).
		index.Fields("workspace_id", "email", "id"),
		index.Fields("workspace_id", "email", "id").
			StorageKey(contactindex.EmailDescending).
			Annotations(entsql.DescColumns("email", "id")),
		// The Contacts verified on the word of whoever vouched for a Connection, taken back in batches.
		index.Fields("workspace_id", "email_verified_connection_id", "id").
			StorageKey("contacts_workspace_id_email_verified_connection").
			Annotations(entsql.IndexWhere("email_verified_connection_id IS NOT NULL")),
		index.Fields("workspace_id").
			StorageKey("contacts_workspace_id_identified").
			Annotations(entsql.IndexWhere("email IS NOT NULL AND email <> ''")),
	}
}
