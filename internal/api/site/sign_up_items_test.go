package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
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

// currentAnswers is the User's current answers, each as its key and decision.
func currentAnswers(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userID)
	require.NoError(t, err)
	return lo.Map(records, func(r consentrecords.Record, _ int) string { return r.Key + ": " + string(r.Decision) })
}

// signupTermsRecord is the User's answer to the required acceptance.
func signupTermsRecord(t *testing.T, env *testhelper.TestEnv, email string) consentrecords.Record {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userByEmail(t, env, email).ID)
	require.NoError(t, err)
	terms, ok := lo.Find(records, func(r consentrecords.Record) bool { return r.Key == fixtures.ServiceTermsKey })
	require.True(t, ok)
	return terms
}

// withFreshProof is a session whose User proved themselves at the moment given (ADR 0176).
func withFreshProof(moment time.Time) func(*apiauth.SessionClaims) {
	return func(c *apiauth.SessionClaims) { c.Proof = jwt.NewNumericDate(moment) }
}

// The answers are the server's to check: one to a box that is required, and only to the items asked now, in
// the version asked now. A refused field is named with them.
func TestSignUpRefusesAnswersThatAreNotToTheItemsAsked(t *testing.T) {
	env := testhelper.Setup(t)
	const changed = "the sign-up form is out of date: reload the page and answer it again"
	for name, refusal := range map[string]struct {
		name    siteapi.UserName
		answers []siteapi.SiteSignupItemAnswer
		fields  siteapi.SiteErrorFields
		message string
	}{
		"the required acceptance unticked": {
			"Grace Hopper", []siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked},
			siteapi.SiteErrorFields{"signupItems[1].accepted": "tick this box to sign up"}, "tick this box to sign up",
		},
		"no required acceptance, and a blank name": {
			" ", []siteapi.SiteSignupItemAnswer{newsUnticked},
			siteapi.SiteErrorFields{"name": "name is required", "signupItems": "tick this box to sign up"}, "check the name and sign-up items",
		},
		"an empty list": {
			"Grace Hopper", []siteapi.SiteSignupItemAnswer{},
			siteapi.SiteErrorFields{"signupItems": "tick this box to sign up"}, "tick this box to sign up",
		},
		"an unknown item": {
			"Grace Hopper", []siteapi.SiteSignupItemAnswer{termsTicked, itemAnswer("no-such-item", fixtures.ServiceTermsCurrentNumber, true)},
			siteapi.SiteErrorFields{"signupItems": changed}, changed,
		},
		"a deleted item": {
			"Grace Hopper", []siteapi.SiteSignupItemAnswer{termsTicked, itemAnswer(fixtures.RetiredOffersKey, fixtures.RetiredOffersCurrentNumber, true)},
			siteapi.SiteErrorFields{"signupItems": changed}, changed,
		},
		"a stale version": {
			"Grace Hopper", []siteapi.SiteSignupItemAnswer{itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsStaleNumber, true)},
			siteapi.SiteErrorFields{"signupItems": changed}, changed,
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeSignUpForm(gofakeit.New(1))
			form.Name, form.Email, form.SignupItems = refusal.name, "grace@example.com", refusal.answers

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, refusal.fields, refused.Fields)
			assert.Equal(t, refusal.message, testhelper.SiteMessage(refused))
			made := signupUserIDs(t, env, "grace@example.com")
			assert.Empty(t, made)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// An optional consent left unticked is an answer. One not sent is none, and so is the deleted RetiredOffers,
// which a Sign-up does not ask.
func TestSignUpRecordsTheAnswersGiven(t *testing.T) {
	for name, answers := range map[string]struct {
		given    []siteapi.SiteSignupItemAnswer
		recorded []string
	}{
		"the optional consent unticked": {
			[]siteapi.SiteSignupItemAnswer{termsTicked, newsUnticked},
			[]string{fixtures.ServiceTermsKey + ": accepted", fixtures.OperatorNewsKey + ": declined", fixtures.DataNoticeKey + ": shown"},
		},
		"the optional consent left out": {
			[]siteapi.SiteSignupItemAnswer{termsTicked},
			[]string{fixtures.ServiceTermsKey + ": accepted", fixtures.DataNoticeKey + ": shown"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeSignUpForm(gofakeit.New(1))
			form.Email, form.SignupItems = "grace@example.com", answers.given

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			require.NoError(t, err)
			recorded := currentAnswers(t, env, userByEmail(t, env, "grace@example.com").ID)
			assert.Equal(t, answers.recorded, recorded)
			terms := signupTermsRecord(t, env, "grace@example.com")
			assert.Equal(t, consentdecision.SignUpForm, terms.Source)
			assert.Equal(t, testhelper.ProxyAddr, terms.IP, "the address the request came from")
		})
	}
}

// The Instance before anyone signed up has no Sign-up item: a Sign-up asks nothing, sends no answers
// and records nothing.
func TestSignUpWithNoItemsInEffectAsksNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithFirstRun())
	form := fakeSignUpForm(gofakeit.New(1))
	form.Email, form.SignupItems = "grace@example.com", nil

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	recorded := currentAnswers(t, env, userByEmail(t, env, "grace@example.com").ID)
	assert.Empty(t, recorded)
}

// The record keeps the client's address as the rate limiter resolves it (the rightmost entry our
// one proxy appended) and the user agent.
func TestSignUpRecordKeepsTheClientAddressAndUserAgent(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeSignUpForm(gofakeit.New(1))
	form.Email = "grace@example.com"
	body, err := form.MarshalJSON()
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/sign-ups", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "198.51.100.1, 203.0.113.7")
	req.Header.Set("User-Agent", "Grace's browser")

	rec := env.Serve(req)

	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	terms := signupTermsRecord(t, env, "grace@example.com")
	assert.Equal(t, "203.0.113.7", terms.IP)
	assert.Equal(t, "Grace's browser", terms.UserAgent)
}

// Mary answered at her Sign-up (fixtures/signup_consent_records.yml).
func TestDeletingTheAccountRemovesTheAnswersOfItsSignUp(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	mary := env.SiteWithToken(t, env.SiteToken(t, fixtures.MemberMaryEmail, withFreshProof(signinStep)))

	_, err := mary.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	recorded := currentAnswers(t, env, fixtures.MemberMaryID)
	assert.Empty(t, recorded)
}
