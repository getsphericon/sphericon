// Package problem renders refusals for the site and the other surfaces that still share its
// legacy problem model. The external driver has a renderer over the same response classification.
package problem

import (
	"context"
	"net/http"
	"time"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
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

// NextRequestAt is the verification mail retry time in the site's whole-second format.
func NextRequestAt(at time.Time) siteapi.OptTimestamp {
	return siteapi.NewOptTimestamp(siteapi.Timestamp(response.NextRequestAt(at)))
}

var mapper mapping.Converter = &mapping.ConverterImpl{}

// Of renders a classified refusal in the site's current format.
func Of(ctx context.Context, err error) (int, *siteapi.ProblemDetails) {
	failure := response.Of(ctx, err)
	return failure.Status, render(failure)
}

func render(f response.Failure) *siteapi.ProblemDetails {
	p := &siteapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: siteapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  siteapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = siteapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = siteapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = siteapi.NewOptTimestamp(siteapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = siteapi.NewOptString(f.Via)
	}
	if f.Debug != nil {
		p.Debug = siteapi.NewOptProblemDebug(renderDebug(f.Debug))
	}
	p.Errors = fieldProblems(f.Fields)
	p.UsedBy = usedBy(f.UsedBy)
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}

// Body is a plain Problem of status, with its generic code and detail.
func Body(status int, detail string) *siteapi.ProblemDetails {
	return render(response.Body(status, detail))
}

// WriteFailure renders a classified failure in the legacy Problem format.
func WriteFailure(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	Write(ctx, w, f.Status, render(f))
}

func WriteRateLimited(ctx context.Context, w http.ResponseWriter) {
	Write(ctx, w, http.StatusTooManyRequests, render(response.RateLimited(w.Header())))
}

func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	status, body := Of(ctx, err)
	Write(ctx, w, status, body)
}

func Write(ctx context.Context, w http.ResponseWriter, status int, body *siteapi.ProblemDetails) {
	if after, ok := body.RetryAfter.Get(); ok {
		response.SetRetryAfter(w, &after)
	}
	response.Write(ctx, w, status, body)
}

func WriteDetail(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	Write(ctx, w, status, Body(status, detail))
}

func Site(ctx context.Context, err error) *siteapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &siteapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: *body}
}

// Forms renders the common Problem on the Form host.
func Forms(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Forms(body)}
}

// Collect is the NewError of /collect, which also tells its client to retry: a database that
// cannot be reached, or a connection lost while the event was being written, is a 503 with
// Retry-After, because a retried event is counted once (clientEventId) and a client can send it
// again safely whether or not the first attempt took effect.
func Collect(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := http.StatusServiceUnavailable, Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		response.SetRetryHeader(ctx, CollectRetryAfter)
	} else {
		status, body = Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Collect(body)}
}

// Staff is the NewError of the core Staff surface.
func Staff(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &staffapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Staff(body)}
}

// Staffee is the NewError of the Staff console's Enterprise sections.
func Staffee(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &staffeeapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Staffee(body)}
}

// Service is the NewError of the service endpoints.
func Service(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &serviceapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Service(body)}
}
