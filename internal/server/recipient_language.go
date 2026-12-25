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

// recipientLanguage answers such a request in the browser's language, which it sends as
// Accept-Language (ADR 0381), refusals of the middleware and of the handlers alike.
func recipientLanguage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slices.ContainsFunc(recipientPaths, func(prefix string) bool { return strings.HasPrefix(r.URL.Path, prefix) }) {
			r = r.WithContext(i18n.WithRequested(r.Context(), i18n.Preferred(r.Header.Get("Accept-Language"))))
		}
		next.ServeHTTP(w, r)
	})
}

// faultDetail is what a server fault or a timeout says: english, or the plain failure message for a
// recipient who reads another language.
func faultDetail(ctx context.Context, english string) string {
	if l := i18n.Of(ctx); l != i18n.English {
		return i18n.TIn(l, i18n.ErrorsServerFault, nil)
	}
	return english
}
