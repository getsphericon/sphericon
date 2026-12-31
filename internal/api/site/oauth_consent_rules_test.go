package site_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/ent/oauthcode"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	oauthClientID    = "fixture-client"
	oauthRedirectURI = "https://connector.example/callback"
)

// consentForm is a consent of Acme's owner to the fixture client that the server accepts.
func consentForm() *siteapi.SiteOAuthConsentInput {
	return &siteapi.SiteOAuthConsentInput{
		ClientID:        oauthClientID,
		RedirectURI:     oauthRedirectURI,
		WorkspaceID:     siteapi.NewOptEntityID(eid(fixtures.AcmeID)),
		CodeChallenge:   oauth2.S256ChallengeFromVerifier("0123456789012345678901234567890123456789012"),
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
	}
}

// Without a scope every grantable scope is offered; the send scopes list stays empty, not null.
func TestSiteOAuthDescribeOffersEveryScope(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteOAuthDescribeParams{ClientID: oauthClientID, RedirectURI: oauthRedirectURI}

	request, err := john.SiteOAuthDescribe(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, siteapi.GrantableScope("").AllValues(), request.Scopes)
	assert.NotNil(t, request.SendScopes)
	assert.Empty(t, request.SendScopes)
	assert.NotNil(t, request.SetupScopes)
	assert.Empty(t, request.SetupScopes)
}

func TestSiteOAuthDescribeRefusesAnApplicationItDoesNotTrust(t *testing.T) {
	for name, tc := range map[string]struct {
		params siteapi.SiteOAuthDescribeParams
		status int
	}{
		"unknown client":        {siteapi.SiteOAuthDescribeParams{ClientID: "nope", RedirectURI: oauthRedirectURI}, http.StatusNotFound},
		"unregistered redirect": {siteapi.SiteOAuthDescribeParams{ClientID: oauthClientID, RedirectURI: "https://evil.example/cb"}, http.StatusBadRequest},
		"no usable scope":       {siteapi.SiteOAuthDescribeParams{ClientID: oauthClientID, RedirectURI: oauthRedirectURI, Scope: siteapi.NewOptString("bogus")}, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := john.SiteOAuthDescribe(t.Context(), tc.params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

// A refused consent mints no code.
func TestSiteOAuthConsentRefusesAnApplicationItDoesNotTrust(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(form *siteapi.SiteOAuthConsentInput)
		status int
	}{
		"another Workspace": {func(form *siteapi.SiteOAuthConsentInput) {
			form.WorkspaceID = siteapi.NewOptEntityID(eid(fixtures.GlobexID))
		}, http.StatusNotFound},
		"unknown client":        {func(form *siteapi.SiteOAuthConsentInput) { form.ClientID = "nope" }, http.StatusNotFound},
		"unregistered redirect": {func(form *siteapi.SiteOAuthConsentInput) { form.RedirectURI = "https://evil.example/cb" }, http.StatusBadRequest},
		"no PKCE challenge":     {func(form *siteapi.SiteOAuthConsentInput) { form.CodeChallenge = "short" }, http.StatusBadRequest},
		"no usable scope":       {func(form *siteapi.SiteOAuthConsentInput) { form.Scope = siteapi.NewOptString("bogus") }, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			form := consentForm()
			tc.change(form)

			_, err := john.SiteOAuthConsent(t.Context(), form)

			testhelper.SiteRefusal(t, err, tc.status)
			codes := env.Unscoped.OAuthCode.Query().Where(oauthcode.IDNotIn(fixtures.OAuthCodeAcmeID, fixtures.OAuthCodeGlobexID), oauthcode.WorkspaceIDIn(fixtures.AcmeID, fixtures.GlobexID)).IDsX(t.Context())
			assert.Empty(t, codes)
		})
	}
}

// A plain member may not connect an application.
func TestSiteOAuthConsentIsRefusedForMembers(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := consentForm()

	_, err := mary.SiteOAuthConsent(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// A denial sends the browser back to the application with access_denied and its state.
func TestSiteOAuthDenialRedirectsWithAccessDenied(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteOAuthDenialInput{
		ClientID:    oauthClientID,
		RedirectURI: oauthRedirectURI,
		WorkspaceID: siteapi.NewOptEntityID(eid(fixtures.AcmeID)),
		State:       siteapi.NewOptString("st"),
	}

	denial, err := john.SiteOAuthDenialsCreate(t.Context(), form)

	require.NoError(t, err)
	redirect, err := url.Parse(denial.RedirectURL)
	require.NoError(t, err)
	assert.Equal(t, "access_denied", redirect.Query().Get("error"))
	assert.Equal(t, "st", redirect.Query().Get("state"))
}
