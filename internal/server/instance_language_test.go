package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// One refusal is worded for the surface that answers it: the frontend in the Instance's language,
// the external API and MCP in English (ADR 0381).
func TestARefusalIsInTheInstancesLanguageOnTheFrontendAndInEnglishForPrograms(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	var site, api answer
	bearer := env.ScopedBearer(t, apitokens.ScopeTokensWrite, apitokens.ScopeContactsRead)
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&site))
	apiClient := env.ExternalVia(t, bearer, extCapture(&api))
	mcpClient := env.ExternalOverMCP(t, bearer)

	// test writes: a token with a blank name is refused on each surface
	_, err := siteClient.SiteTokensCreate(t.Context(), &siteapi.SiteCreateTokenInput{Name: "   ", Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	input := &externalapi.CreateAPITokenInput{Name: "   ", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead}}
	// test writes: the same refusal on the external API
	_, err = apiClient.TokensCreate(t.Context(), input, externalapi.TokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	// test writes: the same refusal over MCP
	_, err = mcpClient.TokensCreate(t.Context(), input, externalapi.TokensCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	blank := i18n.TIn(i18n.Spanish, i18n.ErrorsNameEmpty, nil)
	assert.Contains(t, site.body, blank)
	assert.Contains(t, api.body, `"detail":"name must not be empty"`)
	assert.NotContains(t, api.body, blank)
	assert.Equal(t, "name must not be empty", refused.Detail.Or(""))
}

// A recipient's page is in the browser's language whatever the Instance's is.
func TestASpanishInstanceAnswersARecipientInTheBrowsersLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	invalid := i18n.TIn(i18n.English, i18n.ErrorsTrackingLinkInvalid, nil)
	cases := map[string]struct{ language, want string }{
		"english":                {"en-US", invalid},
		"a language not written": {"de", invalid},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			response := recipientGet(t, env, "/ui/preferences/garbage", c.language)

			require.Contains(t, response.Body.String(), c.want)
		})
	}
}

// The answers no module words are the frontend's in the Instance's language too.
func TestASpanishInstanceWordsTheAnswersOfTheMiddleware(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"), withSmallBodyCap())

	unsigned := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ui/me", nil))
	large := postJSON(t, env, "/ui/session", testhelper.Document(t, map[string]any{"password": strings.Repeat("x", bodyCap)}), nil)

	signIn := i18n.TIn(i18n.Spanish, i18n.ProblemStatus401, nil)
	tooLarge := i18n.TIn(i18n.Spanish, i18n.ProblemBodyTooLarge, map[string]any{"Limit": bodyCap})
	wantUnsigned := testhelper.Document(t, map[string]any{"fields": map[string]any{}, "form": signIn})
	wantLarge := testhelper.Document(t, map[string]any{"fields": map[string]any{}, "form": tooLarge})
	assert.JSONEq(t, wantUnsigned, unsigned.Body.String())
	assert.JSONEq(t, wantLarge, large.Body.String())
}
