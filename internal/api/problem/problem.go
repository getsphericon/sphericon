// Package problem renders Problem Details for shared middleware and handwritten endpoints.
package problem

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

// WriteFailure renders the Problem Details shared middleware and handwritten endpoints own.
func WriteFailure(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := problemDetails(f)
	response.Write(ctx, w, f, &p)
}

// WriteRateLimited sends a 429 with the wait provided by the limiter.
func WriteRateLimited(ctx context.Context, w http.ResponseWriter) {
	WriteFailure(ctx, w, response.RateLimited(ctx, w.Header()))
}

// ErrorHandler renders errors on hand-written endpoints.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	WriteFailure(ctx, w, response.Of(ctx, err))
}

// WriteDetail sends a Problem Details body for a status and message.
func WriteDetail(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	WriteFailure(ctx, w, response.Body(status, detail))
}
