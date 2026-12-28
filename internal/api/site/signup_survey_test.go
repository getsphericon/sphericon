package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupsurveyresponse"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupsurvey"
)

const surveyEmail = fixtures.InvitationAcmeSurveyEmail

// surveyOn is an Instance that asks the Sign-up survey (the switch and the `staff` license the
// test license carries) and has no email verification gate, so a Sign-up is a whole sign-up.
func surveyOn(t *testing.T, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	on := testhelper.WithConfig(func(c *config.Config) {
		c.SignupSurvey = true
		c.RequireEmailVerification = false
	})
	return testhelper.Setup(t, append([]testhelper.Option{on}, opts...)...)
}

func signUpForSurvey(t *testing.T, env *testhelper.TestEnv) *siteapi.Client {
	t.Helper()
	// test writes: the sign-up is the operation under test: every caller asserts the survey it owes
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(),
		&siteapi.SiteSignUpInput{Name: "Newcomer", Email: surveyEmail, Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()})
	require.NoError(t, err)
	return env.SiteActor(t, surveyEmail)
}

func surveyDue(t *testing.T, c *siteapi.Client) bool {
	t.Helper()
	me, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)
	return me.SignupSurveyDue
}

func validAnswers() *siteapi.SiteSignupSurveyInput {
	return &siteapi.SiteSignupSurveyInput{
		Role:        siteapi.SignupRoleMarketer,
		CompanySize: siteapi.SignupCompanySize210,
		MainGoal:    siteapi.SignupGoalBroadcasts,
	}
}

func submitSurvey(t *testing.T, c *siteapi.Client, in *siteapi.SiteSignupSurveyInput) error {
	t.Helper()
	// test writes: the survey submit is the operation under test: every caller asserts the answers it stores or refuses
	return c.SiteSignUpSurveyAnswersCreate(t.Context(), in)
}

func responseOf(t *testing.T, env *testhelper.TestEnv, email string) *ent.SignupSurveyResponse {
	t.Helper()
	u := userByEmail(t, env, email)
	row, err := env.DB.SignupSurveyResponse.Query().Where(signupsurveyresponse.UserID(u.ID)).Only(t.Context())
	require.NoError(t, err)
	return row
}

func hasResponse(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	u := userByEmail(t, env, email)
	exists, err := env.DB.SignupSurveyResponse.Query().Where(signupsurveyresponse.UserID(u.ID)).Exist(t.Context())
	require.NoError(t, err)
	return exists
}

func TestAPasswordSignUpOwesTheSurveyUntilItIsSubmitted(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	dueAfterSignUp := surveyDue(t, newcomer)

	err := submitSurvey(t, newcomer, validAnswers())
	dueAfterSubmit := surveyDue(t, newcomer)

	assert.True(t, dueAfterSignUp)
	require.NoError(t, err)
	assert.False(t, dueAfterSubmit)
}

func TestSubmittingStoresTheAnswersOfTheUser(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	in := validAnswers()
	in.MainGoal = siteapi.SignupGoalExploring
	in.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceOther)
	in.HeardFromOther = siteapi.NewOptString("a podcast")

	err := submitSurvey(t, newcomer, in)
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, signupsurvey.Marketer, row.Role)
	assert.Equal(t, signupsurvey.Size2To10, row.CompanySize)
	assert.Equal(t, signupsurvey.Exploring, row.MainGoal)
	assert.Equal(t, signupsurvey.OtherSource, *row.HeardFrom)
	assert.Equal(t, "a podcast", *row.HeardFromOtherText)
}

func TestTheWhereDidYouHearAnswerIsOptional(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)

	err := submitSurvey(t, newcomer, validAnswers())
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Nil(t, row.HeardFrom)
}

// The form sends every field it holds (ADR 0206): a skipped question as null, the texts of the
// choices that are not `other` as typed.
func TestTheFormsAnswersAreStoredAsTheyMean(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	in := validAnswers()
	in.Role = siteapi.SignupRoleOther
	in.RoleOther = siteapi.NewOptString("  Designer ")
	in.CompanySizeOther = siteapi.NewOptString("typed before another choice")
	in.MainGoalOther = siteapi.NewOptString("")
	in.HeardFrom.SetToNull()
	in.HeardFromOther = siteapi.NewOptString("")

	err := submitSurvey(t, newcomer, in)
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, signupsurvey.OtherRole, row.Role)
	assert.Equal(t, "Designer", *row.RoleOtherText)
	assert.Nil(t, row.CompanySizeOtherText)
	assert.Nil(t, row.MainGoalOtherText)
	assert.Nil(t, row.HeardFrom)
	assert.Nil(t, row.HeardFromOtherText)
}

func TestASecondSubmitIsRefusedAndKeepsTheFirstAnswers(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	first := submitSurvey(t, newcomer, validAnswers())
	require.NoError(t, first)
	again := validAnswers()
	again.Role = siteapi.SignupRoleFounder

	err := submitSurvey(t, newcomer, again)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, signupsurvey.Marketer, row.Role)
}

func TestAUserWhoAnsweredIsNeverDueAndCannotSubmitAgain(t *testing.T) {
	env := surveyOn(t)
	ann := env.SiteActor(t, fixtures.SurveyAnsweredAnnEmail)

	due := surveyDue(t, ann)
	err := submitSurvey(t, ann, validAnswers())

	assert.False(t, due)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestAnInstanceInTheSelfHostedModeNeverAsks(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	newcomer := signUpForSurvey(t, env)

	due := surveyDue(t, newcomer)
	err := submitSurvey(t, newcomer, validAnswers())

	assert.False(t, due)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestAnInstanceWithoutTheStaffLicenseNeverAsks(t *testing.T) {
	env := surveyOn(t, testhelper.WithoutLicense())
	newcomer := signUpForSurvey(t, env)

	due := surveyDue(t, newcomer)

	assert.False(t, due)
}

func TestAUserWhoVerifiesTheirAddressOwesTheSurveyToo(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", formPassword)

	due := surveyDue(t, env.SiteActor(t, "grace@example.com"))

	assert.True(t, due)
}

func TestAnInvitedUserIsNeverAsked(t *testing.T) {
	env := surveyOn(t)
	token := fixtures.InvitationAcmeSurveyToken
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)

	due := surveyDue(t, env.SiteActor(t, surveyEmail))

	assert.False(t, due)
}

func TestTheFirstOwnerMadeByTheOperatorIsNeverAsked(t *testing.T) {
	env := surveyOn(t)
	// test writes: CreateOwner is the operation under test: the survey is never asked of the Owner it makes
	_, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), signup.CreateOwnerInput{Email: surveyEmail, Name: "Ada Lovelace"})
	require.NoError(t, err)

	due := surveyDue(t, env.SiteActor(t, surveyEmail))

	assert.False(t, due)
}

func TestAUserThatExistedBeforeTheSwitchIsNeverAsked(t *testing.T) {
	env := surveyOn(t)

	due := surveyDue(t, env.SiteActor(t, fixtures.MemberMaryEmail))

	assert.False(t, due)
}

func TestASubmitOutsideTheContractStoresNothingAndKeepsTheSurveyDue(t *testing.T) {
	cases := map[string]*siteapi.SiteSignupSurveyInput{
		"missing role":         {CompanySize: siteapi.SignupCompanySize210, MainGoal: siteapi.SignupGoalTracking},
		"unknown company size": {Role: siteapi.SignupRoleFounder, CompanySize: "huge", MainGoal: siteapi.SignupGoalTracking},
		"missing goal":         {Role: siteapi.SignupRoleFounder, CompanySize: siteapi.SignupCompanySize210},
		"unknown source": {
			Role: siteapi.SignupRoleFounder, CompanySize: siteapi.SignupCompanySize210, MainGoal: siteapi.SignupGoalTracking,
			HeardFrom: siteapi.NewOptNilSignupSource("tv"),
		},
		"over-long other": {
			Role: siteapi.SignupRoleOther, RoleOther: siteapi.NewOptString(strings.Repeat("x", 101)),
			CompanySize: siteapi.SignupCompanySize210, MainGoal: siteapi.SignupGoalTracking,
		},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			env := surveyOn(t)
			newcomer := signUpForSurvey(t, env)

			err := newcomer.SiteSignUpSurveyAnswersCreate(t.Context(), in)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			answered := hasResponse(t, env, surveyEmail)
			assert.False(t, answered)
			due := surveyDue(t, newcomer)
			assert.True(t, due)
		})
	}
}

func TestAnOtherTextWithoutItsOtherChoiceIsNotStored(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	in := validAnswers()
	in.RoleOther = siteapi.NewOptString("something")

	err := submitSurvey(t, newcomer, in)
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, signupsurvey.Marketer, row.Role)
	assert.Nil(t, row.RoleOtherText)
}

func TestDeletingTheUserRemovesTheirSurveyAnswers(t *testing.T) {
	env := surveyOn(t)
	ann := env.SiteActor(t, fixtures.SurveyAnsweredAnnEmail)

	err := deleteUser(t, env, ann, &deleteUserInput{
		Email:           fixtures.SurveyAnsweredAnnEmail,
		CurrentPassword: siteapi.NewOptString("password"),
	})

	require.NoError(t, err)
	left, err := env.DB.SignupSurveyResponse.Get(t.Context(), fixtures.AnnSurveyResponseID)
	assert.Nil(t, left)
	assert.True(t, ent.IsNotFound(err))
}

func TestAnUnverifiedUserWhoAcceptsAnInvitationIsNeverAsked(t *testing.T) {
	env := testhelper.Setup(t)
	signUpLink(t, env, "Newcomer", surveyEmail)
	token := fixtures.InvitationAcmeSurveyToken

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})

	require.NoError(t, err)
	due := surveyDue(t, env.SiteActor(t, surveyEmail))
	assert.False(t, due)
}

func TestAMarkedUserIsDueOnlyWhileTheInstanceAsks(t *testing.T) {
	cases := map[string]struct {
		opts []testhelper.Option
		due  bool
	}{
		"the Mode is saas":       {due: true},
		"the Mode is selfhosted": {opts: []testhelper.Option{testhelper.WithMode(config.ModeSelfHosted)}, due: false},
		"the license is missing": {opts: []testhelper.Option{testhelper.WithoutLicense()}, due: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, c.opts...)

			due := surveyDue(t, env.SiteActor(t, fixtures.SurveyDueDanEmail))

			assert.Equal(t, c.due, due)
		})
	}
}

func TestASubmitIsRefusedWhenTheInstanceNoLongerAsks(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	dan := env.SiteActor(t, fixtures.SurveyDueDanEmail)

	err := submitSurvey(t, dan, validAnswers())

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	answered := hasResponse(t, env, fixtures.SurveyDueDanEmail)
	assert.False(t, answered)
}

func TestABlankOtherTextIsNone(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	in := validAnswers()
	in.Role = siteapi.SignupRoleOther
	in.RoleOther = siteapi.NewOptString("   ")

	err := submitSurvey(t, newcomer, in)
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, signupsurvey.OtherRole, row.Role)
	assert.Nil(t, row.RoleOtherText)
}

func TestWhoRecommendedIsStoredTrimmedWithTheRecommendation(t *testing.T) {
	cases := map[string]struct {
		typed  string
		stored *string
	}{
		"a text":       {typed: "  Grace Hopper ", stored: new("Grace Hopper")},
		"a blank text": {typed: "   ", stored: nil},
		"the greatest length in another alphabet": {typed: strings.Repeat("я", 100), stored: new(strings.Repeat("я", 100))},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := surveyOn(t)
			newcomer := signUpForSurvey(t, env)
			in := validAnswers()
			in.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceRecommendation)
			in.RecommendedBy = siteapi.NewOptString(c.typed)

			err := submitSurvey(t, newcomer, in)
			require.NoError(t, err)

			row := responseOf(t, env, surveyEmail)
			assert.Equal(t, signupsurvey.Recommendation, *row.HeardFrom)
			assert.Equal(t, c.stored, row.RecommendedBy)
		})
	}
}

func TestWhoRecommendedIsNotStoredWithoutTheRecommendation(t *testing.T) {
	cases := map[string]siteapi.OptNilSignupSource{
		"another choice":       siteapi.NewOptNilSignupSource(siteapi.SignupSourceSearch),
		"the question skipped": {},
	}
	for name, heardFrom := range cases {
		t.Run(name, func(t *testing.T) {
			env := surveyOn(t)
			newcomer := signUpForSurvey(t, env)
			in := validAnswers()
			in.HeardFrom = heardFrom
			in.RecommendedBy = siteapi.NewOptString("Grace Hopper")

			err := submitSurvey(t, newcomer, in)
			require.NoError(t, err)

			row := responseOf(t, env, surveyEmail)
			assert.Nil(t, row.RecommendedBy)
		})
	}
}

// The contract counts characters, and a Cyrillic letter takes two bytes.
func TestTextsOfTheGreatestLengthInAnotherAlphabetAreStored(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	longest := strings.Repeat("я", 100)
	other := validAnswers()
	other.Role = siteapi.SignupRoleOther
	other.RoleOther = siteapi.NewOptString(longest)
	other.CompanySize = siteapi.SignupCompanySizeOther
	other.CompanySizeOther = siteapi.NewOptString(longest)
	other.MainGoal = siteapi.SignupGoalOther
	other.MainGoalOther = siteapi.NewOptString(longest)
	other.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceOther)
	other.HeardFromOther = siteapi.NewOptString(longest)

	err := submitSurvey(t, newcomer, other)
	require.NoError(t, err)

	row := responseOf(t, env, surveyEmail)
	assert.Equal(t, &longest, row.RoleOtherText)
	assert.Equal(t, &longest, row.CompanySizeOtherText)
	assert.Equal(t, &longest, row.MainGoalOtherText)
	assert.Equal(t, &longest, row.HeardFromOtherText)
}

func TestAnOverLongRecommenderIsRefusedOnItsField(t *testing.T) {
	env := surveyOn(t)
	newcomer := signUpForSurvey(t, env)
	in := validAnswers()
	in.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceRecommendation)
	in.RecommendedBy = siteapi.NewOptString(strings.Repeat("x", 101))

	err := submitSurvey(t, newcomer, in)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "recommendedBy")
	answered := hasResponse(t, env, surveyEmail)
	assert.False(t, answered)
}
