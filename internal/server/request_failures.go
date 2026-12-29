package server

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror"
	"github.com/getsphericon/sphericon/internal/api/problem"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
)

// The internal listener mounts the Service renderer only when its surface is present.
type requestFailures struct {
	service ServiceSurface
}

// write renders failures from middleware that runs before the surface handler.
func (failures requestFailures) write(ctx context.Context, w http.ResponseWriter, r *http.Request, f response.Failure) {
	switch SurfaceOf(r.URL.Path) {
	case SurfaceService:
		if failures.service != nil {
			failures.service.WriteFailure(ctx, w, f)
			return
		}
		problem.WriteFailure(ctx, w, f)
	case SurfaceSite:
		siteerror.Write(ctx, w, f)
	case SurfaceExternal:
		externalproblem.Write(ctx, w, f)
	case SurfaceCollect:
		collecterror.Write(ctx, w, f)
	case SurfaceForms:
		formerror.Write(ctx, w, f)
	case SurfaceStaff:
		stafferror.Write(ctx, w, f)
	case SurfaceTracker, SurfaceLinks, SurfaceHooks, SurfaceSources, SurfaceMCP, SurfaceOAuth, SurfaceMedia,
		SurfaceProbe, SurfaceTLSAsk, SurfaceApp:
		problem.WriteFailure(ctx, w, f)
	}
}

// limitRequests sends a pre-handler refusal through its surface's renderer.
func (failures requestFailures) limitRequests(limiter *ratelimit.Limiter) func(http.Handler) http.Handler {
	return limiter.Middleware(func(w http.ResponseWriter, r *http.Request) {
		failures.write(r.Context(), w, r, response.RateLimited(r.Context(), w.Header()))
	})
}
