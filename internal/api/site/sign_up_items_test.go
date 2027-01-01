package site_test

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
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

// The Sign-up items on the password Sign-up (ADR 0062): the fixture items, a required acceptance,
// an optional consent and a notice, are in effect on the fixture Instance.

func itemAnswer(key string, version int32, accepted bool) siteapi.SiteSignupItemAnswer {
	return siteapi.SiteSignupItemAnswer{Key: siteapi.SignupItemKey(key), Version: version, Accepted: siteapi.NewOptBool(accepted)}
}

var (
	termsTicked   = itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsCurrentNumber, true)
	termsUnticked = itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsCurrentNumber, false)
	newsUnticked  = itemAnswer(fixtures.OperatorNewsKey, fixtures.OperatorNewsCurrentNumber, false)
)

func signUpAnswering(t *testing.T, env *testhelper.TestEnv, email string, answers ...siteapi.SiteSignupItemAnswer) error {
	t.Helper()
	// test writes: the sign-up with its item answers is the operation under test: every caller asserts the answers it records or the refusal naming the item
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(formPassword), SignupItems: answers,
	})
	return err
}

// currentAnswers is the User's current answers, each as its key and decision.
func currentAnswers(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userID)
	require.NoError(t, err)
	return lo.Map(records, func(r consentrecords.Record, _ int) string { return r.Key + ": " + string(r.Decision) })
}

func TestASignUpWithoutARequiredAcceptanceIsRefusedWithAFieldNamingIt(t *testing.T) {
	env := testhelper.Setup(t)

	err := signUpAnswering(t, env, "grace@example.com", newsUnticked, termsUnticked)

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{
		"signupItems[1].accepted": "tick this box to sign up",
	}, map[string]string(problem.Fields))
	assert.Equal(t, "tick this box to sign up", testhelper.SiteMessage(problem))
	exists := userExists(t, env, "grace@example.com")
	assert.False(t, exists)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestARefusedItemAndARefusedFieldAreNamedTogether(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: " ", Email: "grace@example.com", Password: siteapi.NewOptString(formPassword), SignupItems: []siteapi.SiteSignupItemAnswer{newsUnticked},
	})

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"name", "signupItems"}, slices.Sorted(maps.Keys(map[string]string(problem.Fields))))
	assert.Equal(t, "check the name and sign-up items", testhelper.SiteMessage(problem))
}

func TestASignUpWithOptionalConsentsLeftUntickedSucceedsAndRecordsEveryAnswer(t *testing.T) {
	env := testhelper.Setup(t)

	err := signUpAnswering(t, env, "grace@example.com", termsTicked, newsUnticked)

	require.NoError(t, err)
	grace := userByEmail(t, env, "grace@example.com")
	answers := currentAnswers(t, env, grace.ID)
	assert.Equal(t, []string{
		fixtures.ServiceTermsKey + ": accepted",
		fixtures.OperatorNewsKey + ": declined",
		fixtures.DataNoticeKey + ": shown",
	}, answers)
}

func TestAnUnknownItemOrAStaleVersionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	cases := map[string]siteapi.SiteSignupItemAnswer{
		"unknown item":  itemAnswer("no-such-item", fixtures.ServiceTermsCurrentNumber, true),
		"deleted item":  itemAnswer(fixtures.RetiredOffersKey, fixtures.RetiredOffersCurrentNumber, true),
		"stale version": itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsStaleNumber, true),
	}
	for name, wrong := range cases {
		t.Run(name, func(t *testing.T) {
			err := signUpAnswering(t, env, "grace@example.com", termsTicked, wrong)

			problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{"signupItems"}, lo.Keys(map[string]string(problem.Fields)))
			exists := userExists(t, env, "grace@example.com")
			assert.False(t, exists)
		})
	}
}

// The harness answers nothing for a request: a form that carries no answers, an omitted list or an
// empty one, is refused, as the server's own check of a required acceptance not answered at all.
func TestASignUpWithoutTheAnswersListIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	form := func(items []siteapi.SiteSignupItemAnswer) string {
		return testhelper.JSONOf(t, &siteapi.SiteSignUpInput{
			Name: "Grace Hopper", Email: "grace@example.com", Password: siteapi.NewOptString(formPassword), SignupItems: items,
		})
	}
	cases := map[string]string{
		"an omitted list": form(nil),
		"an empty list":   form([]siteapi.SiteSignupItemAnswer{}),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/sign-ups", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			rec := env.Serve(req)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), "signupItems")
			exists := userExists(t, env, "grace@example.com")
			assert.False(t, exists)
		})
	}
}

// The Instance before anyone signed up has no Sign-up item: a Sign-up asks nothing, sends no answers
// and records nothing.
func TestWithNoSignupItemsASignUpAsksNothingAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithFirstRun())

	err := signUpAnswering(t, env, "grace@example.com")

	require.NoError(t, err)
	grace := userByEmail(t, env, "grace@example.com")
	answers := currentAnswers(t, env, grace.ID)
	assert.Empty(t, answers)
}

// RetiredOffers is deleted: a Sign-up does not ask it and records nothing for it.
func TestADeletedItemIsNotAskedAndRecordsNothingOnASignUp(t *testing.T) {
	env := testhelper.Setup(t)

	err := signUpAnswering(t, env, "grace@example.com", termsTicked)

	require.NoError(t, err)
	grace := userByEmail(t, env, "grace@example.com")
	answers := currentAnswers(t, env, grace.ID)
	assert.Equal(t, []string{fixtures.ServiceTermsKey + ": accepted", fixtures.DataNoticeKey + ": shown"}, answers)
}

// The record keeps the client's address as the rate limiter resolves it (the rightmost entry our
// one proxy appended) and the user agent.
func TestARecordKeepsTheClientAddressAndUserAgent(t *testing.T) {
	env := testhelper.Setup(t)
	input := siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: "grace@example.com", Password: siteapi.NewOptString(formPassword),
		SignupItems: []siteapi.SiteSignupItemAnswer{termsTicked},
	}
	// The contract's own encoder leaves an unset optional field out, as a client does.
	body, err := input.MarshalJSON()
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/sign-ups", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "198.51.100.1, 203.0.113.7")
	req.Header.Set("User-Agent", "Grace's browser")
	rec := env.Serve(req)

	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userByEmail(t, env, "grace@example.com").ID)
	require.NoError(t, err)
	terms, ok := lo.Find(records, func(r consentrecords.Record) bool { return r.Key == fixtures.ServiceTermsKey })
	require.True(t, ok)
	assert.Equal(t, consentdecision.SignUpForm, terms.Source)
	assert.Equal(t, "203.0.113.7", terms.IP)
	assert.Equal(t, "Grace's browser", terms.UserAgent)
}

func TestDeletingTheAccountRemovesTheUsersConsentRecords(t *testing.T) {
	env := testhelper.Setup(t)
	before := currentAnswers(t, env, fixtures.MemberMaryID)

	err := deleteUser(t, env, env.SiteActor(t, fixtures.MemberMaryEmail), &deleteUserInput{
		Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})

	require.NoError(t, err)
	assert.NotEmpty(t, before)
	answers := currentAnswers(t, env, fixtures.MemberMaryID)
	assert.Empty(t, answers)
}

// A Sign-up through an actor records the actor's address: a harness client has one, httptest's
// (the harness's proxy), as a client of a real Instance does.
func TestARecordOfASignUpThroughAnActorKeepsTheActorsAddress(t *testing.T) {
	env := testhelper.Setup(t)

	signedUp := signUpAnswering(t, env, "grace@example.com", termsTicked)

	require.NoError(t, signedUp)
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userByEmail(t, env, "grace@example.com").ID)
	require.NoError(t, err)
	terms, ok := lo.Find(records, func(r consentrecords.Record) bool { return r.Key == fixtures.ServiceTermsKey })
	require.True(t, ok)
	assert.Equal(t, testhelper.ProxyAddr, terms.IP)
}
