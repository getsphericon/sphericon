package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"entgo.io/ent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

const edgeHeader = "X-Edge-Host"

// The tracker's own host and a name that cannot be a Tracking domain cost the gate no query: the
// tracker's traffic is the heaviest the Instance takes.
func TestTrackingHostGateLooksUpOnlyNamesThatCanBeATrackingDomain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackerURL = "https://t.sphericon.example" }))
	lookups := 0
	env.Unscoped.TrackingDomain.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			lookups++
			return next.Query(ctx, q)
		})
	}))

	for _, host := range []string{"t.sphericon.example", "203.0.113.9", "localhost", "umbrella.test"} {
		hostReq(env, http.MethodGet, host, "/healthz")
	}
	assert.Zero(t, lookups)

	hostReq(env, http.MethodGet, fixtures.TrackingDomainServingHost, "/healthz")
	assert.Equal(t, 1, lookups, "a candidate host is looked up")
}

// Each of the Instance's own hosts reaches its handler with no query for a Tracking domain. Through
// the edge's header, which is for customers' hosts, only the app's and the hosts that serve their own
// paths are answered.
func TestTrackingHostGateLooksUpNoOwnHost(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.AppURL, c.APIURL = "https://app.sphericon.example", "https://api.sphericon.example"
		c.MCPURL, c.TrackerURL = "https://mcp.sphericon.example", "https://t.sphericon.example"
		c.FormURL, c.LinkURL = "https://forms.sphericon.example", "https://links.sphericon.example"
		c.IngestURL, c.MediaURL = "https://ingest.sphericon.example", "https://media.sphericon.example"
		c.TrackingHostHeader = edgeHeader
	}))
	asked := ""
	var lookedUp []string
	env.Unscoped.TrackingDomain.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			lookedUp = append(lookedUp, asked)
			return next.Query(ctx, q)
		})
	}))

	for host, throughEdge := range map[string]int{
		"app.sphericon.example":    http.StatusOK,
		"links.sphericon.example":  http.StatusOK,
		"ingest.sphericon.example": http.StatusOK,
		"api.sphericon.example":    http.StatusNotFound,
		"mcp.sphericon.example":    http.StatusNotFound,
		"t.sphericon.example":      http.StatusNotFound,
		"forms.sphericon.example":  http.StatusNotFound,
		"media.sphericon.example":  http.StatusNotFound,
	} {
		asked = host
		direct := hostReq(env, http.MethodGet, host, "/healthz")
		edge := viaPeer(env, "127.0.0.1:4444", host)

		assert.Equalf(t, http.StatusOK, direct.Code, "%s", host)
		assert.Equalf(t, throughEdge, edge, "%s through the edge", host)
	}
	assert.Empty(t, lookedUp)
}

func hostReq(env *testhelper.TestEnv, method, host, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	if host != "" {
		req.Host = host
	}
	return env.Serve(req)
}

// A verified Tracking host serves the link paths, scoped to its own Workspace, and no other
// surface of the Instance (ADR 0038).
func TestTrackingHostScopesLinkPathsToItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker
	host := fixtures.TrackingDomainServingHost

	unsubFor := func(ws int64) string {
		full, err := tr.UnsubscribeURL(linktarget.Unsubscribe{
			Channel: channels.Email,
			Source:  sendingsource.Broadcasts(), Destination: "pat@umbrella.test", WorkspaceID: ws,
		})
		require.NoError(t, err)
		_, token, _ := strings.Cut(full, "/e/u/")
		return paths.UnsubscribeEndpoint.Link(token).String()
	}
	own := unsubFor(fixtures.UmbrellaID)

	// The page link redirects to the Instance's own host with the same token.
	resp := hostReq(env, http.MethodGet, host, own)
	page, err := url.Parse(resp.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.Equal(t, pagelinks.Preferences().On(origin.Origin(env.AppURL)), page.Scheme+"://"+page.Host+page.Path)
	assert.Equal(t, strings.TrimPrefix(own, "/e/u/"), page.Query().Get("token"))

	// The one-click POST opts the destination out in the host's Workspace.
	resp = hostReq(env, http.MethodPost, host, own)
	assert.Equal(t, http.StatusNoContent, resp.Code)
	ok, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.UmbrellaID), unsubscribe.DestinationEQ("pat@umbrella.test"),
		unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, ok)

	// Another Workspace's token is a 404 here, GET and POST.
	foreign := unsubFor(fixtures.AcmeID)
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, host, foreign).Code)
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodPost, host, foreign).Code)

	// Confirm links redirect to the Instance's host too.
	confirmURL, err := tr.ConfirmURL(linktarget.Confirmation{Destination: "pat@umbrella.test", WorkspaceID: fixtures.UmbrellaID, ContactID: 1})
	require.NoError(t, err)
	_, ctoken, _ := strings.Cut(confirmURL, "/e/confirm/")
	resp = hostReq(env, http.MethodGet, host, paths.ConfirmEndpoint.Link(ctoken).String())
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.True(t, strings.HasPrefix(resp.Header().Get("Location"), pagelinks.Confirm().With(url.Values{"token": {""}}).On(origin.Origin(env.AppURL))))

	// Open and click of a recipient of another Workspace are a 404.
	rtoken, err := tr.Token(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, host, paths.OpenEndpoint.Link(rtoken).String()).Code)
	clickLink, err := tr.ClickURL(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID), "https://example.com")
	require.NoError(t, err)
	_, ctok, _ := strings.Cut(clickLink, "/e/c/")
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, host, paths.ClickEndpoint.Link(ctok).String()).Code)
	// On the Instance's own host the same recipient still works.
	assert.Equal(t, http.StatusFound, hostReq(env, http.MethodGet, "", paths.ClickEndpoint.Link(ctok).String()).Code)

	// Everything else is a 404: the SPA, the API prefixes, sign-in, probes.
	for _, p := range []string{"/", "/login", "/ui/workspaces", "/api/contacts", "/mcp", "/healthz", "/ui-staff/me"} {
		assert.Equalf(t, http.StatusNotFound, hostReq(env, http.MethodGet, host, p).Code, "path %s", p)
	}
}

// A verified Tracking host serves the collect API for its own Workspace's key only.
func TestTrackingHostScopesCollectToItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	collect := func(host, key string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/events", strings.NewReader(`{"sentAt":"2026-01-01T00:00:00Z","events":[{"visitorId":"v1","clientEventId":"id-v1","action":"test.event"}]}`))
		req.Host = host
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Collect-Key", key)
		req.Header.Set("Origin", "https://customer.example")
		w := env.Serve(req)
		assert.Equal(t, "https://customer.example", w.Header().Get("Access-Control-Allow-Origin"))
		return w.Code
	}

	// A host serves Collect from dns_verified on. A retired host still accepts requests
	// from existing installations (ADR 0071).
	for host, key := range map[string]string{
		fixtures.TrackingDomainServingHost:     fixtures.UmbrellaCollectKey,
		fixtures.TrackingDomainRetiredHost:     fixtures.UmbrellaCollectKey,
		fixtures.TrackingDomainDNSVerifiedHost: fixtures.InitechCollectKey,
	} {
		script := hostReq(env, http.MethodGet, host, "/t.js")
		assert.Equalf(t, http.StatusNotFound, script.Code, "script on %s", host)
		assert.Equalf(t, http.StatusOK, collect(host, key), "the host's own key on %s", host)
		assert.Equalf(t, http.StatusUnauthorized, collect(host, fixtures.AcmeCollectKey), "another Workspace's key on %s is refused like a wrong one", host)
	}
}

// The probe is served on a dns_verified host as well, with a value tied to the host.
func TestTrackingHostServesTheProbeValue(t *testing.T) {
	env := testhelper.Setup(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)

	for _, host := range []string{fixtures.TrackingDomainServingHost, fixtures.TrackingDomainDNSVerifiedHost, fixtures.TrackingDomainRetiredHost} {
		resp := hostReq(env, http.MethodGet, host+":443", trackingdomains.ProbePath)
		assert.Equal(t, http.StatusOK, resp.Code)
		assert.Equal(t, trackingdomains.ProbeValue(cfg.JWTSecret, host), resp.Body.String())
	}
	assert.NotEqual(t,
		trackingdomains.ProbeValue(cfg.JWTSecret, fixtures.TrackingDomainServingHost),
		trackingdomains.ProbeValue(cfg.JWTSecret, fixtures.TrackingDomainDNSVerifiedHost))

	// A pending host is not a Tracking host: the request falls through as any other.
	pending := fixtures.TrackingDomainReplacementHost
	resp := hostReq(env, http.MethodGet, pending, trackingdomains.ProbePath)
	assert.NotEqual(t, trackingdomains.ProbeValue(cfg.JWTSecret, pending), resp.Body.String())
}

// viaPeer serves GET /healthz from a peer address, with the host header set when given.
// Through the edge's header the tracker paths are scoped to the host's Workspace too (ADR 0059).
func TestTrackingHostFromTheEdgeServesTheTrackerForItsWorkspaceOnly(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackingHostHeader = edgeHeader }))
	host := fixtures.TrackingDomainServingHost

	collect := func(key string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/events", strings.NewReader(`{"sentAt":"2026-01-01T00:00:00Z","events":[{"visitorId":"v1","clientEventId":"id-v1","action":"test.event"}]}`))
		req.RemoteAddr = "127.0.0.1:4444"
		req.Header.Set(edgeHeader, host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Collect-Key", key)
		w := env.Serve(req)
		return w.Code
	}
	assert.Equal(t, http.StatusOK, collect(fixtures.UmbrellaCollectKey))
	assert.Equal(t, http.StatusUnauthorized, collect(fixtures.AcmeCollectKey))
}

func viaPeer(env *testhelper.TestEnv, peer, header string) int {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil)
	req.RemoteAddr = peer
	if header != "" {
		req.Header.Set(edgeHeader, header)
	}
	w := env.Serve(req)
	return w.Code
}

// By default only loopback is the edge: a private-range peer of a shared network is not.
func TestTrackingHostHeaderIsTrustedOnlyFromLoopbackByDefault(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackingHostHeader = edgeHeader }))
	host := fixtures.TrackingDomainServingHost

	// From the edge the header selects the tracking host: /healthz is not a link path.
	assert.Equal(t, http.StatusNotFound, viaPeer(env, "127.0.0.1:4444", host))
	assert.Equal(t, http.StatusNotFound, viaPeer(env, "[::1]:4444", host))
	// An unverified host named by the edge is a 404, never the SPA.
	assert.Equal(t, http.StatusNotFound, viaPeer(env, "127.0.0.1:4444", "t.nobody.test"))
	// From any other peer, private ranges included, the header is ignored.
	assert.Equal(t, http.StatusOK, viaPeer(env, "10.1.2.3:4444", host))
	assert.Equal(t, http.StatusOK, viaPeer(env, "203.0.113.9:4444", host))
	// No header: the connection's Host rules.
	assert.Equal(t, http.StatusOK, viaPeer(env, "127.0.0.1:4444", ""))
}

// An operator lists their proxy's range explicitly, and only that range is trusted.
func TestTrackingHostHeaderIsTrustedFromTheConfiguredRanges(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.TrackingHostHeader = edgeHeader
		c.TrackingEdgeCIDRs = []netip.Prefix{netip.MustParsePrefix("10.1.0.0/16")}
	}))
	host := fixtures.TrackingDomainServingHost

	assert.Equal(t, http.StatusNotFound, viaPeer(env, "10.1.2.3:4444", host))
	assert.Equal(t, http.StatusOK, viaPeer(env, "10.2.2.3:4444", host))
	assert.Equal(t, http.StatusOK, viaPeer(env, "127.0.0.1:4444", host))
}

// A short link names its Workspace through its token: it redirects on the Instance's own host and on
// its own Workspace's Tracking host, and is not found on another Workspace's (ADR 0038, 0083), as a
// link that is not there is.
func TestAShortLinkIsServedOnlyToItsOwnWorkspacesHosts(t *testing.T) {
	env := testhelper.Setup(t)
	path := paths.ShortLinkEndpoint.Link(env.Unscoped.TrackedLink.GetX(t.Context(), fixtures.TrackedLinkAcmeID).Token).String()

	own := hostReq(env, http.MethodGet, "", path)
	assert.Equal(t, http.StatusFound, own.Code)
	assert.Equal(t, fixtures.TrackedLinkAcmeURL, own.Header().Get("Location"))

	foreign := hostReq(env, http.MethodGet, fixtures.TrackingDomainServingHost, path)
	assert.Equal(t, http.StatusNotFound, foreign.Code, "Umbrella's Tracking host does not serve Acme's link")

	unknown := hostReq(env, http.MethodGet, "", "/c/no-such-token")
	assert.Equal(t, http.StatusNotFound, unknown.Code)
}

// A short link keeps working whatever its message's age (ADR 0215): a thousand days on, it still
// redirects to its destination.
func TestAShortLinkOfAnOldMessageRedirects(t *testing.T) {
	later := time.Now().Add(1000 * 24 * time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return later }))
	path := paths.ShortLinkEndpoint.Link(env.Unscoped.TrackedLink.GetX(t.Context(), fixtures.TrackedLinkAcmeID).Token).String()

	resp := hostReq(env, http.MethodGet, "", path)

	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, fixtures.TrackedLinkAcmeURL, resp.Header().Get("Location"))
}

// An email's click link carries its destination and its Workspace, so it redirects on its own
// Workspace's Tracking host even when it names no message there, recording nothing.
func TestAnEmailLinkOfNoMessageStillRedirects(t *testing.T) {
	env := testhelper.Setup(t)
	tr := env.Tracker
	link, err := tr.ClickURL(messagetoken.Message{WorkspaceID: fixtures.UmbrellaID, ID: 999999}, "https://example.com/old")
	require.NoError(t, err)
	_, token, _ := strings.Cut(link, "/e/c/")

	resp := hostReq(env, http.MethodGet, fixtures.TrackingDomainServingHost, paths.ClickEndpoint.Link(token).String())
	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, "https://example.com/old", resp.Header().Get("Location"))
	queued := env.QueuedEnvelopes(t)
	assert.Empty(t, queued, "a click on no message records nothing")
}

// The Event sources' intake is the API host's door (ADR 0236): a Tracking host answers its paths 404,
// whatever Key is sent.
func TestTrackingHostDoesNotServeTheEventSources(t *testing.T) {
	env := testhelper.Setup(t)

	for _, path := range []string{"/sources/segment", "/sources/rudderstack"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(`{"type":"track"}`))
		req.Host = fixtures.TrackingDomainServingHost
		req.Header.Set("Authorization", "Bearer omes_starksegment_stark-segment-secret-0000000000000000000")
		rec := env.Serve(req)

		assert.Equal(t, http.StatusNotFound, rec.Code, path)
	}
}
