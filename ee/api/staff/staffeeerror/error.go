// Package staffeeerror renders failures for the Enterprise Staff API.
package staffeeerror

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror/mapping"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Enterprise Staff handler failure.
func NewError(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffeeapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(problemmap.ProblemMembers(f))}
}

// ErrorHandler renders errors raised by the generated Enterprise Staff server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Enterprise Staff contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(problemmap.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
