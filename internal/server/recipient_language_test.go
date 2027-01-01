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
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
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
	invalid := i18n.TIn(i18n.Spanish, i18n.ErrorsTrackingLinkInvalid, nil)
	cases := map[string]struct{ path, language, want string }{
		"spanish preference page":   {"/ui/preferences/garbage", "es-MX", invalid},
		"spanish confirmation page": {"/ui/confirmations/garbage", "es-MX", invalid},
		"the second preference":     {"/ui/preferences/garbage", "de, es", invalid},
		"a language not written":    {"/ui/preferences/garbage", "de", "invalid link"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			response := recipientGet(t, env, c.path, c.language)

			assert.Contains(t, response.Body.String(), c.want)
		})
	}
}

func TestAFrontendRefusalKeepsTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t)

	response := recipientGet(t, env, "/ui/me", "es-MX")

	require.Equal(t, http.StatusUnauthorized, response.Code)
	unauthorized := i18n.TIn(i18n.English, i18n.ProblemStatus401, nil)
	assert.Contains(t, response.Body.String(), unauthorized)
}

func TestAFormsEmailRefusalIsInTheBrowsersLanguage(t *testing.T) {
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("nowhere.example")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, formID)
	noMail := i18n.TIn(i18n.Spanish, i18n.ErrorsEmailDomainNoMail, nil)
	invalid := i18n.TIn(i18n.Spanish, i18n.ErrorsEmailInvalid, nil)
	// The second address is one the contract's format does not take, refused before any module.
	cases := map[string]struct{ filling, email, want string }{
		"an address a module refuses": {
			"refused-by-the-module", "new@nowhere.example", noMail,
		},
		"an address no decoder takes": {
			"refused-by-the-decoder", "a..b@example.com", invalid,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			body := formSubmission(t, env, formID, version, fixtures.SqConfirmerCollectKey, c.filling, displayedFormAnswers("", c.email), false)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "submissions").On(origin.Origin(env.AppURL)), bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept-Language", "es")

			response := env.Serve(req)

			require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
			assert.Contains(t, response.Body.String(), c.want)
		})
	}
}

// The message with a fresh preference link is in the language of the page it was asked for on; the
// subject and introduction the Workspace wrote are its own (ADR 0381).
func TestAFreshLinkAskedForOnASpanishPageArrivesInSpanish(t *testing.T) {
	env := testhelper.Setup(t)
	token := freshLinkToken(t, env, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceEmail)

	// test writes: the recipient asks for a fresh link on a Spanish page.
	_, err := env.SiteRecipient(t, "es-MX").SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, testhelper.MailRecipients(mail))
	assert.Equal(t, "A link from SqConfirmer", mail[0].Subject)
	button := i18n.TIn(i18n.Spanish, i18n.EmailPreferenceLinkButton, nil)
	unchanged := i18n.TIn(i18n.Spanish, i18n.EmailPreferenceLinkUnchanged, nil)
	assert.Contains(t, mail[0].Text, button)
	assert.Contains(t, mail[0].Text, unchanged)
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

	subject := i18n.TIn(i18n.Spanish, i18n.EmailPreferenceLinkSubject, nil)
	assert.Equal(t, subject, got.Subject)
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

	response := recipientGet(t, env, paths.UnsubscribeEndpoint.Link(token).String(), "es")

	require.Equal(t, http.StatusGone, response.Code, response.Body.String())
	expired := i18n.TIn(i18n.Spanish, i18n.ErrorsTrackingLinkExpired, nil)
	assert.Contains(t, response.Body.String(), expired)
}
