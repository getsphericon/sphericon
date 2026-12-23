package server

import (
	"net/http"

	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// APIVersionHeader answers every request of the external API with the Sphericon-Version header,
// the version it is answered at (ADR 0222): the one the request names, else its credential's pin
// (the authentication reports it, apiversion.Pin), else the current one. A version the API does not
// serve is refused with 400 before anything runs. It sits inside response.Middleware, which answers
// the refusal.
func APIVersionHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, err := apiversion.Begin(r.Context(), w.Header(), apiversion.Version(r.Header.Get(apiversion.Header)))
		if err != nil {
			externalproblem.ErrorHandler(ctx, w, r, validation.UnknownAPIVersion(err))
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
