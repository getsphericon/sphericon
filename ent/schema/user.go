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

type User struct {
	ent.Schema
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "users"}}
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).
			NotEmpty(),
		field.String("email").
			GoType(emailaddress.Address("")).
			NotEmpty().
			Unique(),
		field.String("password_hash").
			Sensitive().
			Optional(),
		// When the user confirmed ownership of their email (nullable = unverified).
		// Login is gated on it (ADR 0030): a User without it is an Unverified User, deleted
		// by the prune job once it is stale and holds no Membership.
		field.Time("email_verified_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// When the User's address was proven to be theirs (ADR 0048): set by a Sign-in
		// provider's verified email (and, from the other flows, by a verify link, an
		// accepted Invitation and a confirmed email change). It differs from
		// email_verified_at, which an install that turned verification off sets at
		// registration without any proof; only a proven address may be linked silently.
		field.Time("email_proven_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// The generation of the User's sessions (ADR 0020): every session token
		// carries the value current at issuance, and a token whose value differs is
		// rejected. Bumping it ends every session of the User at once.
		field.Int64("session_epoch").
			Default(0),
		// When a public sign-up (password or Sign-in provider) marked the User as owing the
		// Sign-up survey, with the survey on. Nil is not due: an Invitation, create-owner,
		// join-domain admission, a pre-existing User, or the survey already answered. The
		// submit clears it in the transaction that creates the SignupSurveyResponse.
		field.Time("signup_survey_due_at").
			Annotations(Attribute("when the survey is next offered; answering clears it")).
			Optional().
			Nillable(),
		// The User time zone (ADR 0068): the IANA name the app shows the User's times in and the
		// User's mail prints its dates in. NULL follows the browser in the app and reads as UTC
		// in mail. Reports never read it: they count in the Workspace time zone (ADR 0057). The
		// name is checked against the zone database by internal/accounts.
		field.String("timezone").
			Optional().
			Nillable().
			NotEmpty(),
		// The User's Regional format: the BCP 47 tag, with its region, the app shows the User's
		// dates, times and numbers in (`en-GB`, `de-DE`). NULL follows the Instance's language.
		// It never changes the language of the UI and is not the Contact locale. The tag is
		// checked for form, in its canonical spelling, by internal/accounts.
		field.String("regional_format").
			Optional().
			Nillable().
			NotEmpty(),
		// The User's place in the service feed of Users (ADR 0062): a position that only grows,
		// taken whenever the User is created, renamed, changes email or verification, makes a
		// new decision on the mailings consent item or that item's mark moves. 0 until the first
		// change. A deletion takes its position on the User's tombstone (UserTombstone). Set only
		// by internal/userfeed.
		field.Int64("feed_position").
			Default(0),
		// The id of the Join link an Unverified User signed up from (ADR 0317), nil for none. It names
		// no row by a key: a snapshot, kept after the link is revoked or replaced, so that the step that
		// verifies the address knows the person came by a link that has ended and admits nobody
		// (joinlinks.ErrJoinLinkNotFound) instead of reading them as having come by none. It is cleared
		// when the address is verified.
		field.Int64("pending_join_link_id").
			Annotations(NoKey{Reason: "a snapshot: it outlives the link it names, whose revocation or replacement is what the verification step must see"}).
			Optional().
			Nillable(),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		// The feed pages by (feed_position, id).
		index.Fields("feed_position", "id"),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("organization_roles", OrganizationRole.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// An Organization token outlives the User who made it (ADR 0412).
		edge.To("organization_oauth_codes", OrganizationOAuthCode.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("organization_tokens", OrganizationToken.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("memberships", Membership.Type),
		// The Internal Contacts that stand for the User (ADR 0231): the foreign key refuses the
		// User's deletion while one exists, so each is erased first.
		edge.To("internal_contacts", Contact.Type).
			Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("sent_invitations", Invitation.Type),
		edge.To("created_join_links", JoinLink.Type),
		// The User's Second factor and Recovery codes go with the User (ADR 0020).
		edge.To("second_factor", SecondFactor.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("email_change_recoveries", EmailChangeRecovery.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("recovery_codes", RecoveryCode.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("passkeys", Passkey.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("identities", UserIdentity.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("signup_survey_response", SignupSurveyResponse.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A User's Consent records go with the User (ADR 0062, 0050).
		edge.To("consent_records", ConsentRecord.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
