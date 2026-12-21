// Package stafferror renders failures for the Staff API.
package stafferror

import (
	"context"
	"net/http"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror/mapping"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Staff handler failure.
func NewError(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(problemmap.ProblemMembers(f))}
}

// ErrorHandler renders errors raised by the generated Staff server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Staff contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(problemmap.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
