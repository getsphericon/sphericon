package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/internal/api/problem"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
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
	default:
		problem.WriteFailure(ctx, w, f)
	}
}

// limitRequests uses the same limiter across surfaces and selects the rejection renderer by path.
func limitRequests(limiter *ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		shared := limiter.Middleware(problem.WriteRateLimited)(next)
		external := limiter.Middleware(func(ctx context.Context, w http.ResponseWriter) {
			externalproblem.Write(ctx, w, response.RateLimited(w.Header()))
		})(next)
		site := limiter.Middleware(func(ctx context.Context, w http.ResponseWriter) {
			siteerror.Write(ctx, w, response.RateLimited(w.Header()))
		})(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case siteRequest(r):
				site.ServeHTTP(w, r)
			case externalRequest(r):
				external.ServeHTTP(w, r)
			default:
				shared.ServeHTTP(w, r)
			}
		})
	}
}
