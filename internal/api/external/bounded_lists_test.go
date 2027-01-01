package external_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sxCursor is an /api client of the SxCursor Workspace, whose fixture rows the paging tests page over,
// bearing its token with the one scope.
func sxCursor(t *testing.T, env *testhelper.TestEnv, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SxCursorID, scopes...))
}

// A bounded set (an aggregate with a row per Sending domain) answers every item
// in one response: the body holds `items` and nothing else, no page and no total (ADR 0222).
func TestExternalBoundedListsAnswerEveryItemInOneResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	rates, err := c.SendingDomainRatesList(t.Context(), externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	assert.Subset(t, lo.Map(rates.Items, func(r externalapi.SendingDomainRatesResource, _ int) string { return r.Domain }),
		[]string{"mail.acme.com", "news.acme.com", "codebasics.dev"}, "a row for each Sending domain, all in one response")
	assertOnlyItems(t, rates)
}

// The Results list is capped, so it and the suggestions for it answer in one response.
func TestExternalTheResultsListAnswersInOneResponse(t *testing.T) {
	for name, list := range map[string]func(*testing.T, *externalapi.Client){
		"the list": func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			res, err := c.WorkspaceResultsList(t.Context())
			require.NoError(t, err)
			assertOnlyItems(t, res)
		},
		"the suggestions": func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			res, err := c.WorkspaceResultsSuggestions(t.Context())
			require.NoError(t, err)
			assertOnlyItems(t, res)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeResultsRead)

			list(t, c)
		})
	}
}

func assertOnlyItems(t *testing.T, body json.Marshaler) {
	t.Helper()
	keys := testhelper.JSONKeys(t, body)
	assert.Equal(t, []string{"items"}, keys)
}
