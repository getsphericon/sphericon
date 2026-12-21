// Package formerror renders failures for the Forms API.
package formerror

import (
	"context"
	"net/http"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/server/formresources/formerror/mapping"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Forms handler failure.
func NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(problemmap.ProblemMembers(f))}
}

// ErrorHandler renders errors raised by the generated Forms server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Forms contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(problemmap.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
