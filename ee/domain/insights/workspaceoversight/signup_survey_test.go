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

	// Ann, Bob and Cara are the only Users who answered (signup_survey_responses.yml), so each
	// count is exactly theirs.
	assert.Equal(t, int32(3), got.Responses)
	counted(t, got.Role, map[staffeeapi.SignupRole]int32{staffeeapi.SignupRoleDeveloper: 2, staffeeapi.SignupRoleOther: 1},
		func(c staffeeapi.StaffSignupRoleCount) (choice staffeeapi.SignupRole, count int32) {
			return c.Choice, c.Count
		})
	counted(t, got.RoleOtherTexts, map[string]int32{"Consultant": 1}, otherTextCount)
	counted(t, got.CompanySize, map[staffeeapi.SignupCompanySize]int32{
		staffeeapi.SignupCompanySize1150: 1, staffeeapi.SignupCompanySize210: 1, staffeeapi.SignupCompanySizeOther: 1,
	}, func(c staffeeapi.StaffSignupCompanySizeCount) (staffeeapi.SignupCompanySize, int32) {
		return c.Choice, c.Count
	})
	counted(t, got.CompanySizeOtherTexts, map[string]int32{"Just me and a cat": 1}, otherTextCount)
	counted(t, got.MainGoal, map[staffeeapi.SignupGoal]int32{
		staffeeapi.SignupGoalContacts: 1, staffeeapi.SignupGoalExploring: 1, staffeeapi.SignupGoalOther: 1,
	}, func(c staffeeapi.StaffSignupGoalCount) (staffeeapi.SignupGoal, int32) { return c.Choice, c.Count })
	counted(t, got.MainGoalOtherTexts, map[string]int32{"Moving from another tool": 1}, otherTextCount)
	// Bob skipped the optional question: only Ann and Cara answer it, both with "other", and Bob is not counted.
	counted(t, got.HeardFrom, map[staffeeapi.SignupSource]int32{staffeeapi.SignupSourceOther: 2},
		func(c staffeeapi.StaffSignupSourceCount) (staffeeapi.SignupSource, int32) { return c.Choice, c.Count })
	counted(t, got.HeardFromOtherTexts, map[string]int32{"A newsletter": 2}, otherTextCount)
}

func otherTextCount(c staffeeapi.StaffSignupOtherTextCount) (text string, count int32) {
	return c.Text, c.Count
}

// counted checks the listed counts are exactly want: a choice nobody made may be listed with zero, and is left out.
func counted[C any, K comparable](t *testing.T, got []C, want map[K]int32, key func(C) (K, int32)) {
	t.Helper()
	have := map[K]int32{}
	for _, c := range got {
		k, n := key(c)
		if n > 0 {
			have[k] = n
		}
	}
	assert.Equal(t, want, have)
}

func TestAUsersSignupSurveyAnswersAreShownToAStaffMember(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	got, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserID: testhelper.EID[staffeeapi.EntityID](fixtures.SurveyAnsweredAnnID)})
	require.NoError(t, err)

	assert.Equal(t, testhelper.EID[staffeeapi.EntityID](fixtures.SurveyAnsweredAnnID), got.UserID)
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

	got, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserID: testhelper.EID[staffeeapi.EntityID](fixtures.SurveyAnsweredBobID)})
	require.NoError(t, err)

	assert.True(t, got.HeardFrom.IsNull())
}

func TestAUserWhoHasNotAnsweredTheSignupSurveyHasNoAnswers(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	for _, id := range []int64{fixtures.OwnerJohnID, fixtures.MemberMaryID} {
		_, err := c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserID: testhelper.EID[staffeeapi.EntityID](id)})
		testhelper.StaffeeRefusal(t, err, http.StatusNotFound, "user %d", id)
	}
}

func TestTheSignupSurveyReadsNeedAStaffSession(t *testing.T) {
	h := newHarness(t)

	list := get(t, h.env.Server, "/staff/sign-up-survey")
	assert.Equal(t, http.StatusUnauthorized, list.Code)
	one := get(t, h.env.Server, "/staff/sign-up-survey/users/5600")
	assert.Equal(t, http.StatusUnauthorized, one.Code)
}

func TestTheSignupSurveyReadsAnswer404WithoutTheStaffLicense(t *testing.T) {
	h := newHarness(t, testhelper.WithoutLicense())

	list := get(t, h.env.Server, "/staff/sign-up-survey")
	assert.Equal(t, http.StatusNotFound, list.Code)
	one := get(t, h.env.Server, "/staff/sign-up-survey/users/5600")
	assert.Equal(t, http.StatusNotFound, one.Code)
}
