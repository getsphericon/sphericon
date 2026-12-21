// Package collecterror renders failures for the Collect API.
package collecterror

import (
	"context"
	"net/http"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror/mapping"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
)

// RetryAfter is the delay (seconds) of a Collect database outage.
const RetryAfter = "5"

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Collect handler failure. A database outage or lost connection returns a
// 503 with Retry-After so the client can retry an idempotent event.
func NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		response.SetRetryHeader(ctx, RetryAfter)
	} else {
		f = response.Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(problemmap.ProblemMembers(f))}
}

// ErrorHandler renders errors raised by the generated Collect server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Collect contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(problemmap.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
