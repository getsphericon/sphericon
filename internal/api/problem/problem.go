// Package problem renders Problem Details for shared middleware and handwritten endpoints.
package problem

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

const (
	UnavailableRetryAfter = response.UnavailableRetryAfter
	UnknownProperty       = response.UnknownProperty
	FieldRequired         = response.FieldRequired
)

type Error = response.Error

func Middleware[H any](next http.Handler) http.Handler { return response.Middleware[H](next) }
func Request(ctx context.Context) *http.Request        { return response.Request(ctx) }
func DevDebug(next http.Handler) http.Handler          { return response.DevDebug(next) }
func StatusCode(status int) validation.Code            { return response.StatusCode(status) }

// WriteFailure renders the Problem Details shared middleware and handwritten endpoints own.
func WriteFailure(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := problemDetails(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// WriteRateLimited sends a 429 with the wait provided by the limiter.
func WriteRateLimited(ctx context.Context, w http.ResponseWriter) {
	WriteFailure(ctx, w, response.RateLimited(w.Header()))
}

// ErrorHandler renders errors on hand-written endpoints.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	WriteFailure(ctx, w, response.Of(ctx, err))
}

// WriteDetail sends a Problem Details body for a status and message.
func WriteDetail(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	WriteFailure(ctx, w, response.Body(status, detail))
}
