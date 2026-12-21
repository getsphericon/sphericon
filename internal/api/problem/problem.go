// Package problem renders refusals for the endpoints that still share Problem Details.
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

// Of renders a classified failure for an endpoint with the legacy Problem Details format.
func Of(ctx context.Context, err error) (int, *mapping.Legacy) {
	failure := response.Of(ctx, err)
	return failure.Status, mapping.NewLegacy(failure)
}

// Body renders a plain legacy failure with the generic code for status.
func Body(status int, detail string) *mapping.Legacy {
	return mapping.NewLegacy(response.Body(status, detail))
}

// WriteFailure sends the legacy body for a classified failure.
func WriteFailure(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	Write(ctx, w, f.Status, mapping.NewLegacy(f))
}

// WriteRateLimited sends a legacy 429 with the wait provided by the limiter.
func WriteRateLimited(ctx context.Context, w http.ResponseWriter) {
	WriteFailure(ctx, w, response.RateLimited(w.Header()))
}

// ErrorHandler renders errors detected by an ogen server using the legacy contract.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	WriteFailure(ctx, w, response.Of(ctx, err))
}

// Write sends a legacy body and preserves any retry header.
func Write(ctx context.Context, w http.ResponseWriter, status int, body *mapping.Legacy) {
	if body.RetryAfter.Set {
		response.SetRetryAfter(w, &body.RetryAfter.Value)
	}
	response.Write(ctx, w, status, body)
}

// WriteDetail sends the legacy body for a status and message.
func WriteDetail(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	Write(ctx, w, status, Body(status, detail))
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
