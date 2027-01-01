package server_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/server"
)

func TestSurfaceOf(t *testing.T) {
	cases := []struct {
		path string
		want server.Surface
	}{
		{applink.At(paths.Site, "session").String(), server.SurfaceSite},
		{paths.Site + "/", server.SurfaceSite},
		{applink.At(paths.Staff, "session").String(), server.SurfaceStaff},
		{paths.StaffJobs, server.SurfaceStaff},
		{paths.StaffJobsRoot, server.SurfaceStaff},
		{applink.At(paths.API, "contacts").String(), server.SurfaceExternal},
		{applink.At(paths.Service, "organizations").String(), server.SurfaceService},
		{applink.At(paths.Collect, "events").String(), server.SurfaceCollect},
		{applink.At(paths.Forms, "submissions").String(), server.SurfaceForms},
		{"/t.js", server.SurfaceTracker},
		{paths.Links, server.SurfaceLinks},
		{paths.LinkOpen + "token", server.SurfaceLinks},
		{paths.LinkClick + "token", server.SurfaceLinks},
		{paths.LinkUnsubscribe + "token", server.SurfaceLinks},
		{paths.LinkConfirm + "token", server.SurfaceLinks},
		{paths.ShortLink + "token", server.SurfaceLinks},
		{paths.Hooks + "key", server.SurfaceHooks},
		{paths.Sources + "platform", server.SurfaceSources},
		{paths.MCP, server.SurfaceMCP},
		{"/oauth/token", server.SurfaceOAuth},
		{"/.well-known/oauth-authorization-server", server.SurfaceOAuth},
		{paths.Media + "key", server.SurfaceMedia},
		{paths.Healthz, server.SurfaceProbe},
		{paths.Readyz, server.SurfaceProbe},
		{paths.TLSAsk, server.SurfaceTLSAsk},

		// The metrics are served by their own listener, not by this package.
		{paths.Metrics, server.SurfaceApp},
		{"/", server.SurfaceApp},
		{"/contacts", server.SurfaceApp},

		// A prefix without its trailing slash, a longer word, another case, a longer exact path.
		{paths.Site, server.SurfaceApp},
		{paths.Staff, server.SurfaceApp},
		{paths.API, server.SurfaceApp},
		{paths.API + "xyz", server.SurfaceApp},
		{paths.Collect, server.SurfaceApp},
		{paths.Forms, server.SurfaceApp},
		{"/e", server.SurfaceApp},
		{"/UI/session", server.SurfaceApp},
		{"/API/contacts", server.SurfaceApp},
		{paths.MCP + "/", server.SurfaceApp},
		{paths.Healthz + "/", server.SurfaceApp},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, server.SurfaceOf(c.path), c.path)
	}
}

func TestEverythingUnderAPrefixIsOfItsSurface(t *testing.T) {
	prefixes := map[string]server.Surface{
		paths.Site + "/":    server.SurfaceSite,
		paths.Staff + "/":   server.SurfaceStaff,
		paths.API + "/":     server.SurfaceExternal,
		paths.Service + "/": server.SurfaceService,
		paths.Collect + "/": server.SurfaceCollect,
		paths.Forms + "/":   server.SurfaceForms,
		paths.Links:         server.SurfaceLinks,
		paths.ShortLink:     server.SurfaceLinks,
		paths.Hooks:         server.SurfaceHooks,
		paths.Sources:       server.SurfaceSources,
		paths.OAuth:         server.SurfaceOAuth,
		paths.WellKnown:     server.SurfaceOAuth,
		paths.Media:         server.SurfaceMedia,
	}
	rapid.Check(t, func(t *rapid.T) {
		prefix := rapid.SampledFrom(slices.Sorted(maps.Keys(prefixes))).Draw(t, "prefix")
		rest := rapid.String().Draw(t, "rest")

		got := server.SurfaceOf(prefix + rest)

		assert.Equal(t, prefixes[prefix], got)
	})
}
