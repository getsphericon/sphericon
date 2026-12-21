// Package problem renders refusals for the endpoints that still share Problem Details.
package problem

import (
	"context"
	"net/http"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// CollectRetryAfter is the Retry-After (seconds) of a /collect 503.
const CollectRetryAfter = "5"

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

var mapper mapping.Converter = &mapping.ConverterImpl{}

// WriteFailure serves shared HTTP middleware and hand-written endpoints. Forms provides the
// generated common Problem Details representation for these responses.
func WriteFailure(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Forms(mapping.ProblemMembers(f))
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

// Forms renders the common Problem on the Form host.
func Forms(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Forms(mapping.ProblemMembers(f))}
}

// Collect is the NewError of /collect, which also tells its client to retry: a database that
// cannot be reached, or a connection lost while the event was being written, is a 503 with
// Retry-After, because a retried event is counted once (clientEventId) and a client can send it
// again safely whether or not the first attempt took effect.
func Collect(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		response.SetRetryHeader(ctx, CollectRetryAfter)
	} else {
		f = response.Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Collect(mapping.ProblemMembers(f))}
}

// Staff is the NewError of the core Staff surface.
func Staff(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Staff(mapping.ProblemMembers(f))}
}

// Staffee is the NewError of the Staff console's Enterprise sections.
func Staffee(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffeeapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Staffee(mapping.ProblemMembers(f))}
}

// Service is the NewError of the service endpoints.
func Service(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &serviceapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Service(mapping.ProblemMembers(f))}
}

// FormsErrorHandler renders errors found by the generated Forms server.
func FormsErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	f := response.Of(ctx, err)
	p := mapper.Forms(mapping.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// CollectErrorHandler renders errors found by the generated Collect server.
func CollectErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	f := response.Of(ctx, err)
	p := mapper.Collect(mapping.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// StaffErrorHandler renders errors found by the generated Staff server.
func StaffErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	f := response.Of(ctx, err)
	p := mapper.Staff(mapping.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// StaffeeErrorHandler renders errors found by the generated Staffee server.
func StaffeeErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	f := response.Of(ctx, err)
	p := mapper.Staffee(mapping.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

// ServiceErrorHandler renders errors found by the generated Service server.
func ServiceErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	f := response.Of(ctx, err)
	p := mapper.Service(mapping.ProblemMembers(f))
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}
