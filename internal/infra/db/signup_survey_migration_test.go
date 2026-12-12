package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupsurveyresponse"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSignupSurveyGoalMigrationKeepsTheEarlierAnswer(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "signup_survey_goals", "testdata/signup_survey_goals")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)
	require.NoError(t, err)

	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB)))
	converted, err := client.SignupSurveyResponse.Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, signupsurveyresponse.MainGoalOther, converted.MainGoal)
	assert.Equal(t, new("Moving from another tool"), converted.MainGoalOtherText)
	unchanged, err := client.SignupSurveyResponse.Get(ctx, 2)
	require.NoError(t, err)
	assert.Equal(t, signupsurveyresponse.MainGoalOther, unchanged.MainGoal)
	assert.Equal(t, new("Reporting"), unchanged.MainGoalOtherText)
}
