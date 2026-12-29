package server

import (
	"net/http"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
)

// changeSource marks a request with what makes the changes it publishes, by its path (ADR 0421). A
// surface of several credentials is marked where the credential is read (internal/api/auth).
func changeSource(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if kind := changeSourceKind(r.URL.Path); kind != "" {
			r = r.WithContext(events.WithChangeSource(r.Context(), events.ChangeSource{Kind: kind}))
		}
		next.ServeHTTP(w, r)
	})
}

// changeSourceKind is what makes the changes of a request to path, empty where the path alone does not say
// it or where the app only takes a provider's or a connected service's report, which is `system`.
func changeSourceKind(path string) changesource.Kind {
	switch SurfaceOf(path) {
	case SurfaceSite:
		if calledByRecipient(path) {
			return changesource.Contact
		}
		return changesource.User
	case SurfaceStaff, SurfaceService:
		return changesource.Staff
	case SurfaceCollect, SurfaceForms, SurfaceLinks:
		return changesource.Contact
	case SurfaceExternal, SurfaceMCP, SurfaceHooks, SurfaceSources, SurfaceOAuth, SurfaceTracker, SurfaceMedia,
		SurfaceProbe, SurfaceTLSAsk, SurfaceApp:
	}
	return ""
}
