package server

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// recipientSitePaths are the parts of the frontend's API that a page a recipient opens calls: the
// Preference page's and the confirmation page's operations.
var recipientSitePaths = []string{paths.Site + "/preferences/", paths.Site + "/confirmations/"}

// calledByRecipient reports whether path is an operation of a recipient's page.
func calledByRecipient(path string) bool {
	return slices.ContainsFunc(recipientSitePaths, func(prefix string) bool { return strings.HasPrefix(path, prefix) })
}

// requestLanguage answers a request in the language of its reader (ADR 0381), refusals of the
// middleware and of the handlers alike: a recipient's page in the browser's, which it sends as
// Accept-Language, the frontend in the Instance's, and everything else, whose readers are programs
// and agents (the external API, MCP, the tracker, the hooks), in English.
func requestLanguage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch SurfaceOf(r.URL.Path) {
		case SurfaceForms:
			r = inBrowserLanguage(r)
		case SurfaceSite:
			if calledByRecipient(r.URL.Path) {
				r = inBrowserLanguage(r)
			}
		case SurfaceStaff:
			// The Instance's, as the request came.
		case SurfaceExternal, SurfaceService, SurfaceCollect, SurfaceTracker, SurfaceLinks, SurfaceHooks,
			SurfaceSources, SurfaceMCP, SurfaceOAuth, SurfaceMedia, SurfaceProbe, SurfaceTLSAsk, SurfaceApp:
			r = r.WithContext(i18n.WithEnglish(r.Context()))
		}
		next.ServeHTTP(w, r)
	})
}

// inBrowserLanguage is r in the language its Accept-Language prefers.
func inBrowserLanguage(r *http.Request) *http.Request {
	return r.WithContext(i18n.WithRequested(r.Context(), i18n.Preferred(r.Header.Get("Accept-Language"))))
}

// faultDetail is what a server fault or a timeout says: english, or the plain failure message for a
// reader of another language.
func faultDetail(ctx context.Context, english string) string {
	if l := i18n.Of(ctx); l != i18n.English {
		return i18n.TIn(l, i18n.ErrorsServerFault, nil)
	}
	return english
}
