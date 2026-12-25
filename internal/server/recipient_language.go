package server

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// recipientPaths are where a page or a form a recipient opens sends its requests: the Preference
// page's and the confirmation page's operations, and the On-site forms.
var recipientPaths = []string{paths.Site + "/preferences/", paths.Site + "/confirmations/", paths.Forms + "/"}

// consolePaths are where the console and the Staff console send their requests, answered in the
// Instance's language.
var consolePaths = []string{paths.Site + "/", paths.Staff + "/"}

// requestLanguage answers a request in the language of its reader (ADR 0381), refusals of the
// middleware and of the handlers alike: a recipient's page in the browser's, which it sends as
// Accept-Language, the console in the Instance's, and everything else, whose readers are programs
// and agents (the external API, MCP, the tracker, the hooks), in English.
func requestLanguage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		under := func(prefix string) bool { return strings.HasPrefix(r.URL.Path, prefix) }
		switch {
		case slices.ContainsFunc(recipientPaths, under):
			r = r.WithContext(i18n.WithRequested(r.Context(), i18n.Preferred(r.Header.Get("Accept-Language"))))
		case !slices.ContainsFunc(consolePaths, under):
			r = r.WithContext(i18n.WithEnglish(r.Context()))
		}
		next.ServeHTTP(w, r)
	})
}

// faultDetail is what a server fault or a timeout says: english, or the plain failure message for a
// recipient who reads another language.
func faultDetail(ctx context.Context, english string) string {
	if l, ok := i18n.Requested(ctx); ok && l != i18n.English {
		return i18n.TIn(l, i18n.ErrorsServerFault, nil)
	}
	return english
}
