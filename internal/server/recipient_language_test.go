package server_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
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
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("nowhere.example")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, formID)
	// The second address is one the contract's format does not take, refused before any module.
	cases := map[string]struct{ filling, email, want string }{
		"an address a module refuses": {
			"refused-by-the-module", "new@nowhere.example", "домен этого адреса не принимает почту",
		},
		"an address no decoder takes": {
			"refused-by-the-decoder", "a..b@example.com", "укажите адрес, на который вы можете получать письма",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			body := formSubmission(t, env, formID, version, fixtures.SqConfirmerCollectKey, c.filling, displayedFormAnswers("", c.email), false)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, env.AppURL+"/forms/submissions", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept-Language", "ru")

			response := env.Serve(req)

			require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
			assert.Contains(t, response.Body.String(), c.want)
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
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{WorkspaceID: workspaceID, Channel: channels.Email, Destination: email, Source: sendingsource.Broadcasts()})
	require.NoError(t, err)
	_, token, found := strings.Cut(link, "/e/u/")
	require.True(t, found, link)
	return token
}

func TestAFreshLinkOfAWorkspaceThatWroteNoSubjectTakesThePagesLanguage(t *testing.T) {
	env := testhelper.Setup(t)
	workspace := env.Unscoped.Workspace.GetX(t.Context(), fixtures.OptinID)

	got := workspaces.PreferenceEmailOf(workspace, i18n.Spanish)

	assert.Equal(t, "Tu nuevo enlace de preferencias", got.Subject)
}

// The answer to an expired link is read as it is, so it speaks the browser's language too.
func TestAnExpiredPreferenceLinkAnswersInTheBrowsersLanguage(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	link, err := env.Tracker.PreferenceURL(linktarget.Preference{
		WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerAliceEmail,
	})
	require.NoError(t, err)
	_, token, found := strings.Cut(link, "/e/u/")
	require.True(t, found, link)
	clock.Advance(8 * 24 * time.Hour)

	response := recipientGet(t, env, "/e/u/"+token, "ru")

	require.Equal(t, http.StatusGone, response.Code, response.Body.String())
	assert.Regexp(t, `\p{Cyrillic}`, response.Body.String())
}
