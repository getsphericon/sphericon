package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Following the inert tokens of a Test send or a Preview (ADR 0256) records nothing: no Event, no
// open or click, no Unsubscribe. The click redirects, the pixel is served and the one-click POST
// answers as for a live link.

// inertToken is the token of an inert link of Acme, after its marker.
func inertToken(t *testing.T, link string, err error, marker string) string {
	t.Helper()
	require.NoError(t, err)
	_, token, ok := strings.Cut(link, marker)
	require.True(t, ok)
	return token
}

// assertNothingRecorded asserts that no engagement and no opt-out was published or stored.
func assertNothingRecorded(t *testing.T, env *testhelper.TestEnv, optedOutBefore []int64) {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	recorded := env.QueuedMessages(t, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.EmailUnsubscribed)
	after := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
	assert.Empty(t, recorded)
	assert.ElementsMatch(t, optedOutBefore, after)
}

func TestAnInertPixelIsServedAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.InertOpenURL(fixtures.AcmeID)
	token := inertToken(t, link, err, "/e/o/")
	before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

	w := trackingGet(t, env, paths.OpenEndpoint.Link(token).String())

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "image/gif", w.Header().Get("Content-Type"))
	assertNothingRecorded(t, env, before)
}

func TestAnInertClickRedirectsAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.InertClickURL(fixtures.AcmeID, clickDest)
	token := inertToken(t, link, err, "/e/c/")
	before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

	w := trackingGet(t, env, paths.ClickEndpoint.Link(token).String())

	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, clickDest, w.Header().Get("Location"))
	assertNothingRecorded(t, env, before)
}

// inertUnsubscribeToken is the token of an inert unsubscribe link of Acme.
func inertUnsubscribeToken(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	link, err := env.Tracker.InertUnsubscribeURL(fixtures.AcmeID)
	return inertToken(t, link, err, "/e/u/")
}

func TestAnInertUnsubscribeLinkOpensThePreferencePage(t *testing.T) {
	env := testhelper.Setup(t)
	token := inertUnsubscribeToken(t, env)
	before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

	w := trackingGet(t, env, paths.UnsubscribeEndpoint.Link(token).String())

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, pagelinks.Preferences().With(url.Values{"token": {token}}).On(origin.Origin(env.AppURL)), w.Header().Get("Location"))
	assertNothingRecorded(t, env, before)
}

func TestThePreferencePageOfAnInertLinkSaysItIsATest(t *testing.T) {
	env := testhelper.Setup(t)
	token := inertUnsubscribeToken(t, env)

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	assert.True(t, page.Test)
}

func TestAnInertOneClickPostIsAnsweredAsALiveOneAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	token := inertUnsubscribeToken(t, env)
	before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

	w := trackingPost(t, env, paths.UnsubscribeEndpoint.Link(token).String())

	assert.Equal(t, http.StatusNoContent, w.Code)
	assertNothingRecorded(t, env, before)
}

// An inert token of one kind is refused at an endpoint of another, and a tampered one is refused.
func TestInertTokensAreRefusedAtAnotherKindsEndpoint(t *testing.T) {
	openToken := func(t *testing.T, env *testhelper.TestEnv) string {
		t.Helper()
		link, err := env.Tracker.InertOpenURL(fixtures.AcmeID)
		return inertToken(t, link, err, "/e/o/")
	}
	clickToken := func(t *testing.T, env *testhelper.TestEnv) string {
		t.Helper()
		link, err := env.Tracker.InertClickURL(fixtures.AcmeID, clickDest)
		return inertToken(t, link, err, "/e/c/")
	}
	tampered := func(t *testing.T, env *testhelper.TestEnv) string {
		t.Helper()
		return clickToken(t, env) + "x"
	}
	for name, tc := range map[string]struct {
		method string
		at     applink.Endpoint
		token  func(*testing.T, *testhelper.TestEnv) string
	}{
		"an open token at the click":     {http.MethodGet, paths.ClickEndpoint, openToken},
		"a click token at the one-click": {http.MethodPost, paths.UnsubscribeEndpoint, clickToken},
		"a tampered click token":         {http.MethodGet, paths.ClickEndpoint, tampered},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := tc.token(t, env)
			before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

			w := env.Serve(httptest.NewRequestWithContext(t.Context(), tc.method, tc.at.Link(token).String(), nil))

			assert.Equal(t, http.StatusBadRequest, w.Code)
			after := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
			assert.ElementsMatch(t, before, after)
		})
	}
}

func TestAnOpenTokenAtTheUnsubscribeLinkOpensTheInvalidPreferencePage(t *testing.T) {
	env := testhelper.Setup(t)
	open, err := env.Tracker.InertOpenURL(fixtures.AcmeID)
	token := inertToken(t, open, err, "/e/o/")

	redirect := trackingGet(t, env, paths.UnsubscribeEndpoint.Link(token).String())

	assert.Equal(t, http.StatusSeeOther, redirect.Code)
	assert.Equal(t, pagelinks.Preferences().On(origin.Origin(env.AppURL)), redirect.Header().Get("Location"))
}
