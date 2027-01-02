package tracking_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The tracking guard only decides whether an engagement is recorded (ADR 0025):
// a recipient is never refused, whatever the request rate of their IP.

const clickDest = "https://dest.test/x"

func withTrackingLimit(limit int) testhelper.Option {
	return testhelper.WithRateLimits(config.RateLimits{Tracking: limit})
}

func trackingGet(t *testing.T, env *testhelper.TestEnv, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	return env.Serve(req)
}

func trackingToken(t *testing.T, env *testhelper.TestEnv, messageID int64) string {
	t.Helper()
	token, err := env.Tracker.Token(env.Tracked(t, messageID))
	require.NoError(t, err)
	return token
}

func clickPath(t *testing.T, env *testhelper.TestEnv, messageID int64) string {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), clickDest)
	require.NoError(t, err)
	_, token, _ := strings.Cut(link, "/e/c/")
	return paths.ClickEndpoint.Link(token).String()
}

// The recipient token also rides the open pixel: with a destination of the caller's choosing it
// is no click link.
func TestARecipientTokenWithADestinationIsNoClickLink(t *testing.T) {
	env := testhelper.Setup(t)
	recipient := trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)

	rec := trackingGet(t, env, paths.ClickEndpoint.Link(recipient).With(url.Values{"u": {"https://evil.test/"}}).String())

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, rec.Header().Get("Location"))
}

// A parameter next to a click token does not replace the signed destination.
func TestAClickRedirectsOnlyToTheDestinationItsTokenSigns(t *testing.T) {
	env := testhelper.Setup(t)
	signed := clickPath(t, env, fixtures.OutboundMessageUnengagedFirstID)

	rec := trackingGet(t, env, applink.At(signed).With(url.Values{"u": {"https://evil.test/"}}).String())

	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, clickDest, rec.Header().Get("Location"))
}

// request sequence: the first hit spends the guard the second one is over.
func TestOverTheTrackingGuardAClickStillRedirectsButIsNotRecorded(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(1))

	first := trackingGet(t, env, clickPath(t, env, fixtures.OutboundMessageUnengagedFirstID))
	require.Equal(t, http.StatusFound, first.Code)
	rec := trackingGet(t, env, clickPath(t, env, fixtures.OutboundMessageUnengagedSecondID))

	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, clickDest, rec.Header().Get("Location"))
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedFirstID).ClickedAt)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedSecondID).ClickedAt)
}

// request sequence: the first hit spends the guard the second one is over.
func TestOverTheTrackingGuardAnOpenStillReturnsThePixelButIsNotRecorded(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(1))
	first := trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)
	second := trackingToken(t, env, fixtures.OutboundMessageUnengagedSecondID)

	within := trackingGet(t, env, paths.OpenEndpoint.Link(first).String())
	require.Equal(t, http.StatusOK, within.Code)
	rec := trackingGet(t, env, paths.OpenEndpoint.Link(second).String())

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/gif", rec.Header().Get("Content-Type"))
	assert.NotEmpty(t, rec.Body.Bytes())
	assertNoRateLimitHeaders(t, rec.Header())
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedFirstID).OpenedAt)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedSecondID).OpenedAt)
}

func TestTheTrackingGuardSendsNoRateLimitHeadersWithinIt(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(1))
	pixel := paths.OpenEndpoint.Link(trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)).String()

	rec := trackingGet(t, env, pixel)

	require.Equal(t, http.StatusOK, rec.Code)
	assertNoRateLimitHeaders(t, rec.Header())
}

func assertNoRateLimitHeaders(t *testing.T, header http.Header) {
	t.Helper()
	got := lo.PickByKeys(header, []string{http.CanonicalHeaderKey("RateLimit"), http.CanonicalHeaderKey("RateLimit-Policy"), "Retry-After"})
	assert.Empty(t, got)
	testhelper.AssertNoLegacyRateLimitHeaders(t, header)
}

// request sequence: many requests of one address, none refused, are the rule under test.
func TestOneClickUnsubscribeIsNeverRateLimited(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(1))
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})
	for i := range 10 {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
		rec := env.Serve(req)
		require.Equal(t, http.StatusNoContent, rec.Code, "POST %d", i+1)
		page := trackingGet(t, env, path)
		require.Equal(t, http.StatusSeeOther, page.Code, "GET %d", i+1)
	}
}

// request sequence: the first hit spends the guard the second one is over.
func TestASkippedRecordingIsCountedUnderTheTrackingPolicy(t *testing.T) {
	testhelper.InstallOtel(t, func(ctx context.Context) (func(context.Context) error, error) {
		return telemetry.Setup(ctx, &config.Config{OtelServiceName: "sphericon-test"}, "test", buildinfo.Info{})
	})

	env := testhelper.Setup(t, withTrackingLimit(1))
	first := trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)
	second := trackingToken(t, env, fixtures.OutboundMessageUnengagedSecondID)
	trackingGet(t, env, paths.OpenEndpoint.Link(first).String())
	trackingGet(t, env, paths.OpenEndpoint.Link(second).String())

	scrape := httptest.NewRecorder()
	telemetry.MetricsHandler().ServeHTTP(scrape, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	assert.Regexp(t, `ratelimit_rejected_total\{[^}]*policy="tracking"[^}]*\} 1`, scrape.Body.String())
}

// A limit of zero is no limit: a second hit of the same address is recorded too.
//
// request sequence: a guard that counts is told apart from none only by the hit after the first.
func TestAZeroTrackingLimitRecordsEverything(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(0))
	first := paths.OpenEndpoint.Link(trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)).String()
	second := paths.OpenEndpoint.Link(trackingToken(t, env, fixtures.OutboundMessageUnengagedSecondID)).String()

	one := trackingGet(t, env, first)
	two := trackingGet(t, env, second)

	require.Equal(t, http.StatusOK, one.Code)
	require.Equal(t, http.StatusOK, two.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	firstMessage := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedFirstID)
	secondMessage := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedSecondID)
	assert.NotNil(t, firstMessage.OpenedAt)
	assert.NotNil(t, secondMessage.OpenedAt)
}
