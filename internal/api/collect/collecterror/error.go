// Package collecterror renders failures for the Collect API.
package collecterror

import (
	"context"
	"net/http"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// RetryAfter is the delay (seconds) of a Collect database outage.
const RetryAfter = "5"

// NewError renders a Collect handler failure. A database outage or lost connection returns a
// 503 with Retry-After so the client can retry an idempotent event.
func NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		response.SetRetryHeader(ctx, RetryAfter)
	} else {
		f = response.Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// Item is the problem of the item of a batch refused with err, its field pointers under at, the
// item's own pointer into the request.
func Item(ctx context.Context, err error, at string) collectapi.ProblemDetails {
	p := render(response.Of(ctx, err))
	for i := range p.Errors {
		p.Errors[i].Pointer = at + p.Errors[i].Pointer
	}
	return p
}

// ErrorHandler renders errors raised by the generated Collect server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Collect contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.Write(ctx, w, f, &p)
}

func render(f response.Failure) collectapi.ProblemDetails {
	p := collectapi.ProblemDetails{
		Code:   problemCode(f.Code, f.Status),
		Status: collectapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  collectapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = collectapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = collectapi.NewOptInt32(*f.RetryAfter)
	}
	if d := f.Debug; d != nil {
		debug := collectapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = collectapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = collectapi.NewOptString(d.RequestID)
		}
		p.Debug = collectapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, collectapi.FieldProblem{Pointer: field.Path.Pointer(), Code: fieldCode(field.Code), Detail: field.Detail})
	}
	return p
}

// Only reasons in the Collect contract can reach a tracker. A new reason falls
// back to the status, then to its class if Collect has no code for that status.
func problemCode(reason validation.Code, status int) collectapi.ProblemCode {
	if code, ok := convert.ParseEnum[collectapi.ProblemCode](string(reason)); ok {
		return code
	}
	if code, ok := statusCodes[status]; ok {
		return code
	}
	if status >= http.StatusInternalServerError {
		return collectapi.ProblemCodeInternalError
	}
	return collectapi.ProblemCodeInvalidRequest
}

func fieldCode(reason validation.Code) collectapi.ProblemCode {
	if code, ok := convert.ParseEnum[collectapi.ProblemCode](string(reason)); ok {
		return code
	}
	return collectapi.ProblemCodeInvalidValue
}
