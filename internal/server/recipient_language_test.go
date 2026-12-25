package server_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// recipientGet reads path as a browser that sends acceptLanguage.
func recipientGet(t *testing.T, env *testhelper.TestEnv, path, acceptLanguage string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+path, nil)
	req.Header.Set("Accept-Language", acceptLanguage)
	return env.Serve(req)
}

// What the server says to a recipient's page is in the browser's language (ADR 0381).
func TestARecipientPagesRefusalIsInTheBrowsersLanguage(t *testing.T) {
	env := testhelper.Setup(t)
	cases := map[string]struct{ path, language, want string }{
		"russian preference page":   {"/site/preferences/garbage", "ru-RU", "недействительная ссылка"},
		"spanish confirmation page": {"/site/confirmations/garbage", "es-MX", "enlace no válido"},
		"the second preference":     {"/site/preferences/garbage", "de, ru", "недействительная ссылка"},
		"a language not written":    {"/site/preferences/garbage", "de", "invalid link"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			response := recipientGet(t, env, c.path, c.language)

			assert.Contains(t, response.Body.String(), c.want)
		})
	}
}

func TestAConsoleRefusalKeepsTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t)

	response := recipientGet(t, env, "/site/me", "ru-RU")

	require.Equal(t, http.StatusUnauthorized, response.Code)
	assert.NotRegexp(t, `\p{Cyrillic}`, response.Body.String())
}

func TestAFormsEmailRefusalIsInTheBrowsersLanguage(t *testing.T) {
	env := testhelper.Setup(t)
	editor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
	// test writes: expose the form the visitor fills.
	_, err := editor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, siteapi.SiteOnsiteFormsPublishParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), OnsiteFormID: formID,
	})
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	// The second address is one the contract's format does not take, refused before any module.
	cases := map[string]string{"an address no module takes": "a@b", "an address no decoder takes": "a..b@example.com"}

	for name, email := range cases {
		t.Run(name, func(t *testing.T) {
			body := formSubmission(t, env, formID, version, fixtures.AcmeCollectKey, "filling-"+email, displayedFormAnswers("", email), false)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, env.AppURL+"/forms/submissions", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept-Language", "ru")

			response := env.Serve(req)

			require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
			assert.Contains(t, response.Body.String(), "укажите адрес, на который вы можете получать письма")
		})
	}
}

// The message with a fresh preference link is in the language of the page it was asked for on; the
// subject and introduction the Workspace wrote are its own (ADR 0381).
func TestAFreshLinkAskedForOnARussianPageArrivesInRussian(t *testing.T) {
	env := testhelper.Setup(t)
	token := freshLinkToken(t, env, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceEmail)

	// test writes: the recipient asks for a fresh link on a Russian page.
	_, err := env.SiteRecipient(t, "ru-RU").SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, testhelper.MailRecipients(mail))
	assert.Equal(t, "A link from SqConfirmer", mail[0].Subject)
	assert.Contains(t, mail[0].Text, "Управлять настройками")
	assert.Contains(t, mail[0].Text, "Ваши настройки не изменятся")
}

func freshLinkToken(t *testing.T, env *testhelper.TestEnv, workspaceID int64, email string) string {
	t.Helper()
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{WorkspaceID: workspaceID, Channel: channels.Email, Destination: email})
	require.NoError(t, err)
	_, token, found := strings.Cut(link, "/e/u/")
	require.True(t, found, link)
	return token
}

func TestAFreshLinkOfAWorkspaceThatWroteNoSubjectTakesThePagesLanguage(t *testing.T) {
	env := testhelper.Setup(t)
	token := freshLinkToken(t, env, fixtures.OptinID, "anna@optin.test")

	// test writes: the recipient asks for a fresh link on a Spanish page.
	_, err := env.SiteRecipient(t, "es-MX").SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{"anna@optin.test"}, testhelper.MailRecipients(mail))
	assert.Equal(t, "Tu nuevo enlace de preferencias", mail[0].Subject)
}
