package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ConnectionSubscriber is an email address that the service of a Connection said is subscribed, and the
// Contact it said so of (ADR 0428). It is kept whether or not anybody vouches for the Connection's
// subscribers, so that the setting reaches the people already here, and is no consent of its own: the
// Confirmation of the address is.
type ConnectionSubscriber struct{ ent.Schema }

func (ConnectionSubscriber) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "connection_subscribers"}}
}

func (ConnectionSubscriber) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_subscribers"}}
}

func (ConnectionSubscriber) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		// The address the service named, which the Contact may have left since.
		field.String("email").GoType(emailaddress.Address("")).NotEmpty().Immutable(),
		// The service's own id of the record that last said so, which alone ends it by saying nothing any
		// more; empty for the answer to a form.
		field.String("record").Default(""),
		// The Contact the service last named with it.
		field.Int64("contact_id"),
		// The time of the newest click the app has read of the Contact in an email to the address, or of the
		// record in an email to the address it named before, null while there is none: only a later one is news.
		field.Time("email_proven_at").
			Optional().
			Nillable().
			Annotations(Attribute("which click was read; the Contact holds whether its address is verified")),
	}
}

func (ConnectionSubscriber) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("connection", Connection.Type).Field("connection_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("contact", Contact.Type).Field("contact_id").Unique().Required().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (ConnectionSubscriber) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "connection_id", "email").Unique(),
		// What a record said before of another address.
		index.Fields("workspace_id", "connection_id", "record"),
		// The batches that verify the subscribers of a Connection.
		index.Fields("workspace_id", "connection_id", "id"),
		// The Contact's foreign key, and who else vouches for an address.
		index.Fields("workspace_id", "contact_id"),
	}
}
