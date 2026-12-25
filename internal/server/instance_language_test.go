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
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// One refusal is worded for the surface that answers it: the console in the Instance's language,
// the external API and MCP in English (ADR 0381).
func TestARefusalIsInTheInstancesLanguageOnTheConsoleAndInEnglishForPrograms(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "ru"))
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

	assert.Regexp(t, `\p{Cyrillic}`, site.body)
	assert.Contains(t, api.body, `"detail":"name must not be empty"`)
	assert.NotRegexp(t, `\p{Cyrillic}`, api.body)
	assert.Equal(t, "name must not be empty", refused.Detail.Or(""))
}

// A recipient's page is in the browser's language whatever the Instance's is.
func TestARussianInstanceAnswersARecipientInTheBrowsersLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "ru"))
	cases := map[string]struct{ language, want string }{
		"spanish":                {"es-MX", "enlace no válido"},
		"a language not written": {"de", "invalid link"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			response := recipientGet(t, env, "/site/preferences/garbage", c.language)

			require.Contains(t, response.Body.String(), c.want)
		})
	}
}

// The answers no module words are the console's in the Instance's language too.
func TestARussianInstanceWordsTheAnswersOfTheMiddleware(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "ru"), withSmallBodyCap())

	unsigned := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/site/me", nil))
	large := postJSON(t, env, "/site/session", `{"password":"`+strings.Repeat("x", bodyCap)+`"}`, nil)

	assert.JSONEq(t, `{"fields":{},"form":"Требуется вход"}`, unsigned.Body.String())
	assert.JSONEq(t, `{"fields":{},"form":"тело запроса больше предела в 4096 байт"}`, large.Body.String())
}
