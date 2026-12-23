package hooks_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider may sign the URL it posts to, which is the Integration's hook URL on the public
// address: the adapter checks the signature against that URL with the query the request came with,
// however the request reached the server.
func TestAnSMSCallbackIsCheckedAgainstTheHookURLItWasPostedTo(t *testing.T) {
	env := setupHooks(t)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	path := hookURL[len(env.AppURL):]
	for name, c := range map[string]struct {
		postedTo, signedFor string
		status              int
	}{
		"the hook URL":              {hookURL, hookURL, http.StatusOK},
		"the hook URL with a query": {hookURL + "?region=ie1", hookURL + "?region=ie1", http.StatusOK},
		"a changed query":           {hookURL + "?region=us1", hookURL + "?region=ie1", http.StatusForbidden},
		"a dropped query":           {hookURL, hookURL + "?region=ie1", http.StatusForbidden},
		"another host":              {hookURL, "https://attacker.example" + path, http.StatusForbidden},
	} {
		callback := testhelper.InboundText("text-1", "+14155552671", "hello")
		callback.SignedFor = c.signedFor

		posted := env.PostSMSCallback(t, c.postedTo, callback)

		assert.Equal(t, c.status, posted.Code, name)
	}
}

// A callback is checked with the credentials the Integration's Connection signs callbacks with: the
// hook takes one so signed and refuses one signed with anything else, so nobody can forge a STOP, a
// delivery report or a reply.
func TestAnSMSCallbackOfAConnectedAccountIsTakenAndAForgedOneRefused(t *testing.T) {
	env := setupHooks(t)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	callback := testhelper.InboundText("text-1", "+14155552671", "hello")

	callback.Secret = "fixtureacmetwilioauthtoken000001" // of its fixtures/connections.yml row
	signed := env.PostSMSCallback(t, hookURL, callback)
	callback.Secret = "not-the-account-secret"
	forged := env.PostSMSCallback(t, hookURL, callback)

	require.Equal(t, http.StatusOK, signed.Code, signed.Body.String())
	assert.Equal(t, http.StatusForbidden, forged.Code)
}
