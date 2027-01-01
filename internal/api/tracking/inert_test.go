package tracking_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Following the inert tokens of a Test send or a Preview (ADR 0256) records nothing: no Event, no
// open or click, no Unsubscribe. The click redirects, the pixel is served and the one-click POST
// answers as for a live link. The control is the same follow-through of a live token.
func TestInertTokensRecordNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker

	open, err := tr.InertOpenURL(fixtures.AcmeID)
	require.NoError(t, err)
	click, err := tr.InertClickURL(fixtures.AcmeID, "https://dest.test/x")
	require.NoError(t, err)
	unsub, err := tr.InertUnsubscribeURL(fixtures.AcmeID)
	require.NoError(t, err)
	pathOf := func(url, marker string) string {
		_, token, ok := strings.Cut(url, marker)
		require.True(t, ok)
		return marker + token
	}
	serve := func(method, path string) *httptest.ResponseRecorder {
		return env.Serve(httptest.NewRequestWithContext(ctx, method, path, nil))
	}
	before := env.Unscoped.Unsubscribe.Query().IDsX(ctx)

	w := serve(http.MethodGet, pathOf(open, "/e/o/"))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "image/gif", w.Header().Get("Content-Type"))

	w = serve(http.MethodGet, pathOf(click, "/e/c/"))
	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "https://dest.test/x", w.Header().Get("Location"))

	w = serve(http.MethodGet, pathOf(unsub, "/e/u/"))
	assert.Equal(t, http.StatusSeeOther, w.Code)
	location := w.Header().Get("Location")
	assert.True(t, strings.HasPrefix(location, pagelinks.Preferences().On(origin.Origin(env.AppURL))+"?"), location)
	redirect, err := url.Parse(location)
	require.NoError(t, err)
	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: redirect.Query().Get("token")})
	require.NoError(t, err)
	assert.True(t, page.Test, "the page says the link is a test link")

	w = serve(http.MethodPost, pathOf(unsub, "/e/u/"))
	assert.Equal(t, http.StatusNoContent, w.Code, "answered as for a live link")

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	recorded := env.QueuedMessages(t, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.EmailUnsubscribed)
	after := env.Unscoped.Unsubscribe.Query().IDsX(ctx)
	assert.Empty(t, recorded)
	assert.Equal(t, before, after)

	// Control: a live token of each kind records.
	live := env.Tracked(t, fixtures.OutboundMessageTrackingSampleID)
	token, err := tr.Token(live)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, serve(http.MethodGet, paths.OpenEndpoint.Link(token).String()).Code)
	liveClick, err := tr.ClickURL(live, "https://dest.test/x")
	require.NoError(t, err)
	assert.Equal(t, http.StatusFound, serve(http.MethodGet, pathOf(liveClick, "/e/c/")).Code)
	messageIDOf := func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["outboundMessageId"]) }
	opened := lo.Map(env.QueuedMessages(t, systemevent.EmailOpened), messageIDOf)
	clicked := lo.Map(env.QueuedMessages(t, systemevent.MessageClicked), messageIDOf)
	sample := strconv.Itoa(fixtures.OutboundMessageTrackingSampleID)
	assert.Equal(t, []string{sample}, opened)
	assert.Equal(t, []string{sample}, clicked)
}

// An inert token of one kind is refused at an endpoint of another, and a tampered one is refused.
func TestInertTokensAreRefusedAtAnotherKindsEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker
	open, err := tr.InertOpenURL(fixtures.AcmeID)
	require.NoError(t, err)
	click, err := tr.InertClickURL(fixtures.AcmeID, "https://dest.test/x")
	require.NoError(t, err)
	_, openToken, _ := strings.Cut(open, "/e/o/")
	_, clickToken, _ := strings.Cut(click, "/e/c/")
	serve := func(method, path string) int {
		return env.Serve(httptest.NewRequestWithContext(ctx, method, path, nil)).Code
	}

	assert.Equal(t, http.StatusBadRequest, serve(http.MethodGet, paths.ClickEndpoint.Link(openToken).String()))
	redirect := env.Serve(httptest.NewRequestWithContext(ctx, http.MethodGet, paths.UnsubscribeEndpoint.Link(openToken).String(), nil))
	assert.Equal(t, http.StatusSeeOther, redirect.Code)
	assert.Equal(t, pagelinks.Preferences().On(origin.Origin(env.AppURL)), redirect.Header().Get("Location"))
	assert.Equal(t, http.StatusBadRequest, serve(http.MethodPost, paths.UnsubscribeEndpoint.Link(clickToken).String()))
	assert.Equal(t, http.StatusBadRequest, serve(http.MethodGet, paths.ClickEndpoint.Link(clickToken+"x").String()))
}
