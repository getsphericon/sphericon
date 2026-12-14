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

// SendingDomain is a workspace-scoped, sphericon-authenticated sending identity
// (ADR 0010). sphericon signs outbound mail itself: it generates a per-domain DKIM
// keypair, the user publishes one <selector>._domainkey TXT, and the same
// verified domain works across every transport (smtp/ses/…) with no
// re-verification when the Integration changes. Distinct from a Sending source
// (the unsubscribe consent scope) despite the similar name.
//
// Verification is kept as moments, not a flag a job flips: verified_at is when the domain
// most recently became verified, verification_lost_at when a re-check found the DKIM DNS gone
// (nil again once it is verified anew). A domain is verified while verified_at is set and
// verification_lost_at is not (sendingdomains.IsVerified). The private key is stored Tink-encrypted; the public key is
// the TXT value and is safe to expose.
type SendingDomain struct {
	ent.Schema
}

func (SendingDomain) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sending_domains"},
		Audited{Action: "sending_domain", NameField: "domain"},
	}
}

func (SendingDomain) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "sending_domains"}, DiscardMixin{}}
}

func (SendingDomain) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The authenticated domain, e.g. "mail.acme.com".
		field.String("domain").
			NotEmpty(),
		// DKIM selector; the DNS record is "<dkim_selector>._domainkey.<domain>".
		field.String("dkim_selector").
			NotEmpty(),
		// Tink-encrypted PKCS#8 PEM private key (internal/kernel/secrets.Cipher).
		field.String("dkim_private_key_encrypted").
			Sensitive().
			Annotations(Sensitive{}),
		// The DKIM TXT value ("v=DKIM1; k=rsa; p=<base64 DER>"); safe to expose.
		field.String("dkim_public_key").
			NotEmpty(),
		// When the DKIM DNS was most recently checked (nil = never checked yet).
		field.Time("last_checked_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When the domain most recently became verified (nil = never verified). Kept after a
		// loss, so it is the history of verified.
		field.Time("verified_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// When a re-check most recently found the verified DKIM DNS gone (nil = not lost: never
		// verified, or verified again since).
		field.Time("verification_lost_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// The default Reply-To of the domain's mail (ADR 0257), a bare address in Email case: every
		// email from the domain carries it unless the message names its own (nil = none). It is no
		// part of the verification moments.
		field.String("default_reply_to").
			GoType(emailaddress.Address("")).
			Optional().
			Nillable(),
		// When a DMARC lookup most recently got an answer, the record found or not (nil = none has:
		// never run, or every lookup failed). Until then nothing is known of the domain's DMARC.
		field.Time("dmarc_checked_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When a lookup first found the domain's DMARC record published, at the domain or a parent of
		// it (the DNS tree walk of RFC 9989) (nil = the last lookup found none, or none has answered).
		// It is the bulk-ready signal of ADR 0012 and never gates sending.
		field.Time("dmarc_found_at").
			Annotations(Attribute(reasonFoundRun)).
			Optional().
			Nillable(),
	}
}

func (SendingDomain) Edges() []ent.Edge {
	return []ent.Edge{
		// The envelopes its checks read at each Integration (ADR 0184) die with it.
		edge.To("envelopes", SendingDomainEnvelope.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (SendingDomain) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Sending domain list (ADR 0222): the keyset page newest first over (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		// One kept row per (workspace, domain): an archived row does not hold the name
		// (ADR 0049). A migration that adds it builds it CONCURRENTLY (ADR 0033).
		index.Fields("workspace_id", "domain").
			Unique().
			Annotations(entsql.IndexWhere("discarded_at IS NULL")),
		// Lets the periodic re-check job find the least-recently-checked rows.
		index.Fields("last_checked_at"),
	}
}
