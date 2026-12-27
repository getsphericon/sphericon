package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/signupsurveyresponsebounds"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupsurvey"
)

// SignupSurveyResponse is one User's answers to the Sign-up survey: one row per User, created
// when the survey is submitted and removed with the User (the foreign key cascades, ADR 0050).
// It belongs to a User, not a Workspace, so it has no scoped wrapper; only
// internal/signupsurvey writes it. Each question has an `other` choice with a short text.
// heard_from is optional (null when it was skipped); the other answers are required. Its
// `recommendation` choice has an optional short text of its own.
type SignupSurveyResponse struct {
	ent.Schema
}

func (SignupSurveyResponse) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "signup_survey_responses"},
	}
}

func (SignupSurveyResponse) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (SignupSurveyResponse) Fields() []ent.Field {
	// The texts are capped in characters, as the contract counts them: MaxLen counts bytes.
	return []ent.Field{
		field.Int64("user_id").
			Immutable().
			Unique(),
		field.Enum("role").
			GoType(signupsurvey.Role("")).
			Immutable(),
		field.String("role_other_text").
			MaxRuneLen(signupsurveyresponsebounds.SignupSurveyOtherMaxLength).
			SchemaType(varchar(signupsurveyresponsebounds.SignupSurveyOtherMaxLength)).
			Optional().
			Nillable().
			Immutable(),
		field.Enum("company_size").
			GoType(signupsurvey.CompanySize("")).
			Immutable(),
		field.String("company_size_other_text").
			MaxRuneLen(signupsurveyresponsebounds.SignupSurveyOtherMaxLength).
			SchemaType(varchar(signupsurveyresponsebounds.SignupSurveyOtherMaxLength)).
			Optional().
			Nillable().
			Immutable(),
		field.Enum("main_goal").
			GoType(signupsurvey.MainGoal("")).
			Immutable(),
		field.String("main_goal_other_text").
			MaxRuneLen(signupsurveyresponsebounds.SignupSurveyOtherMaxLength).
			SchemaType(varchar(signupsurveyresponsebounds.SignupSurveyOtherMaxLength)).
			Optional().
			Nillable().
			Immutable(),
		field.Enum("heard_from").
			GoType(signupsurvey.HeardFrom("")).
			Optional().
			Nillable().
			Immutable(),
		field.String("heard_from_other_text").
			MaxRuneLen(signupsurveyresponsebounds.SignupSurveyOtherMaxLength).
			SchemaType(varchar(signupsurveyresponsebounds.SignupSurveyOtherMaxLength)).
			Optional().
			Nillable().
			Immutable(),
		// Who recommended the product: only with heard_from `recommendation`, and optional there.
		field.String("recommended_by").
			MaxRuneLen(signupsurveyresponsebounds.SignupSurveyOtherMaxLength).
			SchemaType(varchar(signupsurveyresponsebounds.SignupSurveyOtherMaxLength)).
			Optional().
			Nillable().
			Immutable(),
	}
}

func (SignupSurveyResponse) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("signup_survey_response").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}
