// Package serviceerror renders failures for the Service API.
package serviceerror

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror/mapping"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Service handler failure.
func NewError(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &serviceapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(problemmap.ProblemMembers(f))}
}

// ErrorHandler renders errors raised by the generated Service server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Service contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(problemmap.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
