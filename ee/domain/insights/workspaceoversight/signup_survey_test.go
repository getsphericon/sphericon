package workspaceoversight_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTheSignupSurveyCountsEveryAnswerIncludingOtherTexts(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	got, err := c.StaffSignupSurveyCounts(t.Context())
	require.NoError(t, err)

	// Ann, Bob and Cara answered; every other fixture User is in no count.
	assert.EqualValues(t, 3, got.Responses)
	assert.Equal(t, []staffeeapi.StaffSignupRoleCount{
		{Choice: staffeeapi.SignupRoleDeveloper, Count: 2},
		{Choice: staffeeapi.SignupRoleOther, Count: 1},
	}, got.Role)
	assert.Equal(t, []staffeeapi.StaffSignupOtherTextCount{{Text: "Consultant", Count: 1}}, got.RoleOtherTexts)
	assert.Equal(t, []staffeeapi.StaffSignupCompanySizeCount{
		{Choice: staffeeapi.SignupCompanySize1150, Count: 1},
		{Choice: staffeeapi.SignupCompanySize210, Count: 1},
		{Choice: staffeeapi.SignupCompanySizeOther, Count: 1},
	}, got.CompanySize)
	assert.Equal(t, []staffeeapi.StaffSignupOtherTextCount{{Text: "Just me and a cat", Count: 1}}, got.CompanySizeOtherTexts)
	assert.Equal(t, []staffeeapi.StaffSignupGoalCount{
		{Choice: staffeeapi.SignupGoalContacts, Count: 1},
		{Choice: staffeeapi.SignupGoalExploring, Count: 1},
		{Choice: staffeeapi.SignupGoalOther, Count: 1},
	}, got.MainGoal)
	assert.Equal(t, []staffeeapi.StaffSignupOtherTextCount{{Text: "Moving from another tool", Count: 1}}, got.MainGoalOtherTexts)
	// Bob skipped the optional question: he is absent from its counts.
	assert.Equal(t, []staffeeapi.StaffSignupSourceCount{{Choice: staffeeapi.SignupSourceOther, Count: 2}}, got.HeardFrom)
	assert.Equal(t, []staffeeapi.StaffSignupOtherTextCount{{Text: "A newsletter", Count: 2}}, got.HeardFromOtherTexts)
}

func TestAUsersSignupSurveyAnswersAreShownToAStaffMember(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	got, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserId: testhelper.EID[staffeeapi.EntityId](fixtures.SurveyAnsweredAnnID)})
	require.NoError(t, err)

	assert.Equal(t, testhelper.EID[staffeeapi.EntityId](fixtures.SurveyAnsweredAnnID), got.UserId)
	assert.Equal(t, staffeeapi.SignupRoleDeveloper, got.Role)
	assert.Equal(t, staffeeapi.SignupCompanySize1150, got.CompanySize)
	assert.Equal(t, staffeeapi.SignupGoalContacts, got.MainGoal)
	assert.Equal(t, staffeeapi.SignupSourceOther, got.HeardFrom.Value)
	assert.Equal(t, "A newsletter", got.HeardFromOtherText.Value)
	assert.True(t, got.RoleOtherText.IsNull())
}

func TestASkippedOptionalQuestionIsAbsentFromAUsersAnswers(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	got, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserId: testhelper.EID[staffeeapi.EntityId](fixtures.SurveyAnsweredBobID)})
	require.NoError(t, err)

	assert.True(t, got.HeardFrom.IsNull())
}

func TestAUserWhoHasNotAnsweredTheSignupSurveyHasNoAnswers(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	for _, id := range []int64{fixtures.OwnerJohnID, fixtures.MemberMaryID} {
		_, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserId: testhelper.EID[staffeeapi.EntityId](id)})
		testhelper.StaffeeRefusal(t, err, http.StatusNotFound, "user %d", id)
	}
}

func TestTheSignupSurveyReadsNeedAStaffSession(t *testing.T) {
	h := newHarness(t)

	list := get(t, h.env.Server, "/staff/signup-survey")
	assert.Equal(t, http.StatusUnauthorized, list.Code)
	one := get(t, h.env.Server, "/staff/signup-survey/users/5600")
	assert.Equal(t, http.StatusUnauthorized, one.Code)
}

func TestTheSignupSurveyReadsAnswer404WithoutTheStaffLicense(t *testing.T) {
	h := newHarness(t, testhelper.WithoutLicense())

	list := get(t, h.env.Server, "/staff/signup-survey")
	assert.Equal(t, http.StatusNotFound, list.Code)
	one := get(t, h.env.Server, "/staff/signup-survey/users/5600")
	assert.Equal(t, http.StatusNotFound, one.Code)
}
