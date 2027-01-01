package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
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

// The fixture Instance asks the Sign-up survey: its Mode does, and the test license carries `staff`.

func surveyDue(t *testing.T, c *siteapi.Client) bool {
	t.Helper()
	me, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)
	return me.SignupSurveyDue
}

// surveyAnswers are the stored answers of one User: a nil is a question skipped, or a text not kept.
type surveyAnswers struct {
	Role             signupsurvey.Role
	RoleOther        *string
	CompanySize      signupsurvey.CompanySize
	CompanySizeOther *string
	MainGoal         signupsurvey.MainGoal
	MainGoalOther    *string
	HeardFrom        *signupsurvey.HeardFrom
	HeardFromOther   *string
	RecommendedBy    *string
}

func surveyAnswersOf(t *testing.T, env *testhelper.TestEnv, userID int64) []surveyAnswers {
	t.Helper()
	rows, err := env.DB.SignupSurveyResponse.Query().Where(signupsurveyresponse.UserID(userID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.SignupSurveyResponse, _ int) surveyAnswers {
		return surveyAnswers{
			row.Role, row.RoleOtherText, row.CompanySize, row.CompanySizeOtherText, row.MainGoal, row.MainGoalOtherText,
			row.HeardFrom, row.HeardFromOtherText, row.RecommendedBy,
		}
	})
}

// surveyForm is the Sign-up survey with its three required questions answered.
func surveyForm() *siteapi.SiteSignupSurveyInput {
	return &siteapi.SiteSignupSurveyInput{
		Role:        siteapi.SignupRoleMarketer,
		CompanySize: siteapi.SignupCompanySize210,
		MainGoal:    siteapi.SignupGoalBroadcasts,
	}
}

// What each form means once stored. The form sends every field it holds (ADR 0206): a skipped question as
// null, the texts of the choices that are not `other` as typed. The contract counts characters, and é
// takes two bytes. Dan owes the survey, and one answer ends that.
func TestSignupSurveyStoresTheAnswersAsTheyMean(t *testing.T) {
	longest := strings.Repeat("é", 100)
	required := surveyAnswers{Role: signupsurvey.Marketer, CompanySize: signupsurvey.Size2To10, MainGoal: signupsurvey.Broadcasts}
	with := func(edit func(*surveyAnswers)) surveyAnswers {
		answers := required
		edit(&answers)
		return answers
	}
	for name, survey := range map[string]struct {
		edit   func(*siteapi.SiteSignupSurveyInput)
		stored surveyAnswers
	}{
		"the optional question left out": {func(*siteapi.SiteSignupSurveyInput) {}, required},
		"a text for the choice other": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceOther)
				form.HeardFromOther = siteapi.NewOptString("a podcast")
			},
			with(func(a *surveyAnswers) {
				a.HeardFrom, a.HeardFromOther = new(signupsurvey.OtherSource), new("a podcast")
			}),
		},
		"spaces around a text, and texts of choices not made": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.Role, form.RoleOther = siteapi.SignupRoleOther, siteapi.NewOptString("  Designer ")
				form.CompanySizeOther = siteapi.NewOptString("typed before another choice")
				form.MainGoalOther = siteapi.NewOptString("")
				form.HeardFrom.SetToNull()
				form.HeardFromOther = siteapi.NewOptString("")
			},
			with(func(a *surveyAnswers) { a.Role, a.RoleOther = signupsurvey.OtherRole, new("Designer") }),
		},
		"a blank text for the choice other": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.Role, form.RoleOther = siteapi.SignupRoleOther, siteapi.NewOptString("   ")
			},
			with(func(a *surveyAnswers) { a.Role = signupsurvey.OtherRole }),
		},
		"texts of the greatest length in another alphabet": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.Role, form.RoleOther = siteapi.SignupRoleOther, siteapi.NewOptString(longest)
				form.CompanySize, form.CompanySizeOther = siteapi.SignupCompanySizeOther, siteapi.NewOptString(longest)
				form.MainGoal, form.MainGoalOther = siteapi.SignupGoalOther, siteapi.NewOptString(longest)
				form.HeardFrom, form.HeardFromOther = siteapi.NewOptNilSignupSource(siteapi.SignupSourceOther), siteapi.NewOptString(longest)
			},
			surveyAnswers{
				Role: signupsurvey.OtherRole, RoleOther: &longest, CompanySize: signupsurvey.OtherSize, CompanySizeOther: &longest,
				MainGoal: signupsurvey.OtherGoal, MainGoalOther: &longest, HeardFrom: new(signupsurvey.OtherSource), HeardFromOther: &longest,
			},
		},
		"who recommended it, with spaces around": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceRecommendation)
				form.RecommendedBy = siteapi.NewOptString("  Grace Hopper ")
			},
			with(func(a *surveyAnswers) {
				a.HeardFrom, a.RecommendedBy = new(signupsurvey.Recommendation), new("Grace Hopper")
			}),
		},
		"a recommender of the greatest length in another alphabet": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceRecommendation)
				form.RecommendedBy = siteapi.NewOptString(longest)
			},
			with(func(a *surveyAnswers) { a.HeardFrom, a.RecommendedBy = new(signupsurvey.Recommendation), &longest }),
		},
		"a recommendation by nobody named": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceRecommendation)
				form.RecommendedBy = siteapi.NewOptString("   ")
			},
			with(func(a *surveyAnswers) { a.HeardFrom = new(signupsurvey.Recommendation) }),
		},
		"a recommender without the recommendation": {
			func(form *siteapi.SiteSignupSurveyInput) {
				form.HeardFrom = siteapi.NewOptNilSignupSource(siteapi.SignupSourceSearch)
				form.RecommendedBy = siteapi.NewOptString("Grace Hopper")
			},
			with(func(a *surveyAnswers) { a.HeardFrom = new(signupsurvey.Search) }),
		},
		"a recommender with the question skipped": {
			func(form *siteapi.SiteSignupSurveyInput) { form.RecommendedBy = siteapi.NewOptString("Grace Hopper") }, required,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := surveyForm()
			survey.edit(form)

			err := env.SiteActor(t, fixtures.SurveyDueDanEmail).SiteSignUpSurveyAnswersCreate(t.Context(), form)

			require.NoError(t, err)
			stored := surveyAnswersOf(t, env, fixtures.SurveyDueDanID)
			assert.Equal(t, []surveyAnswers{survey.stored}, stored)
			dan := env.User(t, fixtures.SurveyDueDanID)
			assert.Nil(t, dan.SignupSurveyDueAt)
		})
	}
}

func TestSignupSurveyIsRefusedWhenNotOwed(t *testing.T) {
	ann := surveyAnswers{
		Role: signupsurvey.Developer, CompanySize: signupsurvey.Size11To50, MainGoal: signupsurvey.Contacts,
		HeardFrom: new(signupsurvey.Recommendation), RecommendedBy: new("A colleague"),
	}
	for name, person := range map[string]struct {
		opts   []testhelper.Option
		userID int64
		email  string
		stored []surveyAnswers
	}{
		"by a User who answered":                {nil, fixtures.SurveyAnsweredAnnID, fixtures.SurveyAnsweredAnnEmail, []surveyAnswers{ann}},
		"on an Instance that asks it no longer": {[]testhelper.Option{testhelper.WithMode(config.ModeSelfHosted)}, fixtures.SurveyDueDanID, fixtures.SurveyDueDanEmail, []surveyAnswers{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, person.opts...)

			err := env.SiteActor(t, person.email).SiteSignUpSurveyAnswersCreate(t.Context(), surveyForm())

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			stored := surveyAnswersOf(t, env, person.userID)
			assert.Equal(t, person.stored, stored)
		})
	}
}

// A User owes the survey while the mark of their Sign-up stands and the Instance asks it.
func TestSignupSurveyIsDueToAMarkedUserWhileTheInstanceAsks(t *testing.T) {
	selfHosted, unlicensed := []testhelper.Option{testhelper.WithMode(config.ModeSelfHosted)}, []testhelper.Option{testhelper.WithoutLicense()}
	for name, person := range map[string]struct {
		opts  []testhelper.Option
		email string
		due   bool
	}{
		"who has not answered":                             {nil, fixtures.SurveyDueDanEmail, true},
		"who has not answered, on a selfhosted Instance":   {selfHosted, fixtures.SurveyDueDanEmail, false},
		"who has not answered, on one without the license": {unlicensed, fixtures.SurveyDueDanEmail, false},
		"who answered": {nil, fixtures.SurveyAnsweredAnnEmail, false},
		"who was there before the Instance asked": {nil, fixtures.MemberMaryEmail, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, person.opts...)

			due := surveyDue(t, env.SiteActor(t, person.email))

			assert.Equal(t, person.due, due)
		})
	}
}

// The mark is set at the Sign-up, and the verification link leaves it
// (TestVerifyLinkInAnotherBrowserMakesThePasswordSentThereLive).
func TestSignupSurveyIsOwedByWhoSignsUpOnAnInstanceThatAsks(t *testing.T) {
	for name, instance := range map[string]struct {
		opts []testhelper.Option
		owed bool
	}{
		"in the saas Mode":          {nil, true},
		"in the saas Mode, no gate": {[]testhelper.Option{testhelper.WithConfig(verificationOff)}, true},
		"in the selfhosted Mode":    {[]testhelper.Option{testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen()}, false},
		"without the staff license": {[]testhelper.Option{testhelper.WithoutLicense()}, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, instance.opts...)
			form := fakeSignUpForm(gofakeit.New(1))
			form.Email = "grace@example.com"

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			require.NoError(t, err)
			grace := userByEmail(t, env, "grace@example.com")
			assert.Equal(t, instance.owed, grace.SignupSurveyDueAt != nil)
		})
	}
}

// Ulla owed the survey of her own Sign-up until the Invitation completed it.
func TestSignupSurveyIsNeverAskedOfAnInvitedUser(t *testing.T) {
	env := testhelper.Setup(t)
	for name, invited := range map[string]struct{ token, email string }{
		"new":        {fixtures.InvitationAcmeSurveyToken, fixtures.InvitationAcmeSurveyEmail},
		"Unverified": {fixtures.InvitationSignetUllaToken, fixtures.SignetUnverifiedUllaEmail},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeInvitedAccountForm(gofakeit.New(1))
			params := siteapi.SitePublicInvitationsAcceptParams{Token: invited.token}

			err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), form, params)

			require.NoError(t, err)
			member := userByEmail(t, env, invited.email)
			assert.NotNil(t, member.EmailVerifiedAt)
			assert.Nil(t, member.SignupSurveyDueAt)
		})
	}
}

func TestSignupSurveyIsNeverAskedOfTheFirstOwnerTheOperatorMakes(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: CreateOwner is the operation under test: the survey is never asked of the Owner it makes
	_, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "ada@example.com", Name: "Ada Lovelace"})

	require.NoError(t, err)
	ada := userByEmail(t, env, "ada@example.com")
	assert.Nil(t, ada.SignupSurveyDueAt)
}

func TestDeletingTheAccountRemovesTheAnswersOfItsSurvey(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	ann := env.SiteWithToken(t, env.SiteToken(t, fixtures.SurveyAnsweredAnnEmail, withFreshProof(signinStep)))

	_, err := ann.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	stored := surveyAnswersOf(t, env, fixtures.SurveyAnsweredAnnID)
	assert.Empty(t, stored)
}
