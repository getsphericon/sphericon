package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/problem"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/server/formresources/formerror"
)

func siteRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, paths.Site+"/")
}

func externalRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, paths.API+"/")
}

// writeFailure renders failures from middleware that runs before the surface handler.
func writeFailure(ctx context.Context, w http.ResponseWriter, r *http.Request, f response.Failure) {
	switch {
	case siteRequest(r):
		siteerror.Write(ctx, w, f)
	case externalRequest(r):
		externalproblem.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, paths.Collect+"/"):
		collecterror.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, formPrefix+"/"):
		formerror.Write(ctx, w, f)
	case strings.HasPrefix(r.URL.Path, paths.Staff+"/"):
		stafferror.Write(ctx, w, f)
	default:
		problem.WriteFailure(ctx, w, f)
	}
}

// limitRequests sends a pre-handler refusal through its surface's renderer.
func limitRequests(limiter *ratelimit.Limiter) func(http.Handler) http.Handler {
	return limiter.Middleware(func(w http.ResponseWriter, r *http.Request) {
		writeFailure(r.Context(), w, r, response.RateLimited(w.Header()))
	})
}

func limitInternalRequests(limiter *ratelimit.Limiter, surface ServiceSurface) func(http.Handler) http.Handler {
	return limiter.Middleware(func(w http.ResponseWriter, r *http.Request) {
		if surface != nil && strings.HasPrefix(r.URL.Path, paths.Service+"/") {
			surface.WriteFailure(r.Context(), w, response.RateLimited(w.Header()))
			return
		}
		problem.WriteRateLimited(r.Context(), w)
	})
}
