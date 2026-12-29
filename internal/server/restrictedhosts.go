package server

import (
	"net/http"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// restrictedHost is a host of the Instance's own that serves only what it is for, never the app's
// sign-in (ADR 0362). Every host answers the health probes.
type restrictedHost struct {
	paths []string
	// root answers the bare address; nil is a 404.
	root http.Handler
}

// restrictedHosts are the link and the ingest host by name, when they are apart from the app's. A host
// given to several of the origin settings serves the paths of each.
func restrictedHosts(cfg *config.Config) map[string]restrictedHost {
	hosts := map[string]restrictedHost{}
	app := cfg.AppURL.Host()
	if host := cfg.LinkOrigin().Host(); host != app {
		hosts[host] = restrictedHost{paths: append(slices.Clone(paths.LinkPrefixes), paths.Media), root: linkHostRoot(cfg.SupportEmail)}
	}
	if host := cfg.IngestOrigin().Host(); host != app {
		h := hosts[host]
		h.paths = append(h.paths, paths.Hooks, paths.Sources)
		hosts[host] = h
	}
	// Not a map by host: the tracker and MCP may share one.
	for _, more := range []struct {
		host  string
		paths []string
	}{
		{cfg.TrackerURL.Host(), []string{paths.Collect + "/"}},
		{cfg.MCPURL.Host(), []string{paths.MCP, paths.WellKnown}},
	} {
		if h, ok := hosts[more.host]; ok {
			h.paths = append(h.paths, more.paths...)
			hosts[more.host] = h
		}
	}
	return hosts
}

func (h restrictedHost) route(w http.ResponseWriter, r *http.Request, next http.Handler) {
	path := r.URL.Path
	switch {
	case path == paths.Healthz, path == paths.Readyz,
		slices.ContainsFunc(h.paths, func(prefix string) bool { return strings.HasPrefix(path, prefix) }):
		next.ServeHTTP(w, r)
	case path == "/" && h.root != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead):
		h.root.ServeHTTP(w, r)
	default:
		http.NotFound(w, r)
	}
}

// linkHostRoot says what the address in a message is and where to report abuse, as the M3AAWG sender
// practices ask of every domain a message names. supportEmail is empty when the operator set none.
func linkHostRoot(supportEmail string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A page a person opens in a browser is in the browser's language (ADR 0381).
		l := i18n.Preferred(r.Header.Get("Accept-Language"))
		text := i18n.TIn(l, i18n.LinkHostAbout, nil)
		if supportEmail != "" {
			text += "\n" + i18n.TIn(l, i18n.LinkHostReportAbuse, map[string]any{"Email": supportEmail})
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Robots-Tag", "noindex")
		// The text is the catalog's and the operator's own support address, served as text/plain with nosniff.
		_, _ = w.Write([]byte(text + "\n")) //nolint:gosec // G705: nothing of the request is written, only which catalog is read.
	})
}
