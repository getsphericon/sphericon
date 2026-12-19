package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// An Invitation that sets up an account asks the Sign-up items as the sign-up form does (ADR
// 0062); one accepted by an existing User asks nothing, since consent follows the User.

const inviteeAddress = fixtures.InvitationAcmeNewcomerEmail

func setUpAccountAnswering(t *testing.T, env *testhelper.TestEnv, token string, answers ...siteapi.SiteSignupItemAnswer) error {
	t.Helper()
	return acceptInvitation(t, env.SiteAnonymous(t), token, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString(formPassword), SignupItems: answers,
	})
}

// The form sends the name as typed (ADR 0206): the account has it without the spaces around it.
func TestAnInvitationSetsUpTheAccountWithTheNameWithoutTheSpacesAround(t *testing.T) {
	env := testhelper.Setup(t)

	err := acceptInvitation(t, env.SiteAnonymous(t), fixtures.InvitationAcmeNewcomerToken, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("  Newcomer "), Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)

	u := userByEmail(t, env, inviteeAddress)
	assert.Equal(t, "Newcomer", u.Name)
}

// No client of the harness answers for a request: an accept that carries no list of answers, omitted
// or empty, is refused and the Invitation stays pending.
func TestAnInvitationForANewAccountWithoutTheAnswersListIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken
	cases := map[string]string{
		"an omitted list": `{"name":"Newcomer","password":"` + formPassword + `"}`,
		"an empty list":   `{"name":"Newcomer","password":"` + formPassword + `","signupItems":[]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/invitations/"+token+"/accept", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			rec := env.Serve(req)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), "signupItems")
			exists := userExists(t, env, inviteeAddress)
			assert.False(t, exists)
		})
	}
}

func TestAnInvitationForANewAccountWithoutARequiredAcceptanceIsRefusedWithAFieldNamingIt(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := setUpAccountAnswering(t, env, token, newsUnticked, termsUnticked)

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string][]string{
		"/signupItems/1/accepted": {"accept the Terms of service to sign up"},
	}, testhelper.FieldDetails(problem.Errors))
	exists := userExists(t, env, inviteeAddress)
	assert.False(t, exists)
	_, err = env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	require.NoError(t, err, "the Invitation is still pending")
}

func TestAnInvitationForANewAccountWithTheAnswersCreatesTheMemberAndRecordsThemAsMadeOnTheInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := setUpAccountAnswering(t, env, token, termsTicked, newsUnticked)

	require.NoError(t, err)
	member := isMemberOfAcme(t, env, inviteeAddress)
	assert.True(t, member)
	newcomer := userByEmail(t, env, inviteeAddress)
	answers := currentAnswers(t, env, newcomer.ID)
	assert.Equal(t, []string{
		fixtures.ServiceTermsKey + ": accepted",
		fixtures.OperatorNewsKey + ": declined",
		fixtures.DataNoticeKey + ": shown",
	}, answers)
	sources := answerSources(t, env, newcomer.ID)
	assert.Equal(t, []consentdecision.Source{
		consentdecision.Invitation, consentdecision.Invitation, consentdecision.Invitation,
	}, sources)
}

func TestAnInvitationForANewAccountAnsweringAStaleVersionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := setUpAccountAnswering(t, env, token, itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsStaleLabel, true))

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/signupItems"}, lo.Keys(testhelper.FieldDetails(problem.Errors)))
	exists := userExists(t, env, inviteeAddress)
	assert.False(t, exists)
}

// The Invitation completes an Unverified User as it sets up a new one, so it asks the same.
func TestAnInvitationThatCompletesAnUnverifiedUserAsksTheSignupItems(t *testing.T) {
	env := testhelper.Setup(t)
	signUpLink(t, env, "Squatter", inviteeAddress)
	token := fixtures.InvitationAcmeNewcomerToken

	refused := setUpAccountAnswering(t, env, token, newsUnticked)
	accepted := setUpAccountAnswering(t, env, token, termsTicked)

	testhelper.SiteRefusal(t, refused, http.StatusBadRequest)
	require.NoError(t, accepted)
	member := isMemberOfAcme(t, env, inviteeAddress)
	assert.True(t, member)
	answers := currentAnswers(t, env, userByEmail(t, env, inviteeAddress).ID)
	assert.Equal(t, []string{
		fixtures.ServiceTermsKey + ": accepted",
		fixtures.DataNoticeKey + ": shown",
	}, answers)
}

// An existing User is asked nothing, whatever versions they accepted: consent follows the User.
func TestAnExistingUserAcceptsAnInvitationWithoutBeingAskedTheSignupItems(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeOscarToken
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	before := currentAnswers(t, env, fixtures.OutsiderOscarID)

	err := acceptInvitation(t, oscar, token, &siteapi.SiteAcceptInvitationInput{})

	require.NoError(t, err)
	member := isMemberOfAcme(t, env, fixtures.OutsiderOscarEmail)
	assert.True(t, member)
	after := currentAnswers(t, env, fixtures.OutsiderOscarID)
	assert.Equal(t, before, after)
}

func TestAJoinDomainAdmissionAsksNothing(t *testing.T) {
	env := testhelper.Setup(t)
	person := signUp(t, env, "person@elsewhere.example")
	enableAcmeJoin(t, env)
	before := currentAnswers(t, env, userByEmail(t, env, "person@elsewhere.example").ID)

	changeEmail(t, env, person.client, colleague.Email)

	requireDomainJoined(t, env, colleague.Email)
	after := currentAnswers(t, env, userByEmail(t, env, colleague.Email).ID)
	assert.Equal(t, before, after)
}

// answerSources is where each of the User's current answers was made.
func answerSources(t *testing.T, env *testhelper.TestEnv, userID int64) []consentdecision.Source {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userID)
	require.NoError(t, err)
	return lo.Map(records, func(r consentrecords.Record, _ int) consentdecision.Source { return r.Source })
}
