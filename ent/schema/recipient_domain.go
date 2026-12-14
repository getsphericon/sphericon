package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/vocabulary/mailboxprovider"
)

// RecipientDomain is the domain part of the addresses delivery Events name, with its Mailbox
// provider (ADR 0185): who runs the domain's mail, read from its MX hosts by the lookup job of
// internal/domain/sending/mailboxproviders. It belongs to the Instance, not a Workspace (no
// Workspace edge, no scoped wrapper), and holds no person: a domain, its provider and when it was
// looked up.
type RecipientDomain struct {
	ent.Schema
}

func (RecipientDomain) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (RecipientDomain) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "recipient_domains"},
		entsql.WithUpsert(true),
	}
}

func (RecipientDomain) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The domain part of an Event's address as the Event stores it (lower case, after its
		// "@"), so a read joins an Event to its row on that text alone.
		field.String("domain").
			NotEmpty().
			Immutable().
			Unique(),
		// The Mailbox provider the domain's most preferred MX hosts name; null until the first
		// lookup that got an answer. The providers are mailboxprovider's, the one closed list.
		field.Enum("provider").
			GoType(mailboxprovider.Provider("")).
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When the job last looked the domain up, answered or not; null until it first has. The
		// job looks a domain up again by it.
		field.Time("looked_up_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
	}
}
