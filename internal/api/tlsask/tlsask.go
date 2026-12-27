// Package tlsask answers the edge's on-demand TLS question (ADR 0038), a driver beside the API
// surfaces (ADR 0111) that only the internal listener mounts: GET ?domain=<host> is 200 only when
// the host is a Tracking domain whose DNS is verified (dns_verified or serving, retired ones
// included) of a live Workspace, and 404 for anything else (pending, unknown, malformed).
package tlsask

import (
	"errors"
	"net/http"

	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
)

// New is the handler of the question.
func New(domains *trackingdomains.Module) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := domains.HostWorkspace(r.Context(), r.URL.Query().Get("domain"))
		switch {
		case errors.Is(err, trackingdomains.ErrHostNotServed):
			http.NotFound(w, r)
		case err != nil:
			http.Error(w, "lookup failed", http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusOK)
		}
	})
}
