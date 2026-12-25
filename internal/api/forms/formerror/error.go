// Package formerror renders failures for the Forms API.
package formerror

import (
	"context"
	"errors"
	"net/http"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Forms handler failure.
func NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	f := wordRefusedEmail(ctx, err, response.Of(ctx, public(ctx, err)))
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(f)}
}

// ErrorHandler renders errors raised by the generated Forms server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, wordRefusedEmail(ctx, err, response.Of(ctx, err)))
}

// Write renders a classified failure in the Forms contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(f)
	response.Write(ctx, w, f, &p)
}

// public is err as a visitor's browser may see it: a key that opens nothing reads as a page that
// does not exist, and a refused submission says whether it can be corrected.
func public(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, auth.ErrUnauthorized):
		return &response.Error{Status: http.StatusNotFound, Detail: http.StatusText(http.StatusNotFound)}
	case errors.Is(err, onsiteforms.ErrProof), errors.Is(err, onsiteforms.ErrAnswers):
		return &response.Error{Status: http.StatusBadRequest, Detail: err.Error()}
	case errors.Is(err, onsiteforms.ErrSubmissionClosed):
		return &response.Error{Status: http.StatusGone, Detail: i18n.TIn(i18n.Of(ctx), i18n.ErrorsFormClosed, nil)}
	}
	return err
}

// wordRefusedEmail words the refusal of the address a visitor typed, the one field a form shows the
// server's words under: an address the contract's format does not take never reaches the module
// that refuses it, and its decoder's words are English. A module's own refusal is already worded.
func wordRefusedEmail(ctx context.Context, err error, f response.Failure) response.Failure {
	if validation.IsRefusal(err) {
		return f
	}
	for i := range f.Fields {
		if f.Fields[i].Path.Pointer() == "/email" {
			f.Fields[i].Detail = i18n.TIn(i18n.Of(ctx), i18n.ErrorsEmailInvalid, nil)
		}
	}
	return f
}
