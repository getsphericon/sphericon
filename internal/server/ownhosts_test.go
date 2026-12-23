package server_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A link or an ingest host apart from the app's serves its own paths and never the app (ADR 0362). A
// host given to several of the origin settings serves the paths of each.
func TestAHostOfItsOwnServesOnlyItsPaths(t *testing.T) {
	type request struct{ method, path string }
	link, unsubscribe := request{http.MethodGet, "/e/o/token"}, request{http.MethodPost, "/e/u/token"}
	hook, source := request{http.MethodPost, "/hooks/unknown"}, request{http.MethodPost, "/sources/segment"}
	collect, mcp := request{http.MethodPost, "/collect/events"}, request{http.MethodPost, "/mcp"}
	app := []request{{http.MethodGet, "/sign-in"}, {http.MethodGet, "/api/contacts"}, {http.MethodGet, "/site/me"}, {http.MethodGet, "/oauth/authorize"}}
	all := append([]request{link, unsubscribe, hook, source, collect, mcp}, app...)

	apart := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.LinkURL, c.IngestURL = "https://links.example", "https://ingest.example"
	}))
	const public = "https://public.example"
	one := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.LinkURL, c.IngestURL, c.TrackerURL, c.MCPURL = public, public, public, public
	}))
	for name, c := range map[string]struct {
		env    *testhelper.TestEnv
		host   string
		serves []request
	}{
		"the link host":   {apart, "links.example", []request{link, unsubscribe}},
		"the ingest host": {apart, "ingest.example", []request{hook, source}},
		"a shared host":   {one, "public.example", []request{link, unsubscribe, hook, source, collect, mcp}},
	} {
		t.Run(name, func(t *testing.T) {
			served := lo.Filter(all, func(asked request, _ int) bool {
				return hostReq(c.env, asked.method, c.host, asked.path).Body.String() != "404 page not found\n"
			})
			health := hostReq(c.env, http.MethodGet, c.host, "/healthz")

			assert.Equal(t, c.serves, served)
			assert.Equal(t, http.StatusOK, health.Code)
		})
	}
}

// The bare link host says what it is and where to report abuse; the ingest host has no page.
func TestTheLinkHostsRootNamesTheAbuseContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.LinkURL, c.IngestURL, c.SupportEmail = "https://links.example", "https://ingest.example", "abuse@example.com"
	}))

	link := hostReq(env, http.MethodGet, "links.example", "/")
	ingest := hostReq(env, http.MethodGet, "ingest.example", "/")

	page, robots := link.Body.String(), link.Header().Get("X-Robots-Tag")
	assert.Equal(t, http.StatusOK, link.Code)
	assert.Contains(t, page, "abuse@example.com")
	assert.Equal(t, "noindex", robots)
	assert.Equal(t, http.StatusNotFound, ingest.Code)
}
