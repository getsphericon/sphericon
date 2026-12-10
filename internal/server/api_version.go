package server

import (
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/kernel/apiversion"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrUnknownAPIVersion refuses a Sphericon-Version header that names a version the API does not have.
var ErrUnknownAPIVersion = validation.Refuse("api version: the Sphericon-Version header names an unknown version",
	i18n.ErrorsUnknownApiVersion).Coded(validation.CodeUnknownApiVersion)

// APIVersionHeader answers every request of the external API with the Sphericon-Version header,
// the version it is answered at (ADR 0222): the one the request names, else its credential's pin
// (the authentication reports it, apiversion.Pin), else the current one. A version the API does not
// have is refused with 400 before anything runs. It sits inside problem.Middleware, which answers
// the refusal.
func APIVersionHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested := r.Header.Get(apiversion.Header)
		if requested != "" && !apiversion.Known(requested) {
			// The refusal is answered at the current version: it was made at none the client named.
			ctx := apiversion.Begin(r.Context(), w.Header(), "")
			problem.ErrorHandler(ctx, w, r, ErrUnknownAPIVersion)
			return
		}
		ctx := apiversion.Begin(r.Context(), w.Header(), requested)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
