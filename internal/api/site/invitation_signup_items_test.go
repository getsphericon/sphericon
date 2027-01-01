package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// An Invitation that sets up an account asks the Sign-up items as the sign-up form does (ADR 0062); one accepted
// by an existing User asks nothing, since consent follows the User.

// answerSources is where each of the User's current answers was made.
func answerSources(t *testing.T, env *testhelper.TestEnv, userID int64) []consentdecision.Source {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userID)
	require.NoError(t, err)
	return lo.Map(records, func(r consentrecords.Record, _ int) consentdecision.Source { return r.Source })
}

// The client refuses to send an accept that carries no list of answers, omitted or empty, so the request is a
// raw one.
func TestAnInvitationForANewAccountWithoutTheAnswersListIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, body := range map[string]string{
		"an omitted list": testhelper.Document(t, map[string]any{"name": "Newcomer", "password": formPassword}),
		"an empty list":   testhelper.Document(t, map[string]any{"name": "Newcomer", "password": formPassword, "signupItems": []any{}}),
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Site, "invitations", fixtures.InvitationAcmeNewcomerToken, "accept").String(), strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			rec := env.Serve(req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), "signupItems")
			exists := userExists(t, env, fixtures.InvitationAcmeNewcomerEmail)
			assert.False(t, exists)
		})
	}
}

// The Invitation completes an Unverified User as it sets up a new one, so it asks the same. The refusal names
// the box, and the Invitation stays pending.
func TestSitePublicInvitationsAcceptNeedsTheRequiredAcceptance(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		token        string
		invitationID int64
		answers      []siteapi.SiteSignupItemAnswer
		field        string
	}{
		"of a new account": {
			fixtures.InvitationAcmeNewcomerToken, fixtures.InvitationAcmeNewcomerID,
			[]siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked}, "signupItems[1].accepted",
		},
		"of an Unverified User": {
			fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedID,
			[]siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked}, "signupItems[1].accepted",
		},
		"of the current version": {
			fixtures.InvitationAcmeNewcomerToken, fixtures.InvitationAcmeNewcomerID,
			[]siteapi.SiteSignupItemAnswer{itemAnswer(fixtures.ServiceTermsKey, fixtures.ServiceTermsStaleNumber, true)}, "signupItems",
		},
	} {
		t.Run(name, func(t *testing.T) {
			visitor := env.SiteAnonymous(t)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}
			form := fakeAcceptInvitationForm(gofakeit.New(1))
			form.SignupItems = tc.answers

			err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, []string{tc.field}, fields)
			pending := storedInvitation(t, env, tc.invitationID)
			assert.Nil(t, pending.AcceptedAt)
		})
	}
}

func TestSitePublicInvitationsAcceptRecordsTheAnswersAsMadeOnTheInvitation(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct{ token, email string }{
		"of a new account":      {fixtures.InvitationAcmeNewcomerToken, fixtures.InvitationAcmeNewcomerEmail},
		"of an Unverified User": {fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedEmail},
	} {
		t.Run(name, func(t *testing.T) {
			visitor := env.SiteAnonymous(t)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}
			form := fakeAcceptInvitationForm(gofakeit.New(1))
			form.SignupItems = []siteapi.SiteSignupItemAnswer{termsTicked, newsUnticked}

			err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

			require.NoError(t, err)
			invitee := userByEmail(t, env, tc.email)
			answers := currentAnswers(t, env, invitee.ID)
			assert.Equal(t, []string{
				fixtures.ServiceTermsKey + ": accepted",
				fixtures.OperatorNewsKey + ": declined",
				fixtures.DataNoticeKey + ": shown",
			}, answers)
			sources := answerSources(t, env, invitee.ID)
			assert.Equal(t, []consentdecision.Source{consentdecision.Invitation, consentdecision.Invitation, consentdecision.Invitation}, sources)
		})
	}
}
