// Package formerror renders failures for the Forms API.
package formerror

import (
	"context"
	"errors"
	"net/http"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Forms handler failure.
func NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, public(err))
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(f)}
}

// ErrorHandler renders errors raised by the generated Forms server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Forms contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// public is err as a visitor's browser may see it: a key that opens nothing reads as a page that
// does not exist, and a refused submission says whether it can be corrected.
func public(err error) error {
	switch {
	case errors.Is(err, auth.ErrUnauthorized):
		return &problem.Error{Status: http.StatusNotFound, Detail: http.StatusText(http.StatusNotFound)}
	case errors.Is(err, onsiteforms.ErrProof), errors.Is(err, onsiteforms.ErrAnswers):
		return &problem.Error{Status: http.StatusBadRequest, Detail: err.Error()}
	case errors.Is(err, onsiteforms.ErrSubmissionClosed):
		return &problem.Error{Status: http.StatusGone, Detail: "This form is no longer accepting submissions."}
	}
	return err
}
