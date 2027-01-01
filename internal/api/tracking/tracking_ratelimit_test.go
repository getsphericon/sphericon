package tracking_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/jobs"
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

func TestAClickRedirectsOnlyToTheDestinationItsTokenSigns(t *testing.T) {
	env := testhelper.Setup(t)
	recipient := trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)

	// The recipient token also rides the open pixel: with a destination of the caller's
	// choosing it is no click link.
	rec := trackingGet(t, env, paths.ClickEndpoint.Link(recipient).With(url.Values{"u": {"https://evil.test/"}}).String())
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, rec.Header().Get("Location"))

	// A parameter next to a click token does not replace the signed destination.
	signed := clickPath(t, env, fixtures.OutboundMessageUnengagedFirstID)
	rec = trackingGet(t, env, signed+"?u="+url.QueryEscape("https://evil.test/"))
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, clickDest, rec.Header().Get("Location"))
}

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
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedFirstID).OpenedAt)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedSecondID).OpenedAt)
}

func TestBelowTheTrackingGuardEngagementsAreRecorded(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(5))
	first := trackingToken(t, env, fixtures.OutboundMessageUnengagedFirstID)

	opened := trackingGet(t, env, paths.OpenEndpoint.Link(first).String())
	require.Equal(t, http.StatusOK, opened.Code)
	clicked := trackingGet(t, env, clickPath(t, env, fixtures.OutboundMessageUnengagedSecondID))
	require.Equal(t, http.StatusFound, clicked.Code)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedFirstID).OpenedAt)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageUnengagedSecondID).ClickedAt)
}

func TestTheTrackingGuardSendsNoRateLimitHeaders(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(1))

	for _, message := range []int64{fixtures.OutboundMessageUnengagedFirstID, fixtures.OutboundMessageUnengagedSecondID} {
		path := paths.OpenEndpoint.Link(trackingToken(t, env, message)).String()
		rec := trackingGet(t, env, path)

		require.Equal(t, http.StatusOK, rec.Code)
		header := rec.Header()
		for _, name := range []string{"RateLimit", "RateLimit-Policy", "Retry-After"} {
			values := header.Values(name)
			assert.Empty(t, values, "%s on the response to message %d", name, message)
		}
		testhelper.AssertNoLegacyRateLimitHeaders(t, header)
	}
}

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

func TestAZeroTrackingLimitRecordsEverything(t *testing.T) {
	env := testhelper.Setup(t, withTrackingLimit(0))
	for _, message := range []int64{fixtures.OutboundMessageUnengagedFirstID, fixtures.OutboundMessageUnengagedSecondID} {
		rec := trackingGet(t, env, paths.OpenEndpoint.Link(trackingToken(t, env, message)).String())
		require.Equal(t, http.StatusOK, rec.Code)
		env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
		assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(t.Context(), message).OpenedAt)
	}
}
