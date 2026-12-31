package server

import (
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// Surface is what a request is for, by its path: a surface the server mounts, or SurfaceApp. It is a
// closed enum (review rule 19): each policy of this package over a surface names every member, so a
// new one is added here, with its path in SurfaceOf, and then in every switch the lint names.
type Surface string

const (
	SurfaceSite     Surface = "site"     // the frontend's API, paths.Site
	SurfaceStaff    Surface = "staff"    // the Staff member API and the job queue's UI, paths.Staff
	SurfaceExternal Surface = "external" // the external API, paths.API
	SurfaceService  Surface = "service"  // an Edition's service endpoints, paths.Service
	SurfaceCollect  Surface = "collect"  // the tracker's ingest API, paths.Collect
	SurfaceForms    Surface = "forms"    // the On-site forms and their scripts, paths.Forms
	SurfaceTracker  Surface = "tracker"  // the browser SDK, trackerScriptPath
	SurfaceLinks    Surface = "links"    // the signed links a message carries, paths.Links and paths.ShortLink
	SurfaceHooks    Surface = "hooks"    // an Integration's inbound hook, paths.Hooks
	SurfaceSources  Surface = "sources"  // the Event sources' intake, paths.Sources
	SurfaceMCP      Surface = "mcp"      // the MCP resource, paths.MCP
	SurfaceOAuth    Surface = "oauth"    // paths.OAuth (the frontend's consent pages too) and paths.WellKnown
	SurfaceMedia    Surface = "media"    // the image route, paths.Media
	SurfaceProbe    Surface = "probe"    // the liveness and readiness probes
	SurfaceTLSAsk   Surface = "tls-ask"  // the edge's on-demand TLS question, paths.TLSAsk
	SurfaceApp      Surface = "app"      // anything else, the app's pages among it
)

// surfacePrefixes are the surfaces that hold everything under a prefix. No prefix starts another.
var surfacePrefixes = []struct {
	prefix  string
	surface Surface
}{
	{paths.Site + "/", SurfaceSite},
	{paths.Staff + "/", SurfaceStaff},
	{paths.API + "/", SurfaceExternal},
	{paths.Service + "/", SurfaceService},
	{paths.Collect + "/", SurfaceCollect},
	{paths.Forms + "/", SurfaceForms},
	{paths.Links, SurfaceLinks},
	{paths.ShortLink, SurfaceLinks},
	{paths.Hooks, SurfaceHooks},
	{paths.Sources, SurfaceSources},
	{paths.OAuth, SurfaceOAuth},
	{paths.WellKnown, SurfaceOAuth},
	{paths.Media, SurfaceMedia},
}

// SurfaceOf is the Surface of a request's decoded path (url.URL.Path), compared byte for byte: a
// prefix without its trailing slash, or in another case, is SurfaceApp.
func SurfaceOf(path string) Surface {
	switch path {
	case paths.Healthz, paths.Readyz:
		return SurfaceProbe
	case paths.MCP:
		return SurfaceMCP
	case paths.TLSAsk:
		return SurfaceTLSAsk
	case trackerScriptPath:
		return SurfaceTracker
	}
	for _, s := range surfacePrefixes {
		if strings.HasPrefix(path, s.prefix) {
			return s.surface
		}
	}
	return SurfaceApp
}
