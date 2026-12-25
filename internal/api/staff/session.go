package staff

import (
	"errors"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
)

// RequireSession serves next only to a request that carries a valid Staff member session
// (the same cookie and check as the contract's security handler) and answers any other with
// 401. It guards the /ui-staff pages outside the contract, such as the job queue's UI, which the
// ogen server's security handler never sees.
func RequireSession(sessions *staffmembers.Sessions, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(staffmembers.SessionCookie)
		if err != nil {
			problem.WriteDetail(r.Context(), w, http.StatusUnauthorized, "a staff session is required")
			return
		}
		ctx, err := auth.AuthenticateStaff(r.Context(), sessions, cookie.Value)
		if errors.Is(err, staffmembers.ErrUnauthorized) {
			problem.WriteDetail(r.Context(), w, http.StatusUnauthorized, "a staff session is required")
			return
		}
		if err != nil {
			problem.ErrorHandler(r.Context(), w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
