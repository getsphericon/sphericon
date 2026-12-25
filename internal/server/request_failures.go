package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror"
	"github.com/getsphericon/sphericon/internal/api/problem"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

func siteRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, paths.Site+"/")
}

func externalRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, paths.API+"/")
}

// The internal listener mounts the Service renderer only when its surface is present.
type requestFailures struct {
	service ServiceSurface
}

// write renders failures from middleware that runs before the surface handler.
func (failures requestFailures) write(ctx context.Context, w http.ResponseWriter, r *http.Request, f response.Failure) {
	switch {
	case failures.service != nil && strings.HasPrefix(r.URL.Path, paths.Service+"/"):
		failures.service.WriteFailure(ctx, w, f)
	case siteRequest(r):
		siteerror.Write(ctx, w, f)
	case externalRequest(r):
		externalproblem.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, paths.Collect+"/"):
		collecterror.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, paths.Forms+"/"):
		formerror.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, paths.Staff+"/"):
		stafferror.Write(ctx, w, f)
	default:
		problem.WriteFailure(ctx, w, f)
	}
}

// limitRequests sends a pre-handler refusal through its surface's renderer.
func (failures requestFailures) limitRequests(limiter *ratelimit.Limiter) func(http.Handler) http.Handler {
	return limiter.Middleware(func(w http.ResponseWriter, r *http.Request) {
		failures.write(r.Context(), w, r, response.RateLimited(r.Context(), w.Header()))
	})
}
